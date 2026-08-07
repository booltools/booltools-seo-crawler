package analyzer_test

import (
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/internationalization"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

func TestHreflangChecker_NoHreflang(t *testing.T) {
	page := makePageData(`<html><head></head><body></body></html>`)
	checker := &internationalization.HreflangChecker{}
	rules := checker.Check(page)

	if len(rules) != 0 {
		t.Error("expected no rules when no hreflang tags present")
	}
}

func TestHreflangChecker_ValidHreflang(t *testing.T) {
	page := makePageData(`<html><head>
		<link rel="alternate" hreflang="en" href="https://example.com/en/">
		<link rel="alternate" hreflang="pt-BR" href="https://example.com/pt-br/">
		<link rel="alternate" hreflang="x-default" href="https://example.com/">
	</head><body></body></html>`)
	checker := &internationalization.HreflangChecker{}
	rules := checker.Check(page)

	validRule := findRule(rules, "hreflang_valid")
	if validRule == nil || validRule.Result != valueobject.RuleResultPass {
		t.Error("expected hreflang_valid to pass for valid codes")
	}

	xDefaultRule := findRule(rules, "hreflang_x_default")
	if xDefaultRule == nil || xDefaultRule.Result != valueobject.RuleResultPass {
		t.Error("expected hreflang_x_default to pass when present")
	}
}

func TestHreflangChecker_InvalidCode(t *testing.T) {
	page := makePageData(`<html><head>
		<link rel="alternate" hreflang="INVALID" href="https://example.com/invalid/">
	</head><body></body></html>`)
	checker := &internationalization.HreflangChecker{}
	rules := checker.Check(page)

	validRule := findRule(rules, "hreflang_valid")
	if validRule == nil || validRule.Result != valueobject.RuleResultFail {
		t.Error("expected hreflang_valid to fail for invalid language code")
	}
}

func TestHreflangChecker_MissingXDefault(t *testing.T) {
	page := makePageData(`<html><head>
		<link rel="alternate" hreflang="en" href="https://example.com/en/">
	</head><body></body></html>`)
	checker := &internationalization.HreflangChecker{}
	rules := checker.Check(page)

	xDefaultRule := findRule(rules, "hreflang_x_default")
	if xDefaultRule == nil || xDefaultRule.Result != valueobject.RuleResultWarning {
		t.Error("expected hreflang_x_default to warn when missing")
	}
}

func makePageDataWithURL(url string, html string) crawler.PageData {
	page := makePageData(html)
	page.URL = url
	return page
}

func TestHreflangReciprocity_NoHreflang(t *testing.T) {
	result := crawler.CrawlResult{
		Pages: []crawler.PageData{
			makePageData(`<html><head></head><body></body></html>`),
		},
	}
	checker := &internationalization.HreflangReciprocityChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "hreflang_reciprocity")
	if rule == nil || rule.Result != valueobject.RuleResultSkipped {
		t.Error("expected hreflang_reciprocity to skip when no hreflang tags")
	}
}

func TestHreflangReciprocity_ReciprocalLinks(t *testing.T) {
	result := crawler.CrawlResult{
		Pages: []crawler.PageData{
			makePageDataWithURL("https://example.com/en/", `<html><head>
				<link rel="alternate" hreflang="en" href="https://example.com/en/" />
				<link rel="alternate" hreflang="es" href="https://example.com/es/" />
				<link rel="alternate" hreflang="x-default" href="https://example.com/en/" />
			</head><body></body></html>`),
			makePageDataWithURL("https://example.com/es/", `<html><head>
				<link rel="alternate" hreflang="en" href="https://example.com/en/" />
				<link rel="alternate" hreflang="es" href="https://example.com/es/" />
				<link rel="alternate" hreflang="x-default" href="https://example.com/en/" />
			</head><body></body></html>`),
		},
	}
	checker := &internationalization.HreflangReciprocityChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "hreflang_reciprocity")
	if rule == nil || rule.Result != valueobject.RuleResultPass {
		t.Error("expected hreflang_reciprocity to pass when links are reciprocal")
	}
}

func TestHreflangReciprocity_MissingReturnLink(t *testing.T) {
	result := crawler.CrawlResult{
		Pages: []crawler.PageData{
			makePageDataWithURL("https://example.com/en/", `<html><head>
				<link rel="alternate" hreflang="en" href="https://example.com/en/" />
				<link rel="alternate" hreflang="es" href="https://example.com/es/" />
			</head><body></body></html>`),
			makePageDataWithURL("https://example.com/es/", `<html><head>
			</head><body></body></html>`),
		},
	}
	checker := &internationalization.HreflangReciprocityChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "hreflang_reciprocity")
	if rule == nil || rule.Result != valueobject.RuleResultFail {
		t.Error("expected hreflang_reciprocity to fail when target has no return link")
	}
}

func TestHreflangReciprocity_OneWayLinks(t *testing.T) {
	result := crawler.CrawlResult{
		Pages: []crawler.PageData{
			makePageDataWithURL("https://example.com/en/", `<html><head>
				<link rel="alternate" hreflang="es" href="https://example.com/es/" />
				<link rel="alternate" hreflang="fr" href="https://example.com/fr/" />
			</head><body></body></html>`),
			makePageDataWithURL("https://example.com/es/", `<html><head>
				<link rel="alternate" hreflang="en" href="https://example.com/en/" />
			</head><body></body></html>`),
			makePageDataWithURL("https://example.com/fr/", `<html><head>
				<link rel="alternate" hreflang="en" href="https://example.com/en/" />
				<link rel="alternate" hreflang="es" href="https://example.com/es/" />
			</head><body></body></html>`),
		},
	}
	checker := &internationalization.HreflangReciprocityChecker{}
	rules := checker.Check(result)

	rule := findRule(rules, "hreflang_reciprocity")
	if rule == nil || rule.Result != valueobject.RuleResultFail {
		t.Error("expected hreflang_reciprocity to fail when /es/ doesn't link back to /fr/")
	}
}
