package tlsprovider

import (
	"context"
	"crypto/tls"
	"fmt"
	"github.com/Ehsan-Eghbali/secret-expiry-notifier/config"
	"net"
	"time"

	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/domain"
)

// TLSProvider checks certificate expiry for a static list of endpoints.
type TLSProvider struct {
	timeout   time.Duration
	endpoints []string
}

// NewTLSProvider creates a new TLS provider with a per-connection timeout.
func NewTLSProvider(timeout time.Duration) *TLSProvider {
	return &TLSProvider{timeout: timeout}
}

// SetEndpoints allows injecting endpoints externally.
func (p *TLSProvider) SetEndpoints(eps []string) { p.endpoints = eps }

func (p *TLSProvider) Name() string { return "tls" }

// Collect dials each endpoint with TLS, extracts NotAfter and returns findings.
// NOTE: We deliberately skip certificate verification because we only need expiration,
// and endpoints may be internal or self-signed.
func (p *TLSProvider) Collect(ctx context.Context) ([]domain.Finding, error) {
	out := make([]domain.Finding, 0, len(p.endpoints))
	for _, ep := range p.endpoints {
		f, err := p.check(ep)
		if err != nil {
			// Return a placeholder finding with error metadata (not notified unless daysLeft triggers).
			out = append(out, domain.Finding{
				Source:     p.Name(),
				Identifier: ep,
				NotAfter:   time.Time{},
				DaysLeft:   -1,
				Meta:       map[string]string{"error": err.Error()},
			})
			continue
		}
		out = append(out, f)
	}
	return out, nil
}

func (p *TLSProvider) check(addr string) (domain.Finding, error) {
	var f domain.Finding
	f.Source = p.Name()
	f.Identifier = addr

	d := &net.Dialer{Timeout: p.timeout}
	conn, err := tls.DialWithDialer(d, "tcp", addr, &tls.Config{InsecureSkipVerify: true}) //nolint:gosec
	if err != nil {
		return f, fmt.Errorf("tls dial: %w", err)
	}
	defer conn.Close()

	cs := conn.ConnectionState()
	if len(cs.PeerCertificates) == 0 {
		return f, fmt.Errorf("no peer certs")
	}
	cert := cs.PeerCertificates[0]
	days := int(time.Until(cert.NotAfter).Hours() / 24)

	f.NotAfter = cert.NotAfter
	f.DaysLeft = days
	return f, nil
}

// Helper to construct provider with config in main/service wiring.
func NewFromConfig(cfg config.AppConfig) *TLSProvider {
	p := NewTLSProvider(cfg.Timeout)
	p.SetEndpoints(cfg.Endpoints)
	return p
}
