package password

import (
	"strings"
	"testing"
)

func TestHashAndMatch(t *testing.T) {
	h := New()
	hash := h.Hash("a fluffy cloud")
	if strings.Contains(hash, "fluffy") || !strings.HasPrefix(hash, "$argon2id$") {
		t.Errorf("unexpected hash %q", hash)
	}
	if hash == h.Hash("a fluffy cloud") {
		t.Error("two hashes of one password must differ, or the salt isn't working")
	}
	if !h.Matches("a fluffy cloud", hash) {
		t.Error("the right password was refused")
	}
	for _, wrong := range []string{"", "a fluffy clouD", hash} {
		if h.Matches(wrong, hash) {
			t.Errorf("%q was accepted", wrong)
		}
	}
	for _, broken := range []string{"", "plain", "$argon2id$v=19$m=1,t=0,p=0$$", "$argon2id$v=19$m=8,t=1,p=1$$"} {
		if h.Matches("", broken) {
			t.Errorf("the broken hash %q accepted a password", broken)
		}
	}
}
