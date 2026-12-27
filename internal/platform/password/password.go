// Package password hashes passwords with Argon2id.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"runtime"
	"strings"

	"golang.org/x/crypto/argon2"
)

// The settings recommended by OWASP: 19 MiB of memory, two passes.
const (
	memory  = 19 * 1024
	passes  = 2
	threads = 1
	saltLen = 16
	keyLen  = 32
)

// Hasher hashes and checks passwords.
type Hasher struct {
	// slots limits how many run at once: each needs 19 MiB, and a flood of
	// sign-ins must not use up the memory of the server.
	slots chan struct{}
	dummy string
}

// New prepares a Hasher.
func New() *Hasher {
	h := &Hasher{slots: make(chan struct{}, runtime.GOMAXPROCS(0))}
	h.dummy = h.Hash(rand.Text())
	return h
}

func (h *Hasher) key(password string, salt []byte, m, t uint32, p uint8, length uint32) []byte {
	h.slots <- struct{}{}
	defer func() { <-h.slots }()
	return argon2.IDKey([]byte(password), salt, t, m, p, length)
}

var b64 = base64.RawStdEncoding

// Hash returns a hash with its salt and settings, in the usual text format.
func (h *Hasher) Hash(password string) string {
	salt := make([]byte, saltLen)
	_, _ = rand.Read(salt) // Never fails: Go stops the program instead.
	key := h.key(password, salt, memory, passes, threads, keyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version,
		memory, passes, threads, b64.EncodeToString(salt), b64.EncodeToString(key))
}

// Matches reports whether password belongs to hash. With an empty hash it does
// the same work and says no, so that the time taken doesn't reveal whether an
// account exists.
func (h *Hasher) Matches(password, hash string) bool {
	exists := hash != ""
	if !exists {
		hash = h.dummy
	}
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var version int
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || t < 1 || p < 1 {
		return false
	}
	salt, err1 := b64.DecodeString(parts[4])
	want, err2 := b64.DecodeString(parts[5])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got := h.key(password, salt, m, t, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1 && exists
}
