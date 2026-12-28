package httpapi

import (
	"context"
	"net/http"
	"regexp"
	"time"

	"matchy/internal/adapter/photos"
	"matchy/internal/domain"
)

// signedIn wraps routes that need an account.
func (s *server) signedIn(h func(http.ResponseWriter, *http.Request, domain.Account) error) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		denied := domain.NewError(domain.KindUnauthenticated, "Please sign in first.")
		token := s.sessionToken(r)
		if token == "" {
			return denied
		}
		account, err := s.accounts.Session(r.Context(), token)
		if domain.IsKind(err, domain.KindNotFound) {
			return denied
		}
		if err != nil {
			return err
		}
		return h(w, r, account)
	}
}

type placeBody struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
}

type locationBody struct {
	Place placeBody `json:"place"`
	GPS   bool      `json:"gps"`
}

// preferencesBody has null for no limit.
type preferencesBody struct {
	MinAge *int `json:"minAge"`
	MaxAge *int `json:"maxAge"`
	MaxKm  *int `json:"maxKm"`
}

// ownProfile is what people see of themselves. It must never be used to answer
// questions about someone else.
type ownProfile struct {
	Username    string          `json:"username"`
	FirstName   string          `json:"firstName"`
	LastName    string          `json:"lastName"`
	Email       string          `json:"email"`
	Age         int             `json:"age"`
	Gender      domain.Gender   `json:"gender"`
	Seeks       []domain.Gender `json:"seeks"`
	Bio         string          `json:"bio"`
	Tags        []string        `json:"tags"`
	Preferences preferencesBody `json:"preferences"`
	Location    *locationBody   `json:"location"`
	OnMap       bool            `json:"onMap"`
	Photos      []string        `json:"photos"`
	Fame        int             `json:"fame"`
	Missing     []string        `json:"missing"`
}

// sendProfile answers with the current profile. Every change ends with it, so
// that the client always shows what is really stored.
func (s *server) sendProfile(w http.ResponseWriter, r *http.Request, account domain.Account) error {
	p, err := s.profiles.Get(r.Context(), account.ID)
	if err != nil {
		return err
	}
	body := ownProfile{
		Username: p.Account.Username, FirstName: p.Account.FirstName, LastName: p.Account.LastName, Email: p.Account.Email,
		Age: domain.Age(p.Account.BirthDate, s.now()), Gender: p.Details.Gender, Seeks: p.Details.Seeks,
		Bio: p.Details.Bio, Tags: p.Details.Tags, Preferences: preferencesBody(p.Preferences), OnMap: p.Mapped, Photos: p.PhotoIDs, Fame: domain.Fame(p.Squishers, p.Visitors), Missing: p.Missing(),
	}
	if l := p.Location; l != nil {
		body.Location = &locationBody{placeBody{l.Place.ID, l.Place.Label()}, l.GPS}
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}

func (s *server) saveDetails(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct {
		Gender domain.Gender
		Seeks  []domain.Gender
		Bio    string
		Tags   []string
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := s.profiles.SaveDetails(r.Context(), a.ID, domain.Details(in)); err != nil {
		return err
	}
	return s.sendProfile(w, r, a)
}

func (s *server) savePreferences(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in preferencesBody
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := s.profiles.SavePreferences(r.Context(), a.ID, domain.Preferences(in)); err != nil {
		return err
	}
	return s.sendProfile(w, r, a)
}

func (s *server) rename(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct{ FirstName, LastName string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := s.accounts.Rename(r.Context(), a.ID, in.FirstName, in.LastName); err != nil {
		return err
	}
	return s.sendProfile(w, r, a)
}

func (s *server) askNewEmail(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct{ Email, Password string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	// Per account: this form can be used to guess the password, or to send
	// emails to strangers.
	if err := allow(s.limits.newEmail, a.ID); err != nil {
		return err
	}
	if err := s.accounts.AskNewEmail(r.Context(), a, in.Email, in.Password, language(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

func (s *server) changeEmail(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Token string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := allow(s.limits.links, clientIP(r)); err != nil {
		return err
	}
	if err := s.accounts.ChangeEmail(r.Context(), in.Token, language(r)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *server) showOnMap(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct{ Shown bool }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := s.profiles.ShowOnMap(r.Context(), a.ID, in.Shown); err != nil {
		return err
	}
	return s.sendProfile(w, r, a)
}

func (s *server) setLocation(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct {
		PlaceID             *int
		Latitude, Longitude *float64
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	var err error
	switch {
	case in.PlaceID != nil && in.Latitude == nil && in.Longitude == nil:
		err = s.profiles.UsePlace(r.Context(), a.ID, *in.PlaceID)
	case in.PlaceID == nil && in.Latitude != nil && in.Longitude != nil:
		err = s.profiles.UsePosition(r.Context(), a.ID, domain.Point{Latitude: *in.Latitude, Longitude: *in.Longitude})
	default:
		err = domain.NewError(domain.KindInvalid, "Send either a place or a position.")
	}
	if err != nil {
		return err
	}
	return s.sendProfile(w, r, a)
}

func (s *server) removeLocation(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	if err := s.profiles.RemoveLocation(r.Context(), a.ID); err != nil {
		return err
	}
	return s.sendProfile(w, r, a)
}

func (s *server) addPhoto(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	if err := allow(s.limits.uploads, a.ID); err != nil {
		return err
	}
	// A large picture over a slow connection takes longer than other requests.
	// Not every server supports this, and then the usual limit applies.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(3 * time.Minute))
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(4 * time.Minute))
	if r.ContentLength > photos.MaxBytes {
		return domain.NewError(domain.KindTooLarge, "This picture is too large. Use one of at most 15 MB.")
	}
	if err := s.profiles.AddPhoto(r.Context(), a.ID, r.Body); err != nil {
		return err
	}
	return s.sendProfile(w, r, a)
}

var photoID = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

// changePhoto wraps routes that change one of the person's own pictures.
func (s *server) changePhoto(change func(ctx context.Context, accountID, id string) error) handler {
	return s.signedIn(func(w http.ResponseWriter, r *http.Request, a domain.Account) error {
		id := r.PathValue("id")
		if !photoID.MatchString(id) {
			return domain.NewError(domain.KindNotFound, "This picture does not exist.")
		}
		if err := change(r.Context(), a.ID, id); err != nil {
			return err
		}
		return s.sendProfile(w, r, a)
	})
}

func (s *server) orderPhotos(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct{ IDs []string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	for _, id := range in.IDs {
		if !photoID.MatchString(id) {
			return domain.NewError(domain.KindInvalid, "These are not your pictures.")
		}
	}
	if err := s.profiles.OrderPhotos(r.Context(), a.ID, in.IDs); err != nil {
		return err
	}
	return s.sendProfile(w, r, a)
}

func (s *server) editPhoto(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct {
		Turns               int
		X, Y, Width, Height float64
		Filter              string
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := allow(s.limits.uploads, a.ID); err != nil {
		return err
	}
	if err := s.profiles.EditPhoto(r.Context(), a.ID, r.PathValue("id"), domain.PhotoEdit(in)); err != nil {
		return err
	}
	return s.sendProfile(w, r, a)
}

func (s *server) photo(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	id := r.PathValue("id")
	if !photoID.MatchString(id) {
		return domain.NewError(domain.KindNotFound, "This picture does not exist.")
	}
	f, err := s.profiles.OpenPhoto(r.Context(), a.ID, id)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	w.Header().Set("Content-Type", "image/jpeg")
	// Only for this browser, and not for long: access can end at any time.
	w.Header().Set("Cache-Control", "private, max-age=300")
	http.ServeContent(w, r, "", time.Time{}, f)
	return nil
}

func (s *server) searchTags(w http.ResponseWriter, r *http.Request, _ domain.Account) error {
	tags, err := s.profiles.SuggestTags(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		return err
	}
	writeJSON(s.log, w, http.StatusOK, tags)
	return nil
}

func (s *server) searchPlaces(w http.ResponseWriter, r *http.Request, _ domain.Account) error {
	found, err := s.profiles.SearchPlaces(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		return err
	}
	body := make([]placeBody, len(found))
	for i, p := range found {
		body[i] = placeBody{p.ID, p.Label()}
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}
