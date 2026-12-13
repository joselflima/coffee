package tables

import (
	"errors"
	"testing"
	"time"
)

func TestConcurrentTableOccupation(t *testing.T) {
	table, err := NewTable(1, 10)
	if err != nil {
		t.Fatal(err)
	}

	const customers = 100

	openedAt := time.Date(
		2026, 12, 13, 12, 0, 0, 0, time.UTC,
	)

	start := make(chan struct{})
	results := make(chan error, customers)

	for i := 0; i < customers; i++ {
		go func(sessionID int64) {
			<-start

			err := table.OpenSession(
				sessionID,
				openedAt,
			)

			results <- err
		}(int64(i + 1))
	}

	close(start)

	successes := 0
	rejected := 0

	for i := 0; i < customers; i++ {
		err := <-results

		switch {
		case err == nil:
			successes++

		case errors.Is(err, ErrTableAlreadyOccupied):
			rejected++

		default:
			t.Errorf("unexpected error: %v", err)
		}
	}

	if successes != 1 {
		t.Errorf(
			"expected 1 successful occupation, got %d",
			successes,
		)
	}

	if rejected != customers-1 {
		t.Errorf(
			"expected %d rejected occupations, got %d",
			customers-1,
			rejected,
		)
	}

	t.Logf(
		"successes: %d, rejected: %d",
		successes,
		rejected,
	)
}
