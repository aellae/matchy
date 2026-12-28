package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

const aCall = "0b9f6a56-6f0a-4a5e-9c0e-0123456789ab"

func TestCalls(t *testing.T) {
	s := newSite(t)
	anna, bob, eve := s.pictured("anna", "woman", 1), s.pictured("bob", "man", 1), s.pictured("eve", "woman", 1)
	signal := func(b *browser, status int, to string, body anything) bool {
		t.Helper()
		if body["call"] == nil {
			body["call"] = aCall
		}
		return read[struct{ Reached bool }](t, b.want(status, "POST", "/api/calls/"+to, body)).Reached
	}
	ring := anything{"kind": "ring", "video": true}
	signal(anna, 403, "bob", ring)
	s.squish("anna", "bob")
	signal(anna, 403, "bob", ring)
	signal(bob, 403, "anna", ring)
	s.squish("bob", "anna")
	if signal(anna, 200, "bob", ring) {
		t.Error("bob has no page open")
	}

	web := httptest.NewServer(s.h)
	defer web.Close()
	hers, his := anna.socket(web.URL), bob.socket(web.URL)
	if !signal(anna, 200, "bob", ring) {
		t.Error("bob is online")
	}
	if e := next(t, his, "call"); e.Username != "anna" || e.Signal.Kind != "ring" || !e.Signal.Video || e.Signal.Mine {
		t.Errorf("bob hears %+v", e.Signal)
	}
	signal(bob, 200, "anna", anything{"kind": "accept", "description": "v=0"})
	if e := next(t, his, "call"); !e.Signal.Mine || e.Signal.Description != "" {
		t.Errorf("bob's other pages hear %+v", e.Signal)
	}
	if e := next(t, hers, "call"); e.Username != "bob" || e.Signal.Mine || e.Signal.Description != "v=0" {
		t.Errorf("anna hears %+v", e.Signal)
	}

	for name, bad := range map[string]anything{
		"kind": {"kind": "shout"}, "call": {"kind": "ring", "call": "x"},
		"nothing": {"kind": "accept"}, "too much": {"kind": "answer", "description": strings.Repeat("a", 50<<10)},
	} {
		t.Log(name)
		signal(anna, 422, "bob", bad)
	}
	signal(eve, 403, "bob", ring)
	eve.want(404, "POST", "/api/calls/nobody", anything{"kind": "ring", "call": aCall})

	// The end of the match ends the call, whatever the browsers do.
	bob.want(200, "DELETE", "/api/people/anna/squish", nil)
	for _, page := range []<-chan eventBody{hers, his} {
		if e := next(t, page, "call"); e.Signal.Kind != "end" || e.Signal.Call != "" {
			t.Errorf("after the match: %+v", e.Signal)
		}
	}
	signal(anna, 403, "bob", ring)
	if strings.Contains(s.logs.String(), "v=0") {
		t.Error("descriptions hold addresses and must not be logged")
	}
}

func TestRelay(t *testing.T) {
	s := newSite(t)
	anna := s.member("anna")
	if got := read[[]relayBody](t, anna.want(200, "GET", "/api/calls", nil)); len(got) != 0 {
		t.Errorf("without a relay: %v", got)
	}
	s.browser().want(401, "GET", "/api/calls", nil)
}
