package tables

import "errors"

var (
	ErrInvalidTableID     = errors.New("invalid table id")
	ErrInvalidTableNumber = errors.New("invalid table number")
)

type Table struct {
	id     int64
	number int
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
