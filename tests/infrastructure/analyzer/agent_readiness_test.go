package analyzer_test

import (
	"net/http"
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/agent_readiness"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

func makeAgentResult(modifiers ...func(*crawler.CrawlResult)) crawler.CrawlResult {
	result := crawler.CrawlResult{
		BaseURL: "https://example.com",
		Domain:  "example.com",
	}
	for _, modifier := range modifiers {
		modifier(&result)
	}
	return result
}

func withHomepageLinkHeader(linkValue string) func(*crawler.CrawlResult) {
	return func(result *crawler.CrawlResult) {
		headers := http.Header{}
		headers.Set("Link", linkValue)
		result.AgentReadiness.HomepageHeaders = crawler.WellKnownResponse{
			StatusCode: 200,
			Headers:    headers,
		}
	}
}

func withWellKnownOK(path string) func(*crawler.CrawlResult) {
	return func(result *crawler.CrawlResult) {
		response := crawler.WellKnownResponse{StatusCode: 200, ContentType: "application/json", Body: "{}"}
		switch path {
		case "api-catalog":
			result.AgentReadiness.APICatalog = response
		case "oauth-server":
			result.AgentReadiness.OAuthServer = response
		case "openid-config":
			result.AgentReadiness.OpenIDConfig = response
		case "oauth-protected":
			result.AgentReadiness.OAuthProtectedRes = response
		case "auth-md":
			result.AgentReadiness.AuthMd = response
		case "mcp-server-card":
			result.AgentReadiness.MCPServerCard = response
		case "mcp-server-cards":
			result.AgentReadiness.MCPServerCards = response
		case "mcp-json":
			result.AgentReadiness.MCPJson = response
		case "agent-skills":
			result.AgentReadiness.AgentSkillsIndex = response
		case "agent-skills-legacy":
			result.AgentReadiness.AgentSkillsLegacy = response
		case "web-bot-auth":
			result.AgentReadiness.WebBotAuth = response
		case "ucp":
			result.AgentReadiness.UCPProfile = response
		case "acp":
			result.AgentReadiness.ACPDiscovery = response
		}
	}
}

// ──── Discovery Checker Tests ────

func TestDiscoveryChecker_NoLinkHeaders(t *testing.T) {
	result := makeAgentResult()
	checker := &agent_readiness.DiscoveryChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_discover_link_headers")
	if rule == nil || rule.Result != valueobject.RuleResultFail {
		t.Error("expected agent_discover_link_headers to fail when no Link headers")
	}
}

func TestDiscoveryChecker_LinkHeadersWithoutUsefulRels(t *testing.T) {
	result := makeAgentResult(withHomepageLinkHeader(`<https://cdn.example.com>; rel=preconnect`))
	checker := &agent_readiness.DiscoveryChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_discover_link_headers")
	if rule == nil || rule.Result != valueobject.RuleResultWarning {
		t.Error("expected agent_discover_link_headers to warn when no agent-useful rels")
	}
}

func TestDiscoveryChecker_LinkHeadersWithUsefulRels(t *testing.T) {
	result := makeAgentResult(withHomepageLinkHeader(`</.well-known/api-catalog>; rel="api-catalog"`))
	checker := &agent_readiness.DiscoveryChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_discover_link_headers")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_discover_link_headers to pass with api-catalog rel")
	}
}

// ──── Content Checker Tests ────

func TestContentChecker_NoMarkdownSupport(t *testing.T) {
	result := makeAgentResult()
	result.AgentReadiness.MarkdownNegotiation = crawler.WellKnownResponse{
		StatusCode:  200,
		ContentType: "text/html; charset=utf-8",
	}
	checker := &agent_readiness.ContentChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_content_markdown")
	if rule == nil || rule.Result != valueobject.RuleResultFail {
		t.Error("expected agent_content_markdown to fail when HTML returned for markdown request")
	}
}

func TestContentChecker_MarkdownSupported(t *testing.T) {
	result := makeAgentResult()
	result.AgentReadiness.MarkdownNegotiation = crawler.WellKnownResponse{
		StatusCode:  200,
		ContentType: "text/markdown",
		Body:        "# Hello",
	}
	checker := &agent_readiness.ContentChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_content_markdown")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_content_markdown to pass when markdown returned")
	}
}

// ──── Bot Control Checker Tests ────

func TestBotControlChecker_NoContentSignals(t *testing.T) {
	result := makeAgentResult()
	result.RobotsTxt = "User-agent: *\nAllow: /"
	checker := &agent_readiness.BotControlChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_bot_content_signals")
	if rule == nil || rule.Result != valueobject.RuleResultFail {
		t.Error("expected agent_bot_content_signals to fail when no Content-Signal")
	}
}

func TestBotControlChecker_HasContentSignals(t *testing.T) {
	result := makeAgentResult()
	result.RobotsTxt = "User-agent: *\nAllow: /\n\nContent-Signal: ai-train=no, search=yes"
	checker := &agent_readiness.BotControlChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_bot_content_signals")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_bot_content_signals to pass when Content-Signal present")
	}
}

func TestBotControlChecker_MissingRobotsTxt(t *testing.T) {
	result := makeAgentResult()
	result.RobotsTxt = ""
	checker := &agent_readiness.BotControlChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_bot_content_signals")
	if rule == nil || rule.Result != valueobject.RuleResultSkipped {
		t.Error("expected agent_bot_content_signals to skip when robots.txt missing")
	}
}

func TestBotControlChecker_WebBotAuthNotFound(t *testing.T) {
	result := makeAgentResult()
	result.RobotsTxt = "User-agent: *\nAllow: /"
	checker := &agent_readiness.BotControlChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_bot_web_bot_auth")
	if rule == nil || rule.Result != valueobject.RuleResultWarning {
		t.Error("expected agent_bot_web_bot_auth to warn when not found")
	}
}

func TestBotControlChecker_WebBotAuthFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("web-bot-auth"))
	result.RobotsTxt = "User-agent: *\nAllow: /"
	checker := &agent_readiness.BotControlChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_bot_web_bot_auth")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_bot_web_bot_auth to pass when found")
	}
}

// ──── Protocol Checker Tests ────

func TestProtocolChecker_APICatalogNotFound(t *testing.T) {
	result := makeAgentResult()
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_api_catalog")
	if rule == nil || rule.Result != valueobject.RuleResultFail {
		t.Error("expected agent_protocol_api_catalog to fail when not found")
	}
}

func TestProtocolChecker_APICatalogFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("api-catalog"))
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_api_catalog")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_protocol_api_catalog to pass when found")
	}
}

func TestProtocolChecker_OAuthDiscoveryNotFound(t *testing.T) {
	result := makeAgentResult()
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_oauth_discovery")
	if rule == nil || rule.Result != valueobject.RuleResultFail {
		t.Error("expected agent_protocol_oauth_discovery to fail when not found")
	}
}

func TestProtocolChecker_OAuthServerFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("oauth-server"))
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_oauth_discovery")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_protocol_oauth_discovery to pass when OAuth server found")
	}
}

func TestProtocolChecker_OpenIDConfigFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("openid-config"))
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_oauth_discovery")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_protocol_oauth_discovery to pass when OIDC config found")
	}
}

func TestProtocolChecker_MCPServerCardFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("mcp-server-card"))
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_mcp_server_card")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_protocol_mcp_server_card to pass")
	}
}

func TestProtocolChecker_MCPServerCardsFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("mcp-server-cards"))
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_mcp_server_card")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_protocol_mcp_server_card to pass with server-cards.json")
	}
}

func TestProtocolChecker_MCPJsonFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("mcp-json"))
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_mcp_server_card")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_protocol_mcp_server_card to pass with mcp.json")
	}
}

func TestProtocolChecker_AgentSkillsFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("agent-skills"))
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_agent_skills")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_protocol_agent_skills to pass")
	}
}

func TestProtocolChecker_AgentSkillsLegacyFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("agent-skills-legacy"))
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_agent_skills")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_protocol_agent_skills to pass with legacy path")
	}
}

func TestProtocolChecker_AuthMdNotFound(t *testing.T) {
	result := makeAgentResult()
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_auth_md")
	if rule == nil || rule.Result != valueobject.RuleResultWarning {
		t.Error("expected agent_protocol_auth_md to warn when not found")
	}
}

func TestProtocolChecker_AuthMdFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("auth-md"))
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_auth_md")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_protocol_auth_md to pass when found")
	}
}

func TestProtocolChecker_OAuthProtectedNotFound(t *testing.T) {
	result := makeAgentResult()
	checker := &agent_readiness.ProtocolChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_protocol_oauth_protected")
	if rule == nil || rule.Result != valueobject.RuleResultWarning {
		t.Error("expected agent_protocol_oauth_protected to warn when not found")
	}
}

// ──── Commerce Checker Tests ────

func TestCommerceChecker_AllNotFound(t *testing.T) {
	result := makeAgentResult()
	checker := &agent_readiness.CommerceChecker{}
	rules := checker.Check(result)

	commerceKeys := []string{"agent_commerce_x402", "agent_commerce_mpp", "agent_commerce_ucp", "agent_commerce_acp"}
	for _, key := range commerceKeys {
		rule := findRule(rules, key)
		if rule == nil {
			t.Errorf("expected rule %s to exist", key)
			continue
		}
		if rule.Result != valueobject.RuleResultWarning {
			t.Errorf("expected %s to warn when not found, got %s", key, rule.Result)
		}
	}
}

func TestCommerceChecker_UCPFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("ucp"))
	checker := &agent_readiness.CommerceChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_commerce_ucp")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_commerce_ucp to pass when found")
	}
}

func TestCommerceChecker_ACPFound(t *testing.T) {
	result := makeAgentResult(withWellKnownOK("acp"))
	checker := &agent_readiness.CommerceChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_commerce_acp")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_commerce_acp to pass when found")
	}
}

func TestCommerceChecker_MPPWithPaymentExtensions(t *testing.T) {
	result := makeAgentResult()
	result.AgentReadiness.OpenAPIJson = crawler.WellKnownResponse{
		StatusCode:  200,
		ContentType: "application/json",
		Body:        `{"paths": {"/api": {"get": {"x-payment-info": {"amount": 0.01}}}}}`,
	}
	checker := &agent_readiness.CommerceChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_commerce_mpp")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_commerce_mpp to pass when x-payment extensions found")
	}
}

func TestCommerceChecker_X402HomepagePayment(t *testing.T) {
	result := makeAgentResult()
	result.AgentReadiness.HomepageHeaders = crawler.WellKnownResponse{StatusCode: 402}
	checker := &agent_readiness.CommerceChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "agent_commerce_x402")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected agent_commerce_x402 to pass when 402 returned")
	}
}

// ──── All Rules Have Correct Category ────

func TestAgentReadiness_AllRulesHaveCorrectCategory(t *testing.T) {
	result := makeAgentResult()
	result.RobotsTxt = "User-agent: *\nAllow: /"
	result.AgentReadiness.MarkdownNegotiation = crawler.WellKnownResponse{StatusCode: 200, ContentType: "text/html"}

	checkers := []interface{ Check(crawler.CrawlResult) []valueobject.AuditRule }{
		&agent_readiness.DiscoveryChecker{},
		&agent_readiness.ContentChecker{},
		&agent_readiness.BotControlChecker{},
		&agent_readiness.ProtocolChecker{},
		&agent_readiness.CommerceChecker{},
	}

	for _, checker := range checkers {
		rules := checker.Check(result)
		for _, rule := range rules {
			if rule.Category != valueobject.CategoryAgentReadiness {
				t.Errorf("rule %s has category %s, expected agent_readiness", rule.Key, rule.Category)
			}
		}
	}
}
