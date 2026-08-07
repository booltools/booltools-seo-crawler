package agent_readiness

import (
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

var agentUsefulRelTypes = []string{
	"api-catalog",
	"service-doc",
	"service-desc",
	"service-meta",
	"describedby",
	"status",
	"alternate",
	"search",
}

type DiscoveryChecker struct{}

func (c *DiscoveryChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule

	linkHeaderRule := valueobject.NewAuditRule("agent_discover_link_headers", valueobject.CategoryAgentReadiness, valueobject.SeverityMedium)

	homepageHeaders := result.AgentReadiness.HomepageHeaders.Headers
	linkValues := homepageHeaders.Values("Link")
	if len(linkValues) == 0 {
		linkHeaderRule.Fail(
			"No Link response headers found on homepage",
			"Add Link response headers to your homepage that point agents to useful resources. For example: Link: </.well-known/api-catalog>; rel=\"api-catalog\" to advertise your API catalog.",
		)
		rules = append(rules, linkHeaderRule)
		return rules
	}

	allLinks := strings.Join(linkValues, ", ")
	foundUseful := false
	for _, relType := range agentUsefulRelTypes {
		if strings.Contains(strings.ToLower(allLinks), "rel=\""+relType+"\"") || strings.Contains(strings.ToLower(allLinks), "rel="+relType) {
			foundUseful = true
			break
		}
	}

	if !foundUseful {
		linkHeaderRule.Warn(
			"Link headers present but no agent-useful relation types found",
			"Add Link response headers with agent-useful rel types like api-catalog, service-doc, service-desc, or describedby. Example: Link: </.well-known/api-catalog>; rel=\"api-catalog\"",
		)
	} else {
		linkHeaderRule.Pass("Homepage has Link headers with agent-useful relation types")
	}
	rules = append(rules, linkHeaderRule)
	return rules
}
