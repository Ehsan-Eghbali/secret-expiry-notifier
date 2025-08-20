package service

import (
	"context"
	"github.com/Ehsan-Eghbali/secret-expiry-notifier/config"
	"sort"
	"time"

	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/domain"
	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/observability"
	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/ports"
)

// Notifier is an alias to the output port for convenience.
type Notifier = ports.Notifier

// ScanService orchestrates providers, evaluates severities, deduplicates, and sends notifications.
type ScanService struct {
	cfg       config.AppConfig
	provider  ports.Provider
	notifiers []Notifier
	logger    *observability.Logger

	// in-memory dedup: identifier -> last alert info
	lastAlerts map[string]lastAlert
}

type lastAlert struct {
	severity domain.Severity
	sentAt   time.Time
}

// NewScanService constructs the application service.
func NewScanService(cfg config.AppConfig, provider ports.Provider, notifiers []Notifier, logger *observability.Logger) *ScanService {
	// Inject endpoints into TLS provider if applicable (keeps provider generic).
	if tp, ok := provider.(interface{ SetEndpoints([]string) }); ok {
		tp.SetEndpoints(cfg.Endpoints)
	}
	return &ScanService{
		cfg:        cfg,
		provider:   provider,
		notifiers:  notifiers,
		logger:     logger,
		lastAlerts: make(map[string]lastAlert),
	}
}

// RunOnce executes a single collection-evaluate-notify cycle.
func (s *ScanService) RunOnce(ctx context.Context) error {
	findings, err := collectSafe(s.provider, ctx, s.logger)
	if err != nil {
		s.logger.Warnf("provider returned error: %v", err)
	}

	// Assign severities based on thresholds.
	for i := range findings {
		findings[i].Severity = evaluateSeverity(findings[i].DaysLeft, s.cfg.WarnDays, s.cfg.CriticalDays, s.cfg.PanicDays)
	}

	// Filter by dedup policy and only notify on warn/critical/panic.
	toNotify := s.filterAndRecord(findings)

	if len(toNotify) == 0 {
		s.logger.Infof("no findings to notify")
		return nil
	}

	// Stable ordering for deterministic messages.
	sort.Slice(toNotify, func(i, j int) bool { return toNotify[i].Identifier < toNotify[j].Identifier })

	// Fan-out to notifiers.
	for _, n := range s.notifiers {
		if err := n.Notify(ctx, toNotify); err != nil {
			s.logger.Errorf("notifier %s error: %v", n.Name(), err)
		}
	}
	s.logger.Infof("notified %d finding(s)", len(toNotify))
	return nil
}

func (s *ScanService) filterAndRecord(in []domain.Finding) []domain.Finding {
	out := make([]domain.Finding, 0, len(in))
	for _, f := range in {
		// Only consider warn or higher. Skip ok.
		if f.Severity == domain.SeverityOK {
			continue
		}
		la := s.lastAlerts[f.Identifier]
		if shouldNotify(la, f.Severity, s.cfg.DedupeHours) {
			out = append(out, f)
			s.lastAlerts[f.Identifier] = lastAlert{severity: f.Severity, sentAt: time.Now()}
		}
	}
	return out
}

func evaluateSeverity(daysLeft, warn, critical, panicThr int) domain.Severity {
	switch {
	case daysLeft <= panicThr:
		return domain.SeverityPanic
	case daysLeft <= critical:
		return domain.SeverityCritical
	case daysLeft <= warn:
		return domain.SeverityWarn
	default:
		return domain.SeverityOK
	}
}

func shouldNotify(prev lastAlert, newSev domain.Severity, dedupeHours int) bool {
	// Notify when:
	// 1) Severity escalates, or
	// 2) Dedupe window elapsed.
	if newSev.Rank() > prev.severity.Rank() {
		return true
	}
	if prev.sentAt.IsZero() {
		return true
	}
	if time.Since(prev.sentAt) >= time.Duration(dedupeHours)*time.Hour {
		return true
	}
	return false
}

// collectSafe wraps provider.Collect to keep running on partial errors.
func collectSafe(p ports.Provider, ctx context.Context, logger *observability.Logger) ([]domain.Finding, error) {
	findings, err := p.Collect(ctx)
	if err != nil {
		logger.Warnf("provider %s partial/total error: %v", p.Name(), err)
	}
	return findings, err
}
