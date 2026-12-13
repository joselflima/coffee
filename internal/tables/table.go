// Technical decisions
// 2026-12-13:
// - add activeSession to validate if
// 	 a session is already running or not.
// - add lock to prevent that two users
//	 concurrently create two sessions for
//	 the same table at the same time

package tables

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrInvalidTableID        = errors.New("invalid table id")
	ErrInvalidTableNumber    = errors.New("invalid table number")
	ErrTableAlreadyOccupied  = errors.New("table already has an open session")
	ErrTableHasNoOpenSession = errors.New("table has no open session")
)

type Table struct {
	id            int64
	number        int
	activeSession *TableSession
	mu            sync.Mutex
}

func NewTable(id int64, number int) (*Table, error) {
	if id <= 0 {
		return nil, ErrInvalidTableID
	}

	if number <= 0 {
		return nil, ErrInvalidTableNumber
	}

	return &Table{
		id:     id,
		number: number,
	}, nil
}

func (t *Table) ID() int64 {
	return t.id
}

func (t *Table) Number() int {
	return t.number
}

func (t *Table) HasOpenSession() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.hasOpenSessionLocked()
}

func (t *Table) OpenSession(
	sessionID int64,
	openedAt time.Time,
) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.hasOpenSessionLocked() {
		return ErrTableAlreadyOccupied
	}

	session, err := NewTableSession(sessionID, t.id, openedAt)
	if err != nil {
		return err
	}

	t.activeSession = session

	return nil
}

func (t *Table) CloseSession(
	closedAt time.Time,
) (*TableSession, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.hasOpenSessionLocked() {
		return nil, ErrTableHasNoOpenSession
	}

	if err := t.activeSession.Close(closedAt); err != nil {
		return nil, err
	}

	closedSession := t.activeSession

	t.activeSession = nil

	return closedSession, nil
}

// Private

func (t *Table) hasOpenSessionLocked() bool {
	return t.activeSession != nil
}
