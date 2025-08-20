package domain

import "time"

// Finding represents an expiry check result from any Provider.
type Finding struct {
	Source     string            // e.g. "tls"
	Identifier string            // e.g. "api.example.com:443"
	NotAfter   time.Time         // certificate expiration time
	DaysLeft   int               // integer days until expiry
	Severity   Severity          // computed by app layer
	Meta       map[string]string // optional metadata (e.g. CN)
}
