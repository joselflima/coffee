package tables

import (
	"errors"
	"testing"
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

	if table.id != id {
		t.Errorf("expected id %d, got %d", id, table.ID())
	}

	if table.number != number {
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
