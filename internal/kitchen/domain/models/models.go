package models

import "time"

type Worker struct {
    ID              uint64
    CreatedAt       time.Time
    Name            string
    Type            string
    Status          string
    LastSeen        time.Time
    OrdersProcessed int
}

type Order struct {
    ID          uint64
    Number      string
    CustomerName string
    Type        string
    Status      string
    ProcessedBy string
    CompletedAt *time.Time
    TotalAmount float64
    Priority    int
}

type OrderStatusLog struct {
    ID        uint64
    CreatedAt time.Time
    OrderID   uint64
    Status    string
    ChangedBy string
    ChangeAt  time.Time
    Notes     string
}