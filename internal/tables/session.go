// === Technical decisions ===
// 2026-12-13: remove status attribute and use opened/closedAt
// to control session lifetime (analytical data)

package tables

import (
	"errors"
	"time"
)

var (
	ErrInvalidTableSessionID = errors.New("invalid table session id")
	ErrSessionAlreadyClosed  = errors.New("session is already closed")
	ErrInvalidSessionTime    = errors.New("invalid session time")
	ErrClosingBeforeOpening  = errors.New("cannot close session before opening")
)

type TableSession struct {
	id       int64
	tableID  int64
	openedAt time.Time
	closedAt *time.Time
}

func NewTableSession(
	id int64,
	tableID int64,
	openedAt time.Time,
) (*TableSession, error) {
	if id <= 0 {
		return nil, ErrInvalidTableSessionID
	}

	if tableID <= 0 {
		return nil, ErrInvalidTableID
	}

	if openedAt.IsZero() {
		return nil, ErrInvalidSessionTime
	}

	return &TableSession{
		id:       id,
		tableID:  tableID,
		openedAt: openedAt,
		closedAt: nil,
	}, nil
}

func (s *TableSession) Close(closedAt time.Time) error {
	if !s.IsOpen() {
		return ErrSessionAlreadyClosed
	}

	if closedAt.Before(s.openedAt) {
		return ErrClosingBeforeOpening
	}

	s.closedAt = &closedAt

	return nil
}

func (s *TableSession) IsOpen() bool {
	return s.closedAt == nil
}

func (s *TableSession) Duration(now time.Time) time.Duration {
	if s.IsOpen() {
		return now.Sub(s.openedAt)
	}

	return s.closedAt.Sub(s.openedAt)
}
