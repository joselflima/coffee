package tables

import (
	"errors"
	"sync"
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

func TestConcurrentTableLifecycle(t *testing.T) {
	table, err := NewTable(1, 10)
	if err != nil {
		t.Fatal(err)
	}

	const iterations = 100

	openedAt := time.Date(
		2026, 12, 13, 12, 0, 0, 0, time.UTC,
	)
	closedAt := openedAt.Add(time.Hour)

	successfulOpens := 0
	rejectedOpens := 0

	successfulCloses := 0
	rejectedCloses := 0

	occupiedReads := 0
	unoccupiedReads := 0

	var wg sync.WaitGroup

	start := make(chan struct{})

	wg.Add(3)

	// Goroutine A: abrir sessões
	go func() {
		defer wg.Done()

		<-start

		for i := 0; i < iterations; i++ {
			sessionID := int64(i + 1)

			err := table.OpenSession(sessionID, openedAt)

			switch {
			case err == nil:
				successfulOpens++

			case errors.Is(err, ErrTableAlreadyOccupied):
				rejectedOpens++

			default:
				t.Errorf("unexpected opening error: %v", err)
			}
		}
	}()

	// Goroutine B: encerrar sessões
	go func() {
		defer wg.Done()

		<-start

		for i := 0; i < iterations; i++ {
			session, err := table.CloseSession(closedAt)

			switch {
			case err == nil:
				successfulCloses++

				if session == nil {
					t.Error("expected a closed session")
				} else if session.IsOpen() {
					t.Error("expected session to be closed")
				}

			case errors.Is(err, ErrTableHasNoOpenSession):
				rejectedCloses++

			default:
				t.Errorf("unexpected closing error: %v", err)
			}
		}
	}()

	// Goroutine C: consultar ocupação
	go func() {
		defer wg.Done()

		<-start

		for i := 0; i < iterations; i++ {
			if table.HasOpenSession() {
				occupiedReads++
			} else {
				unoccupiedReads++
			}
		}
	}()

	close(start)
	wg.Wait()

	// Assert: validar as invariantes
	t.Logf(
		"opens: %d successful, %d rejected",
		successfulOpens,
		rejectedOpens,
	)

	t.Logf(
		"closes: %d successful, %d rejected",
		successfulCloses,
		rejectedCloses,
	)

	if successfulOpens+rejectedOpens != iterations {
		t.Error("not all opening attempts were accounted for")
	}

	if successfulCloses+rejectedCloses != iterations {
		t.Error("not all closing attempts were accounted for")
	}

	balance := successfulOpens - successfulCloses

	if balance < 0 || balance > 1 {
		t.Errorf("invalid session balance: %d", balance)
	}

	expectedOccupied := balance == 1
	actualOccupied := table.HasOpenSession()

	if actualOccupied != expectedOccupied {
		t.Errorf(
			"expected occupied: %t, got: %t",
			expectedOccupied,
			actualOccupied,
		)
	}

	t.Logf(
		"balance: %d, occupied: %t",
		balance,
		actualOccupied,
	)

	if successfulOpens+rejectedOpens != iterations {
		t.Error("not all opening attempts were accounted for")
	}

	if successfulCloses+rejectedCloses != iterations {
		t.Error("not all closing attempts were accounted for")
	}

	if occupiedReads+unoccupiedReads != iterations {
		t.Error("not all reading attempts were accounted for")
	}

	t.Logf(
		"reads: %d occupied, %d unoccupied",
		occupiedReads,
		unoccupiedReads,
	)
}
