// Package httpapi translates between HTTP and the use cases. It also serves the
// built client.
package httpapi

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"matchy/internal/adapter/realtime"
	"matchy/internal/domain"
	"matchy/internal/platform/translate"
	"matchy/internal/usecase"
)

// Options is everything the HTTP adapter needs from outside.
type Options struct {
	Log *slog.Logger
	// BaseURL is the public address. Only pages from there may change things.
	BaseURL  string
	Accounts *usecase.Accounts
	Profiles *usecase.Profiles
	People   *usecase.People
	// Hub keeps the open pages connected.
	Hub    *realtime.Hub
	Chats  *usecase.Chats
	Calls  *usecase.Calls
	Dates  *usecase.Dates
	Logins *usecase.Logins
	Now    func() time.Time
	// RateLimitScale multiplies the rate limits. Zero counts as 1.
	RateLimitScale int
	// Web holds the built client, with index.html at its root.
	Web fs.FS
	// Ping checks that the database answers.
	Ping func(context.Context) error
}

type server struct {
	log      *slog.Logger
	baseURL  string
	https    bool
	accounts *usecase.Accounts
	profiles *usecase.Profiles
	people   *usecase.People
	hub      *realtime.Hub
	chats    *usecase.Chats
	calls    *usecase.Calls
	dates    *usecase.Dates
	logins   *usecase.Logins
	now      func() time.Time
	limits   limits
	web      fs.FS
	ping     func(context.Context) error
	mux      *http.ServeMux
}

// New builds the complete HTTP handler.
func New(o Options) http.Handler {
	s := &server{
		log:      o.Log,
		baseURL:  o.BaseURL,
		https:    strings.HasPrefix(o.BaseURL, "https://"),
		accounts: o.Accounts,
		profiles: o.Profiles,
		people:   o.People,
		hub:      o.Hub,
		chats:    o.Chats,
		calls:    o.Calls,
		dates:    o.Dates,
		logins:   o.Logins,
		now:      o.Now,
		limits:   newLimits(o.Now, max(o.RateLimitScale, 1)),
		web:      o.Web,
		ping:     o.Ping,
		mux:      http.NewServeMux(),
	}
	for pattern, h := range map[string]handler{
		"GET /api/health":                 s.health,
		"GET /api/session":                s.session,
		"POST /api/session":               s.signIn,
		"DELETE /api/session":             s.signOut,
		"POST /api/accounts":              s.register,
		"POST /api/accounts/confirm":      s.confirm,
		"POST /api/accounts/confirmation": s.resendConfirmation,
		"POST /api/password/forgotten":    s.forgotPassword,
		"POST /api/password":              s.resetPassword,
		"POST /api/email/confirm":         s.changeEmail,

		"GET /api/oauth":                        s.providers,
		"GET /api/oauth/{provider}/start":       s.startOAuth,
		"GET /api/oauth/{provider}/callback":    s.finishOAuth,
		"POST /api/oauth/signup":                s.signup,
		"POST /api/oauth/signup/complete":       s.completeSignup,
		"GET /api/profile/logins":               s.signedIn(s.listLogins),
		"DELETE /api/profile/logins/{provider}": s.signedIn(s.unlink),

		"GET /api/profile":                   s.signedIn(s.sendProfile),
		"PUT /api/profile":                   s.signedIn(s.saveDetails),
		"PUT /api/profile/preferences":       s.signedIn(s.savePreferences),
		"PUT /api/profile/name":              s.signedIn(s.rename),
		"POST /api/profile/email":            s.signedIn(s.askNewEmail),
		"PUT /api/profile/location":          s.signedIn(s.setLocation),
		"DELETE /api/profile/location":       s.signedIn(s.removeLocation),
		"POST /api/profile/photos":           s.signedIn(s.addPhoto),
		"DELETE /api/profile/photos/{id}":    s.changePhoto(s.profiles.RemovePhoto),
		"PUT /api/profile/photos/{id}/main":  s.changePhoto(s.profiles.SetMainPhoto),
		"PUT /api/profile/photos/order":      s.signedIn(s.orderPhotos),
		"POST /api/profile/photos/{id}/edit": s.signedIn(s.editPhoto),
		"GET /api/photos/{id}":               s.signedIn(s.photo),
		"GET /api/tags":                      s.signedIn(s.searchTags),
		"GET /api/places":                    s.signedIn(s.searchPlaces),

		"GET /api/suggestions": s.signedIn(s.suggestions),
		"GET /api/search":      s.signedIn(s.search),

		"GET /api/map":         s.signedIn(s.showMap),
		"PUT /api/profile/map": s.signedIn(s.showOnMap),

		"GET /api/people/{username}":           s.signedIn(s.sendStranger),
		"POST /api/people/{username}/visits":   s.toward(s.people.Visit),
		"PUT /api/people/{username}/squish":    s.toward(s.people.Squish),
		"DELETE /api/people/{username}/squish": s.toward(s.people.Unsquish),
		"PUT /api/people/{username}/report":    s.toward(s.people.Report),
		"PUT /api/people/{username}/block":     s.endWith(s.people.Block),
		"DELETE /api/people/{username}/block":  s.endWith(s.people.Unblock),
		"GET /api/encounters/{list}":           s.signedIn(s.encounters),
		"GET /api/notifications":               s.signedIn(s.notifications),
		"POST /api/notifications/read":         s.signedIn(s.readNotifications),
		"GET /api/unread":                      s.signedIn(s.unread),
		"GET /api/chats":                       s.signedIn(s.listChats),
		"GET /api/chats/{username}":            s.signedIn(s.messages),
		"POST /api/chats/{username}":           s.signedIn(s.say),
		"POST /api/chats/{username}/read":      s.signedIn(s.readChat),
		"POST /api/chats/{username}/typing":    s.signedIn(s.typing),
		"GET /api/calls":                       s.signedIn(s.relays),
		"POST /api/calls/{username}":           s.signedIn(s.signal),
		"GET /api/dates":                       s.signedIn(s.listDates),
		"POST /api/dates/{username}":           s.signedIn(s.proposeDate),
		"PUT /api/dates/{username}/{id}":       s.signedIn(s.moveDate),
		"POST /api/dates/{username}/{id}":      s.signedIn(s.answerDate),
		"GET /api/live":                        s.signedIn(s.live),
	} {
		s.mux.Handle(pattern, s.handle(h))
	}
	s.mux.Handle("/api/", s.handle(s.unknownRoute))
	s.mux.Handle("/", s.handle(s.client))
	return s.observe(s.securityHeaders(s.protect(s.mux)))
}

func (s *server) health(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.ping(ctx); err != nil {
		s.log.Error("health check", "error", err)
		s.writeError(w, r, http.StatusServiceUnavailable,
			errorBody{Code: "unavailable", Message: "Matchy is taking a short nap. Please try again soon."})
		return nil
	}
	writeJSON(s.log, w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

// unknownRoute answers API calls that no route matches. The catch-all would
// otherwise hide a wrong method behind a 404, so it looks for other methods.
func (s *server) unknownRoute(w http.ResponseWriter, r *http.Request) error {
	var allowed []string
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		probe := r.Clone(r.Context())
		probe.Method = method
		if _, pattern := s.mux.Handler(probe); pattern != "" && pattern != "/api/" {
			allowed = append(allowed, method)
		}
	}
	if len(allowed) == 0 {
		return domain.NewError(domain.KindNotFound, "There is nothing here.")
	}
	w.Header().Set("Allow", strings.Join(allowed, ", "))
	s.writeError(w, r, http.StatusMethodNotAllowed,
		errorBody{Code: "method_not_allowed", Message: "This action is not possible here."})
	return nil
}

// client serves the built files. Any other address gets index.html, because the
// client has its own router. A missing file stays a 404: answering it with a
// page would only produce confusing errors in the browser.
func (s *server) client(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, translate.Message(language(r), "Method not allowed"), http.StatusMethodNotAllowed)
		return nil
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if info, err := fs.Stat(s.web, name); err == nil && !info.IsDir() && name != "index.html" {
		if strings.HasPrefix(name, "assets/") {
			// Vite puts a hash of the content in these names.
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeFileFS(w, r, s.web, name)
		return nil
	}
	if path.Ext(name) != "" && name != "index.html" {
		http.Error(w, translate.Message(language(r), "Not found"), http.StatusNotFound)
		return nil
	}
	page, err := fs.ReadFile(s.web, "index.html")
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(page)
	return nil
}
