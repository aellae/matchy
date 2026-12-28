package domain

import "regexp"

// SignalKind is a step in setting up a call between two browsers.
type SignalKind string

// A call goes ring, accept, answer. Accept and answer carry what the two
// browsers need to find each other. The rest ends it.
const (
	SignalRing    SignalKind = "ring"
	SignalAccept  SignalKind = "accept"
	SignalAnswer  SignalKind = "answer"
	SignalDecline SignalKind = "decline"
	SignalBusy    SignalKind = "busy"
	SignalEnd     SignalKind = "end"
)

// Signal is passed from one browser to the other. The server never looks into
// Description, and never stores it.
type Signal struct {
	Kind SignalKind
	// Call tells calls apart. It is chosen by the browser that rings.
	Call        string
	Video       bool
	Description string
	// Mine is true for a copy to the sender's other pages.
	Mine bool
}

var callID = regexp.MustCompile(`^[0-9a-f-]{36}$`)

const maxDescription = 48 << 10

// Check validates a signal from a browser.
func (s Signal) Check() error {
	p := Problems{}
	if !callID.MatchString(s.Call) {
		p.Add("call", "This call can't be recognised.")
	}
	needs := false
	switch s.Kind {
	case SignalAccept, SignalAnswer:
		needs = true
	case SignalRing, SignalDecline, SignalBusy, SignalEnd:
	default:
		p.Add("kind", "This is not a step of a call.")
	}
	if needs != (s.Description != "") || len(s.Description) > maxDescription {
		p.Add("description", "This step of the call is not complete.")
	}
	return p.Err()
}
