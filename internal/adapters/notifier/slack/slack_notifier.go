package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/domain"
	"github.com/Ehsan-Eghbali/secret-expiry-notifier/internal/observability"
)

// Slack implements the Notifier port by posting simple text messages to a Slack incoming webhook.
type Slack struct {
	webhookURL string
	logger     *observability.Logger
	client     *http.Client
}

func New(webhookURL string, logger *observability.Logger) *Slack {
	return &Slack{
		webhookURL: webhookURL,
		logger:     logger,
		client:     &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *Slack) Name() string { return "slack" }

func (s *Slack) Notify(ctx context.Context, findings []domain.Finding) error {
	if s.webhookURL == "" {
		s.logger.Warnf("slack webhook not set; skipping notification")
		return nil
	}
	if len(findings) == 0 {
		return nil
	}

	var b strings.Builder
	b.WriteString("*Secret/Cert Expiry Alert*:\n")
	for _, f := range findings {
		emoji := emojiFor(f.Severity)
		line := fmt.Sprintf("%s `%s` expires in *%d* days (on %s) [src=%s]",
			emoji, f.Identifier, f.DaysLeft, f.NotAfter.Format(time.RFC3339), f.Source)
		b.WriteString("• " + line + "\n")
	}

	payload := map[string]string{"text": b.String()}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, s.webhookURL, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("slack post: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("slack non-2xx: %s", resp.Status)
	}
	return nil
}

func emojiFor(sv domain.Severity) string {
	switch sv {
	case domain.SeverityOK:
		return "✅"
	case domain.SeverityWarn:
		return "⚠️"
	case domain.SeverityCritical:
		return "🚨"
	case domain.SeverityPanic:
		return "🧨"
	default:
		return "ℹ️"
	}
}
