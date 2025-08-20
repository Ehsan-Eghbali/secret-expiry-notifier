package ports

import (
	"context"

	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/domain"
)

// Provider is an input port that fetches expiry info from a specific source (TLS, K8s, Vault, FS, ...).
type Provider interface {
	// Collect returns a slice of findings from this provider.
	Collect(ctx context.Context) ([]domain.Finding, error)

	// Name returns a stable provider name (e.g., "tls").
	Name() string
}
