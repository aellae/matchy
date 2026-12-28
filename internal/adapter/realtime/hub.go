// Package realtime keeps a WebSocket open for every page people have open. It
// only delivers: whatever it sends is already stored, and pages change things
// over HTTP, where every check already exists.
package realtime

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/coder/websocket"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

const (
	maxPages     = 20               // Open pages of one person.
	queueLength  = 32               // Events waiting for a slow page.
	pingEvery    = 25 * time.Second // Also keeps proxies from closing the line.
	writeTimeout = 10 * time.Second
	// grace keeps someone online while a page reloads.
	grace = 5 * time.Second
	// signedOut tells a page that its session is over. The client knows the
	// number too, in socket.ts. 4000 to 4999 are free for applications.
	signedOut websocket.StatusCode = 4401
)

// Options is what the hub needs from outside.
type Options struct {
	Log     *slog.Logger
	BaseURL string
	Now     func() time.Time
	// Encode turns an event into the text that is sent.
	Encode func(port.Event) ([]byte, error)
	// Seen stores when someone was last here.
	Seen func(ctx context.Context, accountID string, at time.Time) error
}

// Hub knows every open page. It implements port.Live.
type Hub struct {
	Options
	host string

	mu     sync.Mutex
	people map[string]*person
	closed bool
	pages  sync.WaitGroup
}

var _ port.Live = (*Hub)(nil)

type person struct {
	pages map[*page]struct{}
	// leaving runs out some time after the last page closed.
	leaving *time.Timer
}

type page struct {
	session []byte
	queue   chan []byte
	// end stops the page. It may be called many times.
	end context.CancelFunc
}

// New prepares an empty hub.
func New(o Options) *Hub {
	h := &Hub{Options: o, people: map[string]*person{}}
	if u, err := url.Parse(o.BaseURL); err == nil {
		h.host = u.Host
	}
	return h
}

// Serve keeps one page connected until it leaves. valid is asked now and then
// whether the session still exists.
func (h *Hub) Serve(w http.ResponseWriter, r *http.Request, accountID string, session []byte, valid func(context.Context) bool) error {
	// The request ends with the handler, so this context covers the connection.
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	p := &page{session: session, queue: make(chan []byte, queueLength), end: cancel}
	hello, err := h.Encode(port.Event{Kind: port.EventConnected})
	if err != nil {
		return err
	}
	p.queue <- hello // Before anyone can send to this page, so it comes first.
	if err := h.add(accountID, p); err != nil {
		return err
	}
	defer h.remove(accountID, p)

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{h.host}})
	if err != nil {
		return nil // Accept has already answered.
	}
	defer func() { _ = conn.CloseNow() }()
	h.seen(accountID)

	// Pages never send anything. This answers pings and notices when they leave,
	// and a page that does send something is disconnected.
	ctx = conn.CloseRead(ctx)
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	for {
		// Only this goroutine writes to the connection.
		select {
		case <-ctx.Done():
			_ = conn.Close(websocket.StatusGoingAway, "")
			return nil
		case data := <-p.queue:
			if err := within(ctx, func(ctx context.Context) error { return conn.Write(ctx, websocket.MessageText, data) }); err != nil {
				return nil
			}
		case <-ping.C:
			if !valid(ctx) || within(ctx, conn.Ping) != nil {
				return nil
			}
		}
	}
}

// Refuse tells a page without a session that it has none, and hangs up. The page
// is never added to the hub, so nothing else can reach it.
func (h *Hub) Refuse(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{h.host}})
	if err != nil {
		return // Accept has already answered.
	}
	_ = conn.Close(signedOut, "")
}

func within(ctx context.Context, do func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return do(ctx)
}

func (h *Hub) add(accountID string, p *page) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return domain.NewError(domain.KindRateLimited, "Matchy is restarting. Please try again.")
	}
	someone := h.people[accountID]
	if someone == nil {
		someone = &person{pages: map[*page]struct{}{}}
		h.people[accountID] = someone
	}
	if len(someone.pages) >= maxPages {
		return domain.NewError(domain.KindRateLimited, "Matchy is open in too many tabs.")
	}
	if someone.leaving != nil {
		someone.leaving.Stop()
	}
	someone.pages[p] = struct{}{}
	h.pages.Add(1)
	return nil
}

func (h *Hub) remove(accountID string, p *page) {
	defer h.pages.Done()
	h.mu.Lock()
	someone := h.people[accountID]
	delete(someone.pages, p)
	last := len(someone.pages) == 0
	if last {
		someone.leaving = time.AfterFunc(grace, func() {
			h.mu.Lock()
			defer h.mu.Unlock()
			if len(someone.pages) == 0 && h.people[accountID] == someone {
				delete(h.people, accountID)
			}
		})
	}
	h.mu.Unlock()
	if last {
		h.seen(accountID)
	}
}

// seen stores the time on its own deadline: the connection may be gone.
func (h *Hub) seen(accountID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.Seen(ctx, accountID, h.Now()); err != nil {
		h.Log.Error("saving the last visit", "error", err)
	}
}

// Online implements port.Live.
func (h *Hub) Online(accountID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.people[accountID] != nil
}

// Send implements port.Live.
func (h *Hub) Send(accountID string, event port.Event) {
	data, err := h.Encode(event)
	if err != nil {
		h.Log.Error("encoding an event", "error", err)
		return
	}
	h.each(accountID, func(p *page) {
		select {
		case p.queue <- data:
		default:
			// Too slow. It reconnects and loads everything again.
			p.end()
		}
	})
}

// EndSession implements port.Live.
func (h *Hub) EndSession(session []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, someone := range h.people {
		for p := range someone.pages {
			if bytes.Equal(p.session, session) {
				p.end()
			}
		}
	}
}

// EndAccount implements port.Live.
func (h *Hub) EndAccount(accountID string) { h.each(accountID, func(p *page) { p.end() }) }

func (h *Hub) each(accountID string, do func(*page)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if someone := h.people[accountID]; someone != nil {
		for p := range someone.pages {
			do(p)
		}
	}
}

// Close disconnects everyone and waits until their last visit is stored. The
// HTTP server forgets connections that became WebSockets, so it can't do this.
func (h *Hub) Close(ctx context.Context) {
	h.mu.Lock()
	h.closed = true
	for _, someone := range h.people {
		for p := range someone.pages {
			p.end()
		}
	}
	h.mu.Unlock()
	done := make(chan struct{})
	go func() { h.pages.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
	}
}
