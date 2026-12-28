package httpapi

import (
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

type thread struct {
	Messages []messageBody
	More     bool
}

func TestChat(t *testing.T) {
	s := newSite(t)
	anna, bob, eve := s.pictured("anna", "woman", 1), s.pictured("bob", "man", 1), s.pictured("eve", "woman", 1)
	anna.want(200, "PUT", "/api/people/bob/squish", nil)
	eve.want(200, "PUT", "/api/people/bob/squish", nil)

	say := func(b *browser, status int, to, text string) {
		t.Helper()
		b.want(status, "POST", "/api/chats/"+to, anything{"text": text})
	}
	// One squish isn't enough, in either direction.
	say(anna, 403, "bob", "hi")
	say(bob, 403, "anna", "hi")
	anna.want(403, "GET", "/api/chats/bob", nil)
	bob.want(200, "PUT", "/api/people/anna/squish", nil)

	web := httptest.NewServer(s.h)
	defer web.Close()
	events := bob.socket(web.URL)
	say(anna, 201, "bob", " <b>hi</b>\x00\n'; DROP TABLE messages; -- ")
	e := next(t, events, "message")
	if e.Username != "anna" || e.Message.Mine || e.Message.Text != "<b>hi</b>\n'; DROP TABLE messages; --" {
		t.Errorf("the event: %+v", e.Message)
	}
	next(t, events, "notification")
	for _, bad := range []string{"", " \n ", strings.Repeat("a", 2001)} {
		say(anna, 422, "bob", bad)
	}
	say(anna, 201, "bob", strings.Repeat("é", 2000))

	if n := read[unreadBody](t, bob.want(200, "GET", "/api/unread", nil)); n.Messages != 2 {
		t.Errorf("unread: %+v", n)
	}
	got := read[thread](t, bob.want(200, "GET", "/api/chats/anna", nil))
	if len(got.Messages) != 2 || got.More || got.Messages[0].Mine || got.Messages[0].ID > got.Messages[1].ID {
		t.Errorf("the thread: %+v", got)
	}
	chats := read[[]chatBody](t, bob.want(200, "GET", "/api/chats", nil))
	if len(chats) != 1 || chats[0].Username != "anna" || chats[0].Unread != 2 || chats[0].Last == nil {
		t.Errorf("the list: %+v", chats)
	}
	// Reading the first leaves the second, and its notification.
	bob.want(200, "POST", "/api/chats/anna/read", anything{"upTo": got.Messages[0].ID})
	if n := bob.news(); n[0] != "message anna" {
		t.Errorf("news: %v", n)
	}
	bob.want(200, "POST", "/api/chats/anna/read", anything{"upTo": got.Messages[1].ID})
	if n := read[unreadBody](t, bob.want(200, "GET", "/api/unread", nil)); n.Messages != 0 {
		t.Errorf("unread: %+v", n)
	}
	for _, n := range bob.news() {
		if strings.HasPrefix(n, "message") {
			t.Error("the notification should be read too")
		}
	}

	// Nobody else gets in.
	eve.want(403, "GET", "/api/chats/bob", nil)
	say(eve, 403, "anna", "hi")
	if c := read[[]chatBody](t, eve.want(200, "GET", "/api/chats", nil)); len(c) != 0 {
		t.Errorf("eve has chats: %v", c)
	}
	s.browser().want(401, "GET", "/api/chats/bob", nil)

	// The end of the match closes the chat for both, and hides unread messages.
	say(anna, 201, "bob", "one more")
	bob.want(200, "DELETE", "/api/people/anna/squish", nil)
	for b, other := range map[*browser]string{anna: "bob", bob: "anna"} {
		say(b, 403, other, "hello?")
		b.want(403, "GET", "/api/chats/"+other, nil)
		b.want(403, "POST", "/api/chats/"+other+"/read", anything{"upTo": 99})
		if n := read[unreadBody](t, b.want(200, "GET", "/api/unread", nil)); n.Messages != 0 {
			t.Errorf("hidden messages still count: %+v", n)
		}
	}
	// A new match shows them again, a block ends it all.
	bob.want(200, "PUT", "/api/people/anna/squish", nil)
	if got := read[thread](t, anna.want(200, "GET", "/api/chats/bob", nil)); len(got.Messages) != 3 {
		t.Errorf("after matching again: %+v", got)
	}
	bob.want(204, "PUT", "/api/people/anna/block", nil)
	say(anna, 404, "bob", "hi")
	anna.want(404, "GET", "/api/chats/bob", nil)
}

func TestLongChatComesInPages(t *testing.T) {
	s := newSite(t)
	anna := s.pictured("anna", "woman", 1)
	s.person("bob", "man", 1)
	s.squish("anna", "bob")
	s.squish("bob", "anna")
	s.exec(`INSERT INTO messages (sender_id, recipient_id, body, sent_at)
		SELECT ` + idOf + `'bob'), ` + idOf + `'anna'), 'm' || n, now() FROM generate_series(1, 60) n`)
	first := read[thread](t, anna.want(200, "GET", "/api/chats/bob", nil))
	if len(first.Messages) != 50 || !first.More || first.Messages[49].Text != "m60" {
		t.Fatalf("the first page: %d, %v", len(first.Messages), first.More)
	}
	rest := read[thread](t, anna.want(200, "GET", "/api/chats/bob?before="+strconv.FormatInt(first.Messages[0].ID, 10), nil))
	if len(rest.Messages) != 10 || rest.More || rest.Messages[0].Text != "m1" {
		t.Errorf("the second page: %+v", rest)
	}
	anna.want(422, "GET", "/api/chats/bob?before=x", nil)
}

func TestTyping(t *testing.T) {
	s := newSite(t)
	anna, bob := s.person("anna", "woman", 1), s.person("bob", "man", 1)
	anna.want(403, "POST", "/api/chats/bob/typing", nil)
	s.squish("anna", "bob")
	anna.want(403, "POST", "/api/chats/bob/typing", nil)
	s.squish("bob", "anna")

	web := httptest.NewServer(s.h)
	defer web.Close()
	events := bob.socket(web.URL)
	anna.want(204, "POST", "/api/chats/bob/typing", nil)
	if e := next(t, events, "typing"); e.Username != "anna" || e.Message != nil {
		t.Errorf("bob hears %+v", e)
	}
	// It leaves no trace.
	if n := s.count(`SELECT (SELECT count(*) FROM messages) + (SELECT count(*) FROM notifications)`); n != 0 {
		t.Errorf("%d rows stored", n)
	}
	// The two refusals counted as well.
	for range 57 {
		anna.want(204, "POST", "/api/chats/bob/typing", nil)
	}
	anna.want(429, "POST", "/api/chats/bob/typing", nil)
	s.now = s.now.Add(time.Hour)

	bob.want(200, "DELETE", "/api/people/anna/squish", nil)
	anna.want(403, "POST", "/api/chats/bob/typing", nil)
	bob.want(204, "PUT", "/api/people/anna/block", nil)
	anna.want(404, "POST", "/api/chats/bob/typing", nil)
	s.browser().want(401, "POST", "/api/chats/bob/typing", nil)
}
