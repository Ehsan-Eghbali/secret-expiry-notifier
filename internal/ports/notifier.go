package ports

import (
	"context"

	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/domain"
)

// Notifier is an output port that delivers alerts to external systems (Slack, Email, PagerDuty...).
type Notifier interface {
	Notify(ctx context.Context, findings []domain.Finding) error
	Name() string
}
