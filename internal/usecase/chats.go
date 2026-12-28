package usecase

import (
	"context"

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

// messagePage is how many messages a chat loads at once.
const messagePage = 50

// Chats covers talking to matches.
type Chats struct {
	Store  port.Chats
	People *People
}

// List returns the chats of this person: one for every match.
func (c *Chats) List(ctx context.Context, accountID string) ([]domain.Chat, error) {
	return c.Store.List(ctx, accountID)
}

// match returns the id of someone this person may talk to.
func (c *Chats) match(ctx context.Context, accountID, username string) (string, error) {
	if !domain.ValidUsername(username) {
		return "", domain.ErrNoPerson
	}
	other, err := c.People.Store.Look(ctx, accountID, username)
	if err != nil {
		return "", err
	}
	return other.ID, other.Relation.MayTalk()
}

// Messages returns messages before the given one, newest first. more is true
// when there are older ones.
func (c *Chats) Messages(ctx context.Context, accountID, username string, before int64) (messages []domain.Message, more bool, err error) {
	otherID, err := c.match(ctx, accountID, username)
	if err != nil {
		return nil, false, err
	}
	messages, err = c.Store.Messages(ctx, accountID, otherID, before, messagePage+1)
	if len(messages) > messagePage {
		return messages[:messagePage], true, err
	}
	return messages, false, err
}

// Say sends a message. The match is checked again for each one.
func (c *Chats) Say(ctx context.Context, actor domain.Account, username, text string) (domain.Message, error) {
	var sent domain.Message
	done, err := c.People.act(ctx, actor, username, func(r domain.Relation) (domain.Outcome, error) { return r.Say(text) })
	if err == nil && done.Message != nil {
		sent = *done.Message
	}
	return sent, err
}

// MarkRead marks what the other wrote as seen, up to a message.
func (c *Chats) MarkRead(ctx context.Context, accountID, username string, upTo int64) error {
	otherID, err := c.match(ctx, accountID, username)
	if err != nil {
		return err
	}
	if err := c.Store.MarkRead(ctx, accountID, otherID, upTo, c.People.Now()); err != nil {
		return err
	}
	c.People.Live.Send(accountID, port.Event{Kind: port.EventChanged})
	return nil
}
