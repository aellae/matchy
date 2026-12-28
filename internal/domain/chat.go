package domain

import (
	"time"
	"unicode/utf8"
)

// MaxMessage is the longest message, in characters.
const MaxMessage = 2000

// Message is one line of a chat.
type Message struct {
	ID int64
	// Mine is true for the one who wrote it.
	Mine bool
	Text string
	At   time.Time
}

// Chat is a match with the state of the conversation.
type Chat struct {
	ID, Username, FirstName, PhotoID string
	// Last is the newest message, or nil before the first.
	Last   *Message
	Unread int
	// Since is when the match began.
	Since time.Time
}

// Say writes to a match.
func (r Relation) Say(text string) (Outcome, error) {
	if err := r.MayTalk(); err != nil {
		return Outcome{}, err
	}
	text = cleanText(text)
	p := Problems{}
	if text == "" {
		p.Add("text", "Write something first.")
	} else if utf8.RuneCountInString(text) > MaxMessage {
		p.Add("text", "Use at most 2000 characters.")
	}
	return Outcome{Message: text, Notify: r.notify(NotifyMessage)}, p.Err()
}
