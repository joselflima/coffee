package tables

import (
	"errors"
	"testing"
	"time"
)

func TestValidTableCreation(t *testing.T) {
	// Arrange
	var id int64 = 1
	number := 10

	// Act
	table, err := NewTable(id, number)

	// Assert
	if err != nil {
		t.Fatal(err)
	}

	if table == nil {
		t.Fatal("expected a table, got nil")
	}

	if table.ID() != id {
		t.Errorf("expected id %d, got %d", id, table.ID())
	}

	if table.Number() != number {
		t.Errorf(
			"expected number %d, got %d",
			number,
			table.number,
		)
	}
}

func TestInvalidTableCreation(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		number  int
		wantErr error
	}{
		{
			name:    "negative id",
			id:      -1,
			number:  10,
			wantErr: ErrInvalidTableID,
		},
		{
			name:    "zero id",
			id:      0,
			number:  10,
			wantErr: ErrInvalidTableID,
		},
		{
			name:    "number zero",
			id:      1,
			number:  0,
			wantErr: ErrInvalidTableNumber,
		},
		{
			name:    "negative number",
			id:      1,
			number:  -1,
			wantErr: ErrInvalidTableNumber,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			table, err := NewTable(tt.id, tt.number)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"expected %v, got %v",
					tt.wantErr,
					err,
				)
			}

			if table != nil {
				t.Error("expected nil table")
			}
		})
	}
}

func TestNewTableHasNoOpenSession(t *testing.T) {
	var id int64 = 1
	number := 10

	table, err := NewTable(id, number)
	if err != nil {
		t.Fatal(err)
	}

	if table == nil {
		t.Fatal("expected table, got nil")
	}

	if table.HasOpenSession() {
		t.Error("expected a new table to have no open session")
	}
}

func TestTableOpensSession(t *testing.T) {
	table, err := NewTable(1, 10)
	if err != nil {
		t.Fatal(err)
	}

	const sessionID int64 = 100
	openedAt := time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)
	if err := table.OpenSession(sessionID, openedAt); err != nil {
		t.Fatalf("open session: %v", err)
	}

	if !table.HasOpenSession() {
		t.Fatal("expected the table to have an open session")
	}

	session := table.activeSession
	if session.id != sessionID || session.tableID != table.ID() || !session.openedAt.Equal(openedAt) {
		t.Errorf("expected session %d for table %d opened at %v, got %+v", sessionID, table.ID(), openedAt, session)
	}
}

func TestTableCannotOpenTwoSessions(t *testing.T) {
	table, err := NewTable(1, 10)
	if err != nil {
		t.Fatal(err)
	}

	openedAt := time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)
	if err := table.OpenSession(100, openedAt); err != nil {
		t.Fatalf("open first session: %v", err)
	}
	firstSession := table.activeSession
	if firstSession == nil {
		t.Fatal("expected an active first session")
	}

	err = table.OpenSession(101, openedAt.Add(time.Minute))
	if !errors.Is(err, ErrTableAlreadyOccupied) {
		t.Errorf("expected %v, got %v", ErrTableAlreadyOccupied, err)
	}

	if !table.HasOpenSession() || table.activeSession != firstSession || !firstSession.IsOpen() {
		t.Error("expected the first session to remain open")
	}
}

func TestInvalidSessionIDLeavesTableUnoccupied(t *testing.T) {
	table, err := NewTable(1, 10)
	if err != nil {
		t.Fatal(err)
	}

	openedAt := time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)
	err = table.OpenSession(0, openedAt)
	if !errors.Is(err, ErrInvalidTableSessionID) {
		t.Errorf("expected %v, got %v", ErrInvalidTableSessionID, err)
	}
	if table.HasOpenSession() || table.activeSession != nil {
		t.Error("expected the table to remain unoccupied")
	}
}

func TestCannotCloseUnoccupiedTable(t *testing.T) {
	table, err := NewTable(1, 10)
	if err != nil {
		t.Fatal(err)
	}

	closedAt := time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)
	session, err := table.CloseSession(closedAt)
	if !errors.Is(err, ErrTableHasNoOpenSession) {
		t.Errorf("expected %v, got %v", ErrTableHasNoOpenSession, err)
	}
	if session != nil {
		t.Errorf("expected no closed session, got %+v", session)
	}
}

func TestInvalidClosePreservesActiveSession(t *testing.T) {
	table, err := NewTable(1, 10)
	if err != nil {
		t.Fatal(err)
	}

	openedAt := time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)
	if err := table.OpenSession(100, openedAt); err != nil {
		t.Fatalf("open session: %v", err)
	}
	activeSession := table.activeSession
	if activeSession == nil {
		t.Fatal("expected an active session")
	}

	session, err := table.CloseSession(openedAt.Add(-time.Minute))
	if !errors.Is(err, ErrClosingBeforeOpening) {
		t.Errorf("expected %v, got %v", ErrClosingBeforeOpening, err)
	}
	if session != nil {
		t.Errorf("expected no closed session, got %+v", session)
	}
	if !table.HasOpenSession() || table.activeSession != activeSession || !activeSession.IsOpen() {
		t.Error("expected the original session to remain active and open")
	}
}

func TestTableCanBeReoccupied(t *testing.T) {
	table, err := NewTable(1, 10)
	if err != nil {
		t.Fatal(err)
	}

	const firstID, secondID int64 = 100, 101
	openedAt := time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)
	closedAt := openedAt.Add(30 * time.Minute)
	if err := table.OpenSession(firstID, openedAt); err != nil {
		t.Fatalf("open first session: %v", err)
	}
	firstSession := table.activeSession

	closedSession, err := table.CloseSession(closedAt)
	if err != nil {
		t.Fatalf("close first session: %v", err)
	}
	if closedSession == nil || closedSession != firstSession {
		t.Fatal("expected CloseSession to return the first session")
	}
	if table.HasOpenSession() {
		t.Error("expected the table to become unoccupied after closing")
	}

	reopenedAt := closedAt.Add(time.Minute)
	if err := table.OpenSession(secondID, reopenedAt); err != nil {
		t.Fatalf("open second session: %v", err)
	}
	secondSession := table.activeSession
	if !table.HasOpenSession() || secondSession == nil || secondSession == firstSession {
		t.Fatal("expected a new active session")
	}
	if secondSession.id != secondID || !secondSession.IsOpen() {
		t.Errorf("expected session %d to be open, got %+v", secondID, secondSession)
	}

	if closedSession.id != firstID || closedSession.tableID != table.ID() || !closedSession.openedAt.Equal(openedAt) {
		t.Errorf("expected the original session details to be preserved, got %+v", closedSession)
	}
	if closedSession.closedAt == nil || !closedSession.closedAt.Equal(closedAt) {
		t.Errorf("expected the first session to remain closed at %v, got %+v", closedAt, closedSession)
	}
}
