package models

type Order struct {
	OrderNumber   string
	CurrentStatus string

	UpdatedAt           string
	EstimatedCompeltion string

	ProcessedBy string
}
