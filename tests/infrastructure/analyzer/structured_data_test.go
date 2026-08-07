package analyzer_test

import (
	"testing"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/analyzer/rules/structured_data"
)

func TestJsonLdChecker_NoStructuredData(t *testing.T) {
	page := makePageData(`<html><head></head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	existsRule := findRule(rules, "jsonld_exists")
	if existsRule == nil || existsRule.Result != valueobject.RuleResultFail {
		t.Error("expected jsonld_exists to fail when no JSON-LD found")
	}
}

func TestJsonLdChecker_ValidJSONLD(t *testing.T) {
	page := makePageData(`<html><head>
		<script type="application/ld+json">{"@type":"Organization","name":"Example","url":"https://example.com"}</script>
	</head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	existsRule := findRule(rules, "jsonld_exists")
	if existsRule == nil || existsRule.Result != valueobject.RuleResultPass {
		t.Error("expected jsonld_exists to pass")
	}

	validRule := findRule(rules, "jsonld_valid")
	if validRule == nil || validRule.Result != valueobject.RuleResultPass {
		t.Error("expected jsonld_valid to pass for valid JSON")
	}
}

func TestJsonLdChecker_InvalidJSON(t *testing.T) {
	page := makePageData(`<html><head>
		<script type="application/ld+json">{invalid json here}</script>
	</head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	validRule := findRule(rules, "jsonld_valid")
	if validRule == nil || validRule.Result != valueobject.RuleResultFail {
		t.Error("expected jsonld_valid to fail for invalid JSON")
	}
}

func TestJsonLdChecker_WithBreadcrumb(t *testing.T) {
	page := makePageData(`<html><head>
		<script type="application/ld+json">{"@type":"BreadcrumbList","itemListElement":[]}</script>
	</head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	breadcrumbRule := findRule(rules, "jsonld_breadcrumb")
	if breadcrumbRule == nil || breadcrumbRule.Result != valueobject.RuleResultPass {
		t.Error("expected jsonld_breadcrumb to pass when BreadcrumbList present")
	}
}

func TestJsonLdChecker_NoBreadcrumb(t *testing.T) {
	page := makePageData(`<html><head>
		<script type="application/ld+json">{"@type":"Organization","name":"Example"}</script>
	</head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	breadcrumbRule := findRule(rules, "jsonld_breadcrumb")
	if breadcrumbRule == nil || breadcrumbRule.Result != valueobject.RuleResultWarning {
		t.Error("expected jsonld_breadcrumb to warn when missing")
	}
}

func TestJsonLdChecker_DuplicateTypes(t *testing.T) {
	page := makePageData(`<html><head>
		<script type="application/ld+json">{"@type":"Organization","name":"Example"}</script>
		<script type="application/ld+json">{"@type":"Organization","name":"Example Inc","url":"https://example.com"}</script>
	</head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	duplicateRule := findRule(rules, "jsonld_duplicate_types")
	if duplicateRule == nil || duplicateRule.Result != valueobject.RuleResultFail {
		t.Error("expected jsonld_duplicate_types to fail when same type in multiple blocks")
	}
}

func TestJsonLdChecker_NoDuplicateTypes(t *testing.T) {
	page := makePageData(`<html><head>
		<script type="application/ld+json">{"@type":"Organization","name":"Example"}</script>
		<script type="application/ld+json">{"@type":"WebSite","name":"Example Site"}</script>
	</head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	duplicateRule := findRule(rules, "jsonld_duplicate_types")
	if duplicateRule == nil || duplicateRule.Result != valueobject.RuleResultPass {
		t.Error("expected jsonld_duplicate_types to pass when types are unique")
	}
}

func TestJsonLdChecker_DuplicateTypesInGraph(t *testing.T) {
	page := makePageData(`<html><head>
		<script type="application/ld+json">{"@graph":[{"@type":"Organization","name":"Example"}]}</script>
		<script type="application/ld+json">{"@type":"Organization","name":"Example Inc"}</script>
	</head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	duplicateRule := findRule(rules, "jsonld_duplicate_types")
	if duplicateRule == nil || duplicateRule.Result != valueobject.RuleResultFail {
		t.Error("expected jsonld_duplicate_types to fail when @graph contains duplicate type")
	}
}

func TestJsonLdChecker_AggregateRatingPresent(t *testing.T) {
	page := makePageData(`<html><head>
		<script type="application/ld+json">{"@type":"Product","name":"Shoes","aggregateRating":{"@type":"AggregateRating","ratingValue":"4.8","reviewCount":"127"}}</script>
	</head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	ratingRule := findRule(rules, "jsonld_aggregate_rating")
	if ratingRule == nil || ratingRule.Result != valueobject.RuleResultWarning {
		t.Error("expected jsonld_aggregate_rating to warn when AggregateRating present")
	}
}

func TestJsonLdChecker_AggregateRatingAbsent(t *testing.T) {
	page := makePageData(`<html><head>
		<script type="application/ld+json">{"@type":"Organization","name":"Example"}</script>
	</head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	ratingRule := findRule(rules, "jsonld_aggregate_rating")
	if ratingRule == nil || ratingRule.Result != valueobject.RuleResultPass {
		t.Error("expected jsonld_aggregate_rating to pass when no AggregateRating")
	}
}

func TestJsonLdChecker_AggregateRatingInGraph(t *testing.T) {
	page := makePageData(`<html><head>
		<script type="application/ld+json">{"@graph":[{"@type":"Product","name":"Shoes"},{"@type":"AggregateRating","ratingValue":"4.5"}]}</script>
	</head><body></body></html>`)
	checker := &structured_data.JsonLdChecker{}
	rules := checker.Check(page)

	ratingRule := findRule(rules, "jsonld_aggregate_rating")
	if ratingRule == nil || ratingRule.Result != valueobject.RuleResultWarning {
		t.Error("expected jsonld_aggregate_rating to warn when AggregateRating in @graph")
	}
}
