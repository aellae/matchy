package usecase

import (
	"context"
	"crypto/hmac"
	"crypto/sha1" //nolint:gosec // What TURN servers expect; see Relay.
	"encoding/base64"
	"strconv"
	"time"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// Calls connects the browsers of two matches. Sound and picture go straight
// from one to the other and never pass through here.
type Calls struct {
	People *People
	// TURNURL and TURNSecret belong to an optional relay, for networks that
	// don't let two browsers reach each other.
	TURNURL, TURNSecret string
}

// Signal passes a step of a call on. It returns false when the other has no
// page open. The match is checked again for every step.
func (c *Calls) Signal(ctx context.Context, actor domain.Account, username string, s domain.Signal) (bool, error) {
	if err := s.Check(); err != nil {
		return false, err
	}
	otherID, err := c.People.match(ctx, actor.ID, username)
	if err != nil {
		return false, err
	}
	live := c.People.Live
	if s.Kind == domain.SignalAccept || s.Kind == domain.SignalDecline {
		// Every page of this person is ringing. The others can stop.
		live.Send(actor.ID, port.Event{Kind: port.EventCall, Username: username,
			Signal: &domain.Signal{Kind: s.Kind, Call: s.Call, Mine: true}})
	}
	if !live.Online(otherID) {
		return false, nil
	}
	s.Mine = false
	live.Send(otherID, port.Event{Kind: port.EventCall, Username: actor.Username, Signal: &s})
	return true, nil
}

// Relay is a TURN server and the way in.
type Relay struct{ URL, Username, Password string }

const relayTime = 6 * time.Hour

// Relay returns a pass for the relay that stops working after some hours, or nil
// without a relay. The relay knows the same secret and checks the pass by
// itself: the name is the time it ends, the password an HMAC of the name. This
// is the "TURN REST API" of coturn, which fixes the use of SHA-1.
func (c *Calls) Relay() *Relay {
	if c.TURNURL == "" {
		return nil
	}
	name := strconv.FormatInt(c.People.Now().Add(relayTime).Unix(), 10)
	mac := hmac.New(sha1.New, []byte(c.TURNSecret))
	mac.Write([]byte(name))
	return &Relay{URL: c.TURNURL, Username: name, Password: base64.StdEncoding.EncodeToString(mac.Sum(nil))}
}
