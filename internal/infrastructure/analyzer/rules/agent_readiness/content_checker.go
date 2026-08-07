package agent_readiness

import (
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type ContentChecker struct{}

func (c *ContentChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule

	markdownRule := valueobject.NewAuditRule("agent_content_markdown", valueobject.CategoryAgentReadiness, valueobject.SeverityMedium)

	markdownResponse := result.AgentReadiness.MarkdownNegotiation
	if markdownResponse.StatusCode == 0 {
		markdownRule.Fail(
			"Could not test markdown content negotiation",
			"Enable Markdown for Agents so requests with Accept: text/markdown return a markdown version of your HTML response. See Cloudflare Docs for implementation details.",
		)
		rules = append(rules, markdownRule)
		return rules
	}

	contentType := strings.ToLower(markdownResponse.ContentType)
	if strings.Contains(contentType, "text/markdown") {
		markdownRule.Pass("Site supports Markdown for Agents content negotiation")
	} else {
		markdownRule.Fail(
			"Site does not support Markdown for Agents",
			"Enable Markdown for Agents so requests with Accept: text/markdown return a markdown version of your HTML response while HTML stays the default for browsers. Confirm the response uses Content-Type: text/markdown.",
		)
	}
	rules = append(rules, markdownRule)
	return rules
}
