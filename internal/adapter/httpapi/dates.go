package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"matchy/internal/domain"
)

type dateBody struct {
	ID        int64             `json:"id"`
	Username  string            `json:"username"`
	FirstName string            `json:"firstName"`
	Photo     string            `json:"photo"`
	Mine      bool              `json:"mine"`
	Place     string            `json:"place"`
	StartsAt  time.Time         `json:"startsAt"`
	Zone      string            `json:"zone"`
	Status    domain.DateStatus `json:"status"`
	Revision  int               `json:"revision"`
}

// listDates also answers every change, so that the page shows what is stored.
func (s *server) listDates(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	plans, err := s.dates.List(r.Context(), a.ID)
	if err != nil {
		return err
	}
	body := make([]dateBody, len(plans))
	for i, p := range plans {
		body[i] = dateBody{ID: p.ID, Username: p.Username, FirstName: p.FirstName, Photo: p.PhotoID, Mine: p.Mine,
			Place: p.Place, StartsAt: p.StartsAt.UTC(), Zone: p.Zone, Status: p.Status, Revision: p.Revision}
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}

func dateID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, domain.NewError(domain.KindNotFound, "We can't find this date.")
	}
	return id, nil
}

func (s *server) proposeDate(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct{ Place, At, Zone string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := allow(s.limits.actions, a.ID); err != nil {
		return err
	}
	if err := s.dates.Propose(r.Context(), a, r.PathValue("username"), in.Place, in.At, in.Zone); err != nil {
		return err
	}
	return s.listDates(w, r, a)
}

func (s *server) moveDate(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct {
		Place, At, Zone string
		Revision        int
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	id, err := dateID(r)
	if err != nil {
		return err
	}
	if err := allow(s.limits.actions, a.ID); err != nil {
		return err
	}
	if err := s.dates.Move(r.Context(), a, r.PathValue("username"), id, in.Revision, in.Place, in.At, in.Zone); err != nil {
		return err
	}
	return s.listDates(w, r, a)
}

func (s *server) answerDate(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct {
		Status   domain.DateStatus
		Revision int
	}
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	id, err := dateID(r)
	if err != nil {
		return err
	}
	if err := allow(s.limits.actions, a.ID); err != nil {
		return err
	}
	if err := s.dates.Answer(r.Context(), a, r.PathValue("username"), id, in.Revision, in.Status); err != nil {
		return err
	}
	return s.listDates(w, r, a)
}
