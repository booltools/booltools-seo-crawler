package agent_readiness

import (
	"net/http"
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type BotControlChecker struct{}

func (c *BotControlChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule
	rules = append(rules, c.checkContentSignals(result)...)
	rules = append(rules, c.checkWebBotAuth(result)...)
	return rules
}

func (c *BotControlChecker) checkContentSignals(result crawler.CrawlResult) []valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_bot_content_signals", valueobject.CategoryAgentReadiness, valueobject.SeverityMedium)

	if result.RobotsTxt == "" {
		rule.Skip("robots.txt not available")
		return []valueobject.AuditRule{rule}
	}

	lines := strings.Split(result.RobotsTxt, "\n")
	hasContentSignal := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(trimmed), "content-signal:") {
			hasContentSignal = true
			break
		}
	}

	if !hasContentSignal {
		rule.Fail(
			"No Content Signals found in robots.txt",
			"Add Content-Signal directives to your robots.txt declaring preferences for ai-train, search, and ai-input. Example: Content-Signal: ai-train=no, search=yes, ai-input=no",
		)
	} else {
		rule.Pass("Content Signals are declared in robots.txt")
	}
	return []valueobject.AuditRule{rule}
}

func (c *BotControlChecker) checkWebBotAuth(result crawler.CrawlResult) []valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_bot_web_bot_auth", valueobject.CategoryAgentReadiness, valueobject.SeverityLow)

	response := result.AgentReadiness.WebBotAuth
	if response.StatusCode == http.StatusOK {
		rule.Pass("Web Bot Auth directory found at /.well-known/http-message-signatures-directory")
	} else {
		rule.Warn(
			"Web Bot Auth directory not found",
			"Publish a JWKS at /.well-known/http-message-signatures-directory so your site can identify itself when it sends bot or agent requests. Receiving sites can use it to verify those signed requests.",
		)
	}
	return []valueobject.AuditRule{rule}
}
