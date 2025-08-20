package domain

// Severity levels for expiring secrets/certificates.
type Severity string

const (
	SeverityOK       Severity = "ok"
	SeverityWarn     Severity = "warn"
	SeverityCritical Severity = "critical"
	SeverityPanic    Severity = "panic"
)

// Rank helps compare severity progression (panic > critical > warn > ok).
func (s Severity) Rank() int {
	switch s {
	case SeverityPanic:
		return 3
	case SeverityCritical:
		return 2
	case SeverityWarn:
		return 1
	default:
		return 0
	}
}
