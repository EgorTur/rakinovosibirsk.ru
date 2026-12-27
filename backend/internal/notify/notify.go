// Package notify sends notifications about new orders.
package notify

import (
	"context"
	"log/slog"

	"github.com/EgorTur/rakinovosibirsk.ru/backend/internal/domain"
)

// Notifier delivers an order-created event to the configured recipients.
type Notifier interface {
	OrderCreated(ctx context.Context, order domain.Order) error
}

// LogNotifier writes notifications to the application log.
// Email/Telegram/WhatsApp channels are TODO until recipients and credentials are confirmed.
type LogNotifier struct {
	logger *slog.Logger
}

// NewLogNotifier creates a logger-backed notifier.
func NewLogNotifier(logger *slog.Logger) *LogNotifier {
	return &LogNotifier{logger: logger}
}

// OrderCreated logs the full order payload for operators.
func (n *LogNotifier) OrderCreated(ctx context.Context, order domain.Order) error {
	n.logger.InfoContext(ctx, "new order",
		"number", order.Number,
		"total_kopecks", order.TotalKopecks,
		"items_count", order.ItemsCount,
		"customer_name", order.Customer.Name,
		"customer_phone", order.Customer.Phone,
		"fulfillment", order.Fulfillment.Method,
		"address", order.Fulfillment.Address,
		"desired_at", order.Fulfillment.DesiredAt,
		"comment", order.Comment,
		"status", order.Status,
	)
	return nil
}
