package service

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"wheres-my-pizza/internal/notification/domain/models"
)

type NotificationService struct {
	logger *slog.Logger
}

func NewNotificationService(logger *slog.Logger) *NotificationService {
	return &NotificationService{
		logger: logger,
	}
}

func (n *NotificationService) ProcessStatusUpdate(data []byte) error {
	var message models.StatusUpdateMessage
	if err := json.Unmarshal(data, &message); err != nil {
		n.logger.Error("message_parse_failed",
			slog.String("action", "message_parse_failed"),
			slog.String("error", err.Error()),
		)
		return fmt.Errorf("failed to parse message: %w", err)
	}

	n.logger.Debug("notification_received",
		slog.String("action", "notification_received"),
		slog.String("order_number", message.OrderNumber),
		slog.String("new_status", message.NewStatus),
		slog.String("old_status", message.OldStatus),
		slog.String("changed_by", message.ChangedBy),
	)

	// Print human-readable notification to stdout
	fmt.Printf("Notification for order %s: Status changed from '%s' to '%s' by %s.\n",
		message.OrderNumber,
		message.OldStatus,
		message.NewStatus,
		message.ChangedBy,
	)

	return nil
}
