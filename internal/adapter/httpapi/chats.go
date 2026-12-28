package httpapi

import (
	"net/http"
	"time"

	"matchy/internal/domain"
)

type messageBody struct {
	ID   int64     `json:"id"`
	Mine bool      `json:"mine"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

type chatBody struct {
	Username  string       `json:"username"`
	FirstName string       `json:"firstName"`
	Photo     string       `json:"photo"`
	Online    bool         `json:"online"`
	Since     time.Time    `json:"since"`
	Last      *messageBody `json:"last"`
	Unread    int          `json:"unread"`
}

func (s *server) listChats(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	chats, err := s.chats.List(r.Context(), a.ID)
	if err != nil {
		return err
	}
	body := make([]chatBody, len(chats))
	for i, c := range chats {
		body[i] = chatBody{Username: c.Username, FirstName: c.FirstName, Photo: c.PhotoID, Since: c.Since, Unread: c.Unread,
			Online: s.hub.Online(c.ID)}
		if c.Last != nil {
			last := messageBody(*c.Last)
			body[i].Last = &last
		}
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}

func (s *server) messages(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	n := numbers{r.URL.Query(), domain.Problems{}}
	before := n.get("before")
	if err := n.problems.Err(); err != nil {
		return err
	}
	if before == nil {
		before = new(int)
	}
	found, more, err := s.chats.Messages(r.Context(), a.ID, r.PathValue("username"), int64(*before))
	if err != nil {
		return err
	}
	body := struct {
		Messages []messageBody `json:"messages"`
		More     bool          `json:"more"`
	}{make([]messageBody, len(found)), more}
	// The database gives the newest first, and a chat shows them last.
	for i, m := range found {
		body.Messages[len(found)-1-i] = messageBody(m)
	}
	writeJSON(s.log, w, http.StatusOK, body)
	return nil
}

func (s *server) say(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct{ Text string }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := allow(s.limits.messages, a.ID); err != nil {
		return err
	}
	sent, err := s.chats.Say(r.Context(), a, r.PathValue("username"), in.Text)
	if err != nil {
		return err
	}
	writeJSON(s.log, w, http.StatusCreated, messageBody(sent))
	return nil
}

func (s *server) typing(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	if err := allow(s.limits.typing, a.ID); err != nil {
		return err
	}
	if err := s.chats.Typing(r.Context(), a, r.PathValue("username")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *server) readChat(w http.ResponseWriter, r *http.Request, a domain.Account) error {
	var in struct{ UpTo int64 }
	if err := readJSON(w, r, &in); err != nil {
		return err
	}
	if err := s.chats.MarkRead(r.Context(), a.ID, r.PathValue("username"), in.UpTo); err != nil {
		return err
	}
	return s.unread(w, r, a)
}
