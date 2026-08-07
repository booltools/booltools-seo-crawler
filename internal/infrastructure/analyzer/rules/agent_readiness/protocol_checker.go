package agent_readiness

import (
	"net/http"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type ProtocolChecker struct{}

func (c *ProtocolChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule
	rules = append(rules, c.checkAPICatalog(result))
	rules = append(rules, c.checkOAuthDiscovery(result))
	rules = append(rules, c.checkOAuthProtectedResource(result))
	rules = append(rules, c.checkAuthMd(result))
	rules = append(rules, c.checkMCPServerCard(result))
	rules = append(rules, c.checkAgentSkillsIndex(result))
	return rules
}

func (c *ProtocolChecker) checkAPICatalog(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_protocol_api_catalog", valueobject.CategoryAgentReadiness, valueobject.SeverityMedium)

	if result.AgentReadiness.APICatalog.StatusCode == http.StatusOK {
		rule.Pass("API Catalog found at /.well-known/api-catalog (RFC 9727)")
	} else {
		rule.Fail(
			"API Catalog not found",
			"Create /.well-known/api-catalog returning application/linkset+json with a \"linkset\" array. Each entry should include an \"anchor\" URL for the API and link relations for service-desc (OpenAPI spec), service-doc (documentation), and status (health endpoint). See RFC 9727 for details.",
		)
	}
	return rule
}

func (c *ProtocolChecker) checkOAuthDiscovery(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_protocol_oauth_discovery", valueobject.CategoryAgentReadiness, valueobject.SeverityMedium)

	oauthFound := result.AgentReadiness.OAuthServer.StatusCode == http.StatusOK
	oidcFound := result.AgentReadiness.OpenIDConfig.StatusCode == http.StatusOK

	if oauthFound || oidcFound {
		rule.Pass("OAuth/OIDC discovery metadata found")
	} else {
		rule.Fail(
			"No OAuth/OIDC discovery metadata found",
			"If your site has protected APIs, publish /.well-known/openid-configuration (for OpenID Connect) or /.well-known/oauth-authorization-server (for pure OAuth 2.0) with your issuer, authorization_endpoint, token_endpoint, jwks_uri, and grant_types_supported.",
		)
	}
	return rule
}

func (c *ProtocolChecker) checkOAuthProtectedResource(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_protocol_oauth_protected", valueobject.CategoryAgentReadiness, valueobject.SeverityLow)

	if result.AgentReadiness.OAuthProtectedRes.StatusCode == http.StatusOK {
		rule.Pass("OAuth Protected Resource Metadata found at /.well-known/oauth-protected-resource")
	} else {
		rule.Warn(
			"No OAuth Protected Resource Metadata found",
			"Publish /.well-known/oauth-protected-resource with your resource identifier, authorization_servers (list of OAuth/OIDC issuer URLs), and scopes_supported. This tells agents how to obtain access tokens for your protected APIs. See RFC 9728 for details.",
		)
	}
	return rule
}

func (c *ProtocolChecker) checkAuthMd(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_protocol_auth_md", valueobject.CategoryAgentReadiness, valueobject.SeverityLow)

	if result.AgentReadiness.AuthMd.StatusCode == http.StatusOK {
		rule.Pass("Auth.md found at /auth.md for agent registration")
	} else {
		rule.Warn(
			"auth.md not found",
			"Serve /auth.md at the site root with agent registration instructions, publish /.well-known/oauth-protected-resource, and include an agent_auth block in /.well-known/oauth-authorization-server with register_uri and supported identity types.",
		)
	}
	return rule
}

func (c *ProtocolChecker) checkMCPServerCard(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_protocol_mcp_server_card", valueobject.CategoryAgentReadiness, valueobject.SeverityMedium)

	cardFound := result.AgentReadiness.MCPServerCard.StatusCode == http.StatusOK
	cardsFound := result.AgentReadiness.MCPServerCards.StatusCode == http.StatusOK
	mcpJsonFound := result.AgentReadiness.MCPJson.StatusCode == http.StatusOK

	if cardFound || cardsFound || mcpJsonFound {
		rule.Pass("MCP Server Card found for agent discovery")
	} else {
		rule.Fail(
			"MCP Server Card not found",
			"Serve an MCP Server Card at /.well-known/mcp/server-card.json with serverInfo (name, version), transport endpoint, and capabilities. The schema is being standardized via the Model Context Protocol specification.",
		)
	}
	return rule
}

func (c *ProtocolChecker) checkAgentSkillsIndex(result crawler.CrawlResult) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("agent_protocol_agent_skills", valueobject.CategoryAgentReadiness, valueobject.SeverityMedium)

	indexFound := result.AgentReadiness.AgentSkillsIndex.StatusCode == http.StatusOK
	legacyFound := result.AgentReadiness.AgentSkillsLegacy.StatusCode == http.StatusOK

	if indexFound || legacyFound {
		rule.Pass("Agent Skills discovery index found")
	} else {
		rule.Fail(
			"Agent Skills index not found",
			"Publish a skills discovery index at /.well-known/agent-skills/index.json (per the Agent Skills Discovery RFC v0.2.0). Include a $schema field, and a skills array where each entry has name, type, description, url, and a sha256 digest.",
		)
	}
	return rule
}
