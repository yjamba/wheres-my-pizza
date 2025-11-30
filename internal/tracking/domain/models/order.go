package models

import "errors"

var (
	ErrOrderNotFound = errors.New("order not found")
)

type Order struct {
	OrderNumber   string
	CurrentStatus string

	UpdatedAt           string
	EstimatedCompeltion string

	ProcessedBy string
}
