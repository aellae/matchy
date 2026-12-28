package httpapi

import (
	"net/http"

	"matchy/internal/domain"
)

type signalBody struct {
	Kind        domain.SignalKind `json:"kind"`
	Call        string            `json:"call"`
	Video       bool              `json:"video"`
	Description string            `json:"description,omitempty"`
	Mine        bool              `json:"mine"`
}

func (s *server) signal(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct {
		Kind        domain.SignalKind
		Call        string
		Video       bool
		Description string
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := allow(s.limits.signals, a.ID); err != nil {
		return err
	}
	reached, err := s.calls.Signal(r.Context(), a, r.PathValue("username"),
		domain.Signal{Kind: in.Kind, Call: in.Call, Video: in.Video, Description: in.Description})
	if err != nil {
		return err
	}
	writeJSON(s.log, w, http.StatusOK, struct {
		Reached bool `json:"reached"`
	}{reached})
	return nil
}

// relayBody has the names that browsers use.
type relayBody struct {
	URLs       string `json:"urls"`
	Username   string `json:"username"`
	Credential string `json:"credential"`
}

func (s *server) relays(w http.ResponseWriter, _ *http.Request, _ domain.Account) error {
	body := []relayBody{}
	if relay := s.calls.Relay(); relay != nil {
		body = append(body, relayBody{relay.URL, relay.Username, relay.Password})
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}
