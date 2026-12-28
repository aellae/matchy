package port

import (
	"context"
	"time"

	"matchy/internal/domain"
)

// Decide looks at the relation between two people and says what an action
// changes. It must not have side effects.
type Decide func(domain.Relation) (domain.Outcome, error)

// Acted is what became of an action.
type Acted struct {
	OtherID string
	// Notification is the news for the other person, or nil.
	Notification *domain.Notification
	// Message is what was sent, as its writer sees it, or nil.
	Message *domain.Message
}

// People finds other people for a viewer and stores what happens between them.
// Someone who doesn't exist gives domain.ErrNoPerson.
type People interface {
	// Candidates returns everyone the viewer may meet: a complete profile, a fit
	// in both directions, and no block between them. People the viewer already
	// squished are only included when asked for.
	Candidates(ctx context.Context, viewerID string, withSquished bool) ([]domain.Candidate, error)
	// Look returns a whole profile and the viewer's relation to it.
	Look(ctx context.Context, viewerID, username string) (domain.Stranger, error)
	// Act reads the relation, asks decide, and stores the outcome. Nobody can
	// change the relation in between.
	Act(ctx context.Context, actorID, username string, now time.Time, decide Decide) (Acted, error)
	// Encounters returns the latest people of one kind, newest first.
	Encounters(ctx context.Context, viewerID string, kind domain.EncounterKind, limit int) ([]domain.Encounter, error)
	SaveLastSeen(ctx context.Context, accountID string, at time.Time) error
}

// Notifications stores the news for each person.
type Notifications interface {
	List(ctx context.Context, accountID string, limit int) ([]domain.Notification, error)
	MarkRead(ctx context.Context, accountID string, ids []int64, now time.Time) error
	Unread(ctx context.Context, accountID string) (domain.Unread, error)
}

// Chats stores conversations between matches.
type Chats interface {
	List(ctx context.Context, accountID string) ([]domain.Chat, error)
	// Messages returns messages between two people, newest first. before is the
	// id to start from, or 0.
	Messages(ctx context.Context, accountID, otherID string, before int64, limit int) ([]domain.Message, error)
	// MarkRead also marks the notification, once nothing is left to read.
	MarkRead(ctx context.Context, accountID, otherID string, upTo int64, now time.Time) error
}

// Dates lists what people have planned. Changes go through People.Act.
type Dates interface {
	// List returns the dates that start after since, the earliest first.
	List(ctx context.Context, accountID string, since time.Time) ([]domain.Plan, error)
}

// EventKind says what an event is about.
type EventKind string

// The events that reach a browser while it is open.
const (
	EventNotification EventKind = "notification"
	// EventConnected is the first event of every page: from now on it hears
	// everything.
	EventConnected EventKind = "connected"
	// EventChanged means that something about Username is different now.
	EventChanged EventKind = "changed"
	// EventMessage carries a message of the chat with Username.
	EventMessage EventKind = "message"
	// EventCall carries a step of a call. It isn't stored: a call that nobody
	// hears is over.
	EventCall EventKind = "call"
	// EventTyping says that Username is writing a message. It isn't stored either.
	EventTyping EventKind = "typing"
)

// Event is news for the open pages of one person. Except for calls and typing,
// everything in it is already stored: whoever misses it finds it by loading the
// page.
type Event struct {
	Kind         EventKind
	Username     string
	Notification *domain.Notification
	Message      *domain.Message
	Signal       *domain.Signal
}

// Live reaches people who have the site open.
type Live interface {
	Online(accountID string) bool
	// Send never waits: a page that can't keep up is disconnected.
	Send(accountID string, event Event)
	// EndSession disconnects the pages of one session, EndAccount all of them.
	EndSession(sessionHash []byte)
	EndAccount(accountID string)
}
