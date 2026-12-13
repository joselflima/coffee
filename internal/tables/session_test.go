package tables

import (
	"errors"
	"testing"
	"time"
)

func TestValidTableSessionCreation(t *testing.T) {
	// Arrange
	var id int64 = 1
	var tableID int64 = 1
	openedAt := time.Date(
		2026, 12, 13, 9, 0, 0, 0, time.UTC,
	)

	// Act
	session, err := NewTableSession(id, tableID, openedAt)

	// Assert
	if err != nil {
		t.Fatal(err)
	}

	if session == nil {
		t.Fatal("expected table session, got nil")
	}

	if session.id != id {
		t.Errorf("expected session id %d, got %d", id, session.id)
	}

	if session.tableID != tableID {
		t.Errorf("expected table id %d, got %d", tableID, session.tableID)
	}

	if !session.openedAt.Equal(openedAt) {
		t.Errorf("expected opened at %v, got %v", openedAt, session.openedAt)
	}

	if !session.IsOpen() {
		t.Error("expected new session to be open")
	}
}

func TestInvalidTableSessionCreation(t *testing.T) {
	openedAt := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		id       int64
		tableID  int64
		openedAt time.Time
		wantErr  error
	}{
		{"negative session id", -1, 10, openedAt, ErrInvalidTableSessionID},
		{"zero session id", 0, 10, openedAt, ErrInvalidTableSessionID},
		{"negative table id", 1, -1, openedAt, ErrInvalidTableID},
		{"zero table id", 1, 0, openedAt, ErrInvalidTableID},
		{"zero opening time", 1, 10, time.Time{}, ErrInvalidSessionTime},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session, err := NewTableSession(tt.id, tt.tableID, tt.openedAt)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected %v, got %v", tt.wantErr, err)
			}

			if session != nil {
				t.Error("expected nil session")
			}
		})
	}
}

func TestClosedSessionDuration(t *testing.T) {
	openedAt := time.Date(
		2026, 12, 13, 9, 0, 0, 0, time.UTC,
	)

	session, err := NewTableSession(1, 10, openedAt)
	if err != nil {
		t.Fatal(err)
	}

	closedAt := openedAt.Add(90 * time.Minute)

	if err := session.Close(closedAt); err != nil {
		t.Fatal(err)
	}

	expected := 90 * time.Minute
	actual := session.Duration(closedAt)

	if actual != expected {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestClosedSessionDurationDoesNotChange(t *testing.T) {
	openedAt := time.Date(
		2026, 12, 13, 9, 0, 0, 0, time.UTC,
	)

	session, err := NewTableSession(1, 10, openedAt)
	if err != nil {
		t.Fatal(err)
	}

	if err := session.Close(openedAt.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	future := openedAt.Add(24 * time.Hour)

	if session.Duration(future) != time.Hour {
		t.Fatal("closed session duration should not change")
	}
}

func TestOpenSessionDuration(t *testing.T) {
	openedAt := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	session, err := NewTableSession(1, 10, openedAt)
	if err != nil {
		t.Fatal(err)
	}

	want := 30 * time.Minute
	if got := session.Duration(openedAt.Add(want)); got != want {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestInvalidSessionClose(t *testing.T) {
	openedAt := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)

	t.Run("closing before opening keeps session open", func(t *testing.T) {
		session, err := NewTableSession(1, 10, openedAt)
		if err != nil {
			t.Fatal(err)
		}

		err = session.Close(openedAt.Add(-time.Minute))
		if !errors.Is(err, ErrClosingBeforeOpening) {
			t.Errorf("expected %v, got %v", ErrClosingBeforeOpening, err)
		}
		if !session.IsOpen() {
			t.Error("expected session to stay open")
		}
	})

	t.Run("closing twice preserves the first closing time", func(t *testing.T) {
		session, err := NewTableSession(1, 10, openedAt)
		if err != nil {
			t.Fatal(err)
		}

		if err := session.Close(openedAt); err != nil {
			t.Fatal(err)
		}

		later := openedAt.Add(time.Hour)
		err = session.Close(later)
		if !errors.Is(err, ErrSessionAlreadyClosed) {
			t.Errorf("expected %v, got %v", ErrSessionAlreadyClosed, err)
		}
		if session.IsOpen() {
			t.Error("expected session to stay closed")
		}
		if got := session.Duration(later); got != 0 {
			t.Errorf("expected zero duration, got %v", got)
		}
	})
}
