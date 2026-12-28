package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// strangerBody is a whole profile of someone else.
type strangerBody struct {
	personBody
	LastName string          `json:"lastName"`
	Bio      string          `json:"bio"`
	Seeks    []domain.Gender `json:"seeks"`
	Photos   []string        `json:"photos"`
	Online   bool            `json:"online"`
	LastSeen *time.Time      `json:"lastSeen"`
	Reported bool            `json:"reported"`
}

// sendStranger answers with a profile. Every action on it ends with this, so
// that the page shows what is really stored.
func (s *server) sendStranger(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	p, online, err := s.people.Look(r.Context(), a.ID, r.PathValue("username"))
	if err != nil {
		return err
	}
	writeJSON(s.log, w, http.StatusOK, strangerBody{
		personBody: newPersonBody(p.Person), LastName: p.LastName, Bio: p.Bio, Seeks: p.Seeks, Photos: p.PhotoIDs,
		Online: online, LastSeen: p.LastSeen, Reported: p.Relation.Reported,
	})
	return nil
}

// toward wraps the actions on someone else's profile.
func (s *server) toward(act func(ctx context.Context, account domain.Account, username string) error) handler {
	return s.signedIn(func(w http.ResponseWriter, r *http.Request, a domain.Account) error {
		if err := allow(s.limits.actions, a.ID); err != nil {
			return err
		}
		if err := act(r.Context(), a, r.PathValue("username")); err != nil {
			return err
		}
		return s.sendStranger(w, r, a)
	})
}

// endWith wraps actions after which the profile can't be seen any more.
func (s *server) endWith(act func(ctx context.Context, account domain.Account, username string) error) handler {
	return s.signedIn(func(w http.ResponseWriter, r *http.Request, a domain.Account) error {
		if err := act(r.Context(), a, r.PathValue("username")); err != nil {
			return err
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	})
}

type encounterBody struct {
	personBody
	At time.Time `json:"at"`
}

func (s *server) encounters(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	found, err := s.people.Encounters(r.Context(), a.ID, domain.EncounterKind(r.PathValue("list")))
	if err != nil {
		return err
	}
	body := make([]encounterBody, len(found))
	for i, e := range found {
		body[i] = encounterBody{newPersonBody(e.Person), e.At}
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}

type notificationBody struct {
	ID        int64                   `json:"id"`
	Kind      domain.NotificationKind `json:"kind"`
	Username  string                  `json:"username"`
	FirstName string                  `json:"firstName"`
	Photo     string                  `json:"photo"`
	At        time.Time               `json:"at"`
	Read      bool                    `json:"read"`
}

func newNotificationBody(n domain.Notification) notificationBody {
	return notificationBody{n.ID, n.Kind, n.Username, n.FirstName, n.PhotoID, n.At, n.Read}
}

func (s *server) notifications(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	found, err := s.people.News.List(r.Context(), a.ID, 100)
	if err != nil {
		return err
	}
	body := make([]notificationBody, len(found))
	for i, n := range found {
		body[i] = newNotificationBody(n)
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}

func (s *server) readNotifications(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct{ IDs []int64 }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := s.people.MarkRead(r.Context(), a.ID, in.IDs); err != nil {
		return err
	}
	return s.unread(w, r, a)
}

type unreadBody struct {
	Notifications int `json:"notifications"`
	Messages      int `json:"messages"`
}

func (s *server) unread(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	n, err := s.people.News.Unread(r.Context(), a.ID)
	if err != nil {
		return err
	}
	writeJSON(s.log, w, http.StatusOK, unreadBody(n))
	return nil
}

// live turns the request into a WebSocket. Browsers don't apply their usual
// rules between sites to these, so the origin is checked here.
//
// Without a session the page is told so over the socket, not with a 401: a
// browser prints that as an error, and a page can't always avoid it. Someone may
// sign out while the handshake is on its way.
func (s *server) live(w http.ResponseWriter, r *http.Request) error {
	if r.Header.Get("Origin") != s.baseURL {
		return domain.NewError(domain.KindForbidden, "Open Matchy at %s and try again.", s.baseURL)
	}
	token := s.sessionToken(r)
	if token == "" {
		s.hub.Refuse(w, r)
		return nil
	}
	a, err := s.accounts.Session(r.Context(), token)
	if domain.IsKind(err, domain.KindNotFound) {
		s.hub.Refuse(w, r)
		return nil
	}
	if err != nil {
		return err
	}
	return s.hub.Serve(w, r, a.ID, s.accounts.SessionHash(token), func(ctx context.Context) bool {
		_, err := s.accounts.Session(ctx, token)
		return err == nil
	})
}

type eventBody struct {
	Kind         port.EventKind    `json:"kind"`
	Username     string            `json:"username"`
	Notification *notificationBody `json:"notification,omitempty"`
	Message      *messageBody      `json:"message,omitempty"`
	Signal       *signalBody       `json:"signal,omitempty"`
}

// EncodeEvent writes an event the way the client reads it.
func EncodeEvent(e port.Event) ([]byte, error) {
	body := eventBody{Kind: e.Kind, Username: e.Username}
	if e.Notification != nil {
		n := newNotificationBody(*e.Notification)
		body.Notification = &n
	}
	if e.Message != nil {
		m := messageBody(*e.Message)
		body.Message = &m
	}
	if e.Signal != nil {
		body.Signal = &signalBody{Kind: e.Signal.Kind, Call: e.Signal.Call, Video: e.Signal.Video, Description: e.Signal.Description, Mine: e.Signal.Mine}
	}
	return json.Marshal(body)
}
