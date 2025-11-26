package ports

import "wheres-my-pizza/internal/notification/domain/models"

type StatusLogRepository interface {
	Get(orderNumber string) (models.OrderHistory, error)
}
