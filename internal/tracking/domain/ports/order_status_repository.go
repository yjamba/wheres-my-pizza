package ports

import "wheres-my-pizza/internal/tracking/domain/models"

type StatusLogRepository interface {
	Get(orderNumber string) (models.OrderHistory, error)
}
