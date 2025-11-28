package models

import (
	"errors"
	"time"
)

var (
	ErrWorkerNotFound = errors.New("worker not found")
)

type Worker struct {
	WorkerName      string
	Status          string
	OrdersProcessed int
	LastSeen        time.Time
}
