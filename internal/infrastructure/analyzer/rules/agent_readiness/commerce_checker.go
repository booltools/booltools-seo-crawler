package agent_readiness

import (
	"net/http"
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type CommerceChecker struct{}

func (c *CommerceChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule
	rules = append(rules, c.checkX402(result))
	rules = append(rules, c.checkMPP(result))
	rules = append(rules, c.checkUCP(result))
	rules = append(rules, c.checkACP(result))
	return rules
}

func (c *CommerceChecker) checkX402(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_commerce_x402", valueobject.CategoryAgentReadiness, valueobject.SeverityLow)

	homepageStatus := result.AgentReadiness.HomepageHeaders.StatusCode
	if homepageStatus == http.StatusPaymentRequired {
		rule.Pass("x402 payment protocol detected on homepage")
		return rule
	}

	apiStatus := result.AgentReadiness.X402API.StatusCode
	if apiStatus == http.StatusPaymentRequired {
		rule.Pass("x402 payment protocol detected on API endpoint")
		return rule
	}

	rule.Warn(
		"x402 payment protocol not detected",
		"Add x402 payment middleware to your API routes to enable AI agents to pay for access via HTTP. Use @x402/express, @x402/hono, or @x402/next middleware with a facilitator URL and wallet address.",
	)
	return rule
}

func (c *CommerceChecker) checkMPP(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_commerce_mpp", valueobject.CategoryAgentReadiness, valueobject.SeverityLow)

	response := result.AgentReadiness.OpenAPIJson
	if response.StatusCode == http.StatusOK && strings.Contains(response.Body, "x-payment") {
		rule.Pass("MPP (Machine Payment Protocol) payment discovery detected via OpenAPI spec")
		return rule
	}

	if response.StatusCode == http.StatusOK {
		rule.Warn(
			"OpenAPI spec found but no MPP x-payment-info extensions detected",
			"Add x-payment-info extensions to payable operations in your OpenAPI document. Each operation should declare intent (charge or session), method (tempo, stripe, lightning), amount, and currency.",
		)
		return rule
	}

	rule.Warn(
		"MPP payment discovery not detected",
		"Publish an OpenAPI document at /openapi.json with x-payment-info extensions on payable operations. Use the MPP SDK (mppx for TypeScript, pympp for Python) to add MPP payment handling.",
	)
	return rule
}

func (c *CommerceChecker) checkUCP(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_commerce_ucp", valueobject.CategoryAgentReadiness, valueobject.SeverityLow)

	if result.AgentReadiness.UCPProfile.StatusCode == http.StatusOK {
		rule.Pass("Universal Commerce Protocol profile found at /.well-known/ucp")
	} else {
		rule.Warn(
			"UCP profile not found",
			"Serve /.well-known/ucp with protocol version, services, capabilities, and endpoints to enable content payments via Universal Commerce Protocol.",
		)
	}
	return rule
}

func (c *CommerceChecker) checkACP(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_commerce_acp", valueobject.CategoryAgentReadiness, valueobject.SeverityLow)

	if result.AgentReadiness.ACPDiscovery.StatusCode == http.StatusOK {
		rule.Pass("ACP discovery document found at /.well-known/acp.json")
	} else {
		rule.Warn(
			"ACP discovery document not found",
			"Serve /.well-known/acp.json with protocol.name \"acp\", protocol.version, api_base_url, supported transports, and capabilities.services so agents can discover your ACP implementation.",
		)
	}
	return rule
}
