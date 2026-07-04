package sdk_test

import (
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/sdk"
)

func TestShouldAnalyzeURL_FullURLPattern(t *testing.T) {
	onlyURLs := []string{"https://example.com/marketplace/*"}
	if !sdk.ShouldAnalyzeURL("http://localhost:3000/marketplace/shoes", nil, onlyURLs) {
		t.Error("expected full URL pattern to extract path and match /marketplace/shoes")
	}
	if sdk.ShouldAnalyzeURL("http://localhost:3000/blog", nil, onlyURLs) {
		t.Error("expected /blog to be excluded")
	}
}

func TestShouldAnalyzeURL_DomainPatternWithoutScheme(t *testing.T) {
	excludeURLs := []string{"example.com/admin/*"}
	if sdk.ShouldAnalyzeURL("http://localhost:3000/admin/settings", excludeURLs, nil) {
		t.Error("expected domain pattern without scheme to extract path and exclude /admin/settings")
	}
	if !sdk.ShouldAnalyzeURL("http://localhost:3000/blog", excludeURLs, nil) {
		t.Error("expected /blog to pass")
	}
}

func TestApplyURLMappings_BasicMapping(t *testing.T) {
	mappings := []valueobject.URLMapping{
		{From: "example.com/marketplace", To: "localhost:3000/marketplace"},
	}
	result := valueobject.ApplyURLMappings("https://example.com/marketplace/shoes", mappings)
	expected := "http://localhost:3000/marketplace/shoes"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestApplyURLMappings_WildcardMapping(t *testing.T) {
	mappings := []valueobject.URLMapping{
		{From: "example.com/marketplace/*", To: "localhost:3000/marketplace/*"},
	}
	result := valueobject.ApplyURLMappings("https://example.com/marketplace/shoes/nike", mappings)
	expected := "http://localhost:3000/marketplace/shoes/nike"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestApplyURLMappings_NoMatch(t *testing.T) {
	mappings := []valueobject.URLMapping{
		{From: "example.com/marketplace/*", To: "localhost:3000/marketplace/*"},
	}
	original := "https://example.com/blog/post-1"
	result := valueobject.ApplyURLMappings(original, mappings)
	if result != original {
		t.Errorf("expected URL to be unchanged, got %s", result)
	}
}

func TestApplyURLMappings_MultipleMappings(t *testing.T) {
	mappings := []valueobject.URLMapping{
		{From: "example.com/marketplace/*", To: "localhost:3000/marketplace/*"},
		{From: "example.com/blog/*", To: "localhost:3001/blog/*"},
	}

	marketplaceResult := valueobject.ApplyURLMappings("https://example.com/marketplace/item", mappings)
	if marketplaceResult != "http://localhost:3000/marketplace/item" {
		t.Errorf("expected marketplace mapping, got %s", marketplaceResult)
	}

	blogResult := valueobject.ApplyURLMappings("https://example.com/blog/post-1", mappings)
	if blogResult != "http://localhost:3001/blog/post-1" {
		t.Errorf("expected blog mapping, got %s", blogResult)
	}

	homeResult := valueobject.ApplyURLMappings("https://example.com/", mappings)
	if homeResult != "https://example.com/" {
		t.Errorf("expected homepage to remain unchanged, got %s", homeResult)
	}
}

func TestApplyURLMappings_DomainOnlyMapping(t *testing.T) {
	mappings := []valueobject.URLMapping{
		{From: "production.example.com", To: "localhost:3000"},
	}
	result := valueobject.ApplyURLMappings("https://production.example.com/any/path", mappings)
	expected := "http://localhost:3000/any/path"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestApplyURLMappings_PreservesQueryAndFragment(t *testing.T) {
	mappings := []valueobject.URLMapping{
		{From: "example.com", To: "localhost:3000"},
	}
	result := valueobject.ApplyURLMappings("https://example.com/page?foo=bar#section", mappings)
	expected := "http://localhost:3000/page?foo=bar#section"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestApplyURLMappings_EmptyMappings(t *testing.T) {
	original := "https://example.com/page"
	result := valueobject.ApplyURLMappings(original, nil)
	if result != original {
		t.Errorf("expected URL unchanged with no mappings, got %s", result)
	}
}

func TestApplyURLMappingsBatch(t *testing.T) {
	mappings := []valueobject.URLMapping{
		{From: "example.com/shop", To: "localhost:3000/shop"},
	}
	urls := []string{
		"https://example.com/shop/item1",
		"https://example.com/shop/item2",
		"https://example.com/blog/post",
	}
	results := valueobject.ApplyURLMappingsBatch(urls, mappings)

	if results[0] != "http://localhost:3000/shop/item1" {
		t.Errorf("expected first URL mapped, got %s", results[0])
	}
	if results[1] != "http://localhost:3000/shop/item2" {
		t.Errorf("expected second URL mapped, got %s", results[1])
	}
	if results[2] != "https://example.com/blog/post" {
		t.Errorf("expected third URL unchanged, got %s", results[2])
	}
}

func makeRules() []valueobject.AuditRule {
	return []valueobject.AuditRule{
		{Key: "title_exists", Category: valueobject.CategoryOnPage, Severity: valueobject.SeverityHigh, Result: valueobject.RuleResultFail},
		{Key: "h1_count", Category: valueobject.CategoryOnPage, Severity: valueobject.SeverityHigh, Result: valueobject.RuleResultPass},
		{Key: "og_locale", Category: valueobject.CategorySocial, Severity: valueobject.SeverityLow, Result: valueobject.RuleResultFail},
		{Key: "twitter_site", Category: valueobject.CategorySocial, Severity: valueobject.SeverityLow, Result: valueobject.RuleResultWarning},
		{Key: "mobile_viewport", Category: valueobject.CategoryMobile, Severity: valueobject.SeverityCritical, Result: valueobject.RuleResultPass},
	}
}

func TestFilterRules_NoFilters(t *testing.T) {
	rules := makeRules()
	filtered := sdk.FilterRules(rules, nil, nil)

	if len(filtered) != 5 {
		t.Errorf("expected all 5 rules, got %d", len(filtered))
	}
}

func TestFilterRules_Ignore(t *testing.T) {
	rules := makeRules()
	filtered := sdk.FilterRules(rules, []string{"og_locale", "twitter_site"}, nil)

	if len(filtered) != 3 {
		t.Errorf("expected 3 rules after ignoring 2, got %d", len(filtered))
	}
	for _, rule := range filtered {
		if rule.Key == "og_locale" || rule.Key == "twitter_site" {
			t.Errorf("rule %s should have been filtered out", rule.Key)
		}
	}
}

func TestFilterRules_Only(t *testing.T) {
	rules := makeRules()
	filtered := sdk.FilterRules(rules, nil, []string{"title_exists", "h1_count"})

	if len(filtered) != 2 {
		t.Errorf("expected 2 rules with only filter, got %d", len(filtered))
	}
}

func TestFilterRules_IgnoreAndOnly(t *testing.T) {
	rules := makeRules()
	filtered := sdk.FilterRules(rules, []string{"h1_count"}, []string{"title_exists", "h1_count"})

	if len(filtered) != 1 {
		t.Errorf("expected 1 rule (title_exists), got %d", len(filtered))
	}
	if filtered[0].Key != "title_exists" {
		t.Errorf("expected title_exists, got %s", filtered[0].Key)
	}
}

func TestShouldAnalyzeURL_NoFilters(t *testing.T) {
	if !sdk.ShouldAnalyzeURL("http://localhost:3000/page", nil, nil) {
		t.Error("expected all URLs to pass with no filters")
	}
}

func TestShouldAnalyzeURL_ExcludeExactPath(t *testing.T) {
	excludeURLs := []string{"/admin"}
	if sdk.ShouldAnalyzeURL("http://localhost:3000/admin", excludeURLs, nil) {
		t.Error("expected /admin to be excluded")
	}
	if !sdk.ShouldAnalyzeURL("http://localhost:3000/blog", excludeURLs, nil) {
		t.Error("expected /blog to pass")
	}
}

func TestShouldAnalyzeURL_ExcludeWildcard(t *testing.T) {
	excludeURLs := []string{"/admin/*"}
	if sdk.ShouldAnalyzeURL("http://localhost:3000/admin/settings", excludeURLs, nil) {
		t.Error("expected /admin/settings to be excluded")
	}
	if sdk.ShouldAnalyzeURL("http://localhost:3000/admin/users/123", excludeURLs, nil) {
		t.Error("expected /admin/users/123 to be excluded")
	}
	if !sdk.ShouldAnalyzeURL("http://localhost:3000/blog/post", excludeURLs, nil) {
		t.Error("expected /blog/post to pass")
	}
}

func TestShouldAnalyzeURL_OnlyExactPath(t *testing.T) {
	onlyURLs := []string{"/marketplace"}
	if !sdk.ShouldAnalyzeURL("http://localhost:3000/marketplace", nil, onlyURLs) {
		t.Error("expected /marketplace to be included")
	}
	if sdk.ShouldAnalyzeURL("http://localhost:3000/blog", nil, onlyURLs) {
		t.Error("expected /blog to be excluded")
	}
}

func TestShouldAnalyzeURL_OnlyWildcard(t *testing.T) {
	onlyURLs := []string{"/marketplace/*"}
	if !sdk.ShouldAnalyzeURL("http://localhost:3000/marketplace/shoes", nil, onlyURLs) {
		t.Error("expected /marketplace/shoes to be included")
	}
	if !sdk.ShouldAnalyzeURL("http://localhost:3000/marketplace/shoes/nike", nil, onlyURLs) {
		t.Error("expected /marketplace/shoes/nike to be included")
	}
	if sdk.ShouldAnalyzeURL("http://localhost:3000/blog/post", nil, onlyURLs) {
		t.Error("expected /blog/post to be excluded")
	}
}

func TestShouldAnalyzeURL_MultiplePatterns(t *testing.T) {
	onlyURLs := []string{"/marketplace/*", "/blog/*", "/"}
	if !sdk.ShouldAnalyzeURL("http://example.com/", nil, onlyURLs) {
		t.Error("expected / to be included")
	}
	if !sdk.ShouldAnalyzeURL("http://example.com/marketplace/item", nil, onlyURLs) {
		t.Error("expected /marketplace/item to be included")
	}
	if !sdk.ShouldAnalyzeURL("http://example.com/blog/post-1", nil, onlyURLs) {
		t.Error("expected /blog/post-1 to be included")
	}
	if sdk.ShouldAnalyzeURL("http://example.com/admin/panel", nil, onlyURLs) {
		t.Error("expected /admin/panel to be excluded")
	}
}

func TestShouldAnalyzeURL_TrailingSlashNormalization(t *testing.T) {
	onlyURLs := []string{"/privacy"}
	if !sdk.ShouldAnalyzeURL("http://localhost:3000/privacy/", nil, onlyURLs) {
		t.Error("expected /privacy/ to match /privacy pattern")
	}
}

func TestShouldAnalyzeURL_CaseInsensitive(t *testing.T) {
	onlyURLs := []string{"/Blog/*"}
	if !sdk.ShouldAnalyzeURL("http://localhost:3000/blog/post", nil, onlyURLs) {
		t.Error("expected case-insensitive matching")
	}
}
