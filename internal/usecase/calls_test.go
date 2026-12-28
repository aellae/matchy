package usecase

import (
	"testing"
	"time"
)

func TestRelay(t *testing.T) {
	now := func() time.Time { return time.Unix(1_000_000_000, 0) }
	c := Calls{People: &People{Now: now}}
	if c.Relay() != nil {
		t.Error("there is no relay")
	}
	c.TURNURL, c.TURNSecret = "turn:turn.example.com:3478", "north"
	// echo -n 1000021600 | openssl dgst -sha1 -hmac north -binary | base64
	want := Relay{"turn:turn.example.com:3478", "1000021600", "/up2aQfugMQfzcY+SJ7soNmtEOM="}
	if got := c.Relay(); *got != want {
		t.Errorf("%+v, want %+v", *got, want)
	}
}
