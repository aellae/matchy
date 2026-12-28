package domain

import "time"

// Relation is what stands between two people, seen by the one who acts.
type Relation struct {
	// Blocked is true when either of them blocked the other.
	Blocked bool
	// Squished says that the actor squished the other, SquishedYou the opposite.
	Squished, SquishedYou bool
	// Muted means that the other wants no notifications from the actor.
	Muted bool
	// Reported says that the actor already reported the other.
	Reported bool
	// Dates holds what the two have planned and is still ahead.
	Dates []Date
}

// Match reports whether they squished each other.
func (r Relation) Match() bool { return r.Squished && r.SquishedYou }

// ErrNoPerson is the answer for people who don't exist, and for a block in
// either direction, so that a blocked person can't tell the difference.
var ErrNoPerson = NewError(KindNotFound, "We can't find this person.")

// MayMeet is the one check for looking at each other and squishing.
func (r Relation) MayMeet() error {
	if r.Blocked {
		return ErrNoPerson
	}
	return nil
}

// MayTalk is the one check for everything that needs a match.
func (r Relation) MayTalk() error {
	if err := r.MayMeet(); err != nil {
		return err
	}
	if !r.Match() {
		return &Error{Kind: KindForbidden, Code: "no_match", Message: "You can only do this while you are a match."}
	}
	return nil
}

// NotificationKind says what a notification is about.
type NotificationKind string

// The five events of the subject, and those about dates.
const (
	NotifySquish  NotificationKind = "squish"
	NotifyVisit   NotificationKind = "visit"
	NotifyMessage NotificationKind = "message"
	NotifyMatch   NotificationKind = "match"
	NotifyUnmatch NotificationKind = "unmatch"

	NotifyDate          NotificationKind = "date"
	NotifyDateChanged   NotificationKind = "date-changed"
	NotifyDateAccepted  NotificationKind = "date-accepted"
	NotifyDateDeclined  NotificationKind = "date-declined"
	NotifyDateCancelled NotificationKind = "date-cancelled"
)

// Notification tells someone what another person did.
type Notification struct {
	ID        int64
	Kind      NotificationKind
	Username  string
	FirstName string
	PhotoID   string
	At        time.Time
	Read      bool
}

// Outcome is what an action changes. All of it is stored together or not at all.
type Outcome struct {
	Visit bool
	// FirstVisit records a visit only if there has never been one.
	FirstVisit                               bool
	Squish, Unsquish, Block, Unblock, Report bool
	// Message is sent to the other person, unless it is empty.
	Message string
	// Date is added, or replaces the one with the same ID, unless it is nil.
	Date *Date
	// EndDates cancels everything the two have planned.
	EndDates bool
	// Notify tells the other person, unless it is empty.
	Notify NotificationKind
}

func (r Relation) notify(kind NotificationKind) NotificationKind {
	if r.Muted {
		return ""
	}
	return kind
}

// Visit is looking at someone's profile.
func (r Relation) Visit() (Outcome, error) {
	return Outcome{Visit: true, Notify: r.notify(NotifyVisit)}, r.MayMeet()
}

// Squish likes someone. The one who completes a match sees it at once, so only
// the other gets a notification.
func (r Relation) Squish(hasPicture bool) (Outcome, error) {
	if err := r.MayMeet(); err != nil {
		return Outcome{}, err
	}
	if !hasPicture {
		return Outcome{}, &Error{Kind: KindForbidden, Code: "no_picture", Message: "Add a profile picture first, so that they can see who squished them."}
	}
	if r.Squished {
		return Outcome{}, nil
	}
	kind := NotifySquish
	if r.SquishedYou {
		kind = NotifyMatch
	}
	// Everyone who squished also counts as a visitor, or fame could pass 100.
	return Outcome{Squish: true, FirstVisit: true, Notify: r.notify(kind)}, nil
}

// Unsquish takes a squish back. Only the end of a match is news for the other.
func (r Relation) Unsquish() (Outcome, error) {
	if err := r.MayMeet(); err != nil || !r.Squished {
		return Outcome{}, err
	}
	o := Outcome{Unsquish: true}
	if r.Match() {
		o.Notify, o.EndDates = r.notify(NotifyUnmatch), true
	}
	return o, nil
}

// Block ends everything between two people, without telling the other.
func (r Relation) Block() (Outcome, error) { return Outcome{Block: true, EndDates: true}, r.MayMeet() }

// Unblock lets them find each other again. Old squishes don't come back.
func (r Relation) Unblock() (Outcome, error) { return Outcome{Unblock: true}, nil }

// Report records a suspected fake account, once per person.
func (r Relation) Report() (Outcome, error) { return Outcome{Report: !r.Reported}, r.MayMeet() }
