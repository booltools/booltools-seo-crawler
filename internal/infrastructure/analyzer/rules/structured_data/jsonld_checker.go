package structured_data

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type JsonLdChecker struct{}

func (c *JsonLdChecker) Check(page crawler.PageData) []valueobject.AuditRule {
	var rules []valueobject.AuditRule

	jsonLdScripts := page.Document.Find(`script[type="application/ld+json"]`)
	jsonLdCount := jsonLdScripts.Length()

	existsRule := valueobject.NewAuditRule("jsonld_exists", valueobject.CategoryStructuredData, valueobject.SeverityMedium)
	existsRule.AffectedURL = page.URL
	if jsonLdCount == 0 {
		existsRule.Fail(
			"No structured data (JSON-LD) found",
			"Add JSON-LD structured data to help search engines understand your content. Use appropriate Schema.org types (Article, Organization, Product, etc.).",
		)
		rules = append(rules, existsRule)
		return rules
	}
	existsRule.Pass(fmt.Sprintf("Found %d JSON-LD blocks", jsonLdCount))
	rules = append(rules, existsRule)

	validJSONCount := 0
	schemaTypes := make([]string, 0)
	typesPerBlock := make([][]string, 0)

	jsonLdScripts.Each(func(_ int, selection *goquery.Selection) {
		content := strings.TrimSpace(selection.Text())
		if content == "" {
			return
		}

		var raw interface{}
		if err := json.Unmarshal([]byte(content), &raw); err != nil {
			return
		}
		validJSONCount++

		var blockTypes []string
		extractTypes(raw, &blockTypes)
		typesPerBlock = append(typesPerBlock, blockTypes)
		schemaTypes = append(schemaTypes, blockTypes...)
	})

	validRule := valueobject.NewAuditRule("jsonld_valid", valueobject.CategoryStructuredData, valueobject.SeverityHigh)
	validRule.AffectedURL = page.URL
	if validJSONCount < jsonLdCount {
		validRule.Fail(
			fmt.Sprintf("%d of %d JSON-LD blocks contain invalid JSON", jsonLdCount-validJSONCount, jsonLdCount),
			"Fix the invalid JSON in your structured data blocks. Validate at https://validator.schema.org/",
		)
	} else {
		validRule.Pass("All JSON-LD blocks contain valid JSON")
	}
	rules = append(rules, validRule)

	breadcrumbRule := valueobject.NewAuditRule("jsonld_breadcrumb", valueobject.CategoryStructuredData, valueobject.SeverityLow)
	breadcrumbRule.AffectedURL = page.URL
	hasBreadcrumb := containsType(schemaTypes, "BreadcrumbList")
	if !hasBreadcrumb {
		breadcrumbRule.Warn(
			"BreadcrumbList schema is missing",
			"Add BreadcrumbList structured data to help search engines understand your site hierarchy and display breadcrumbs in results.",
		)
	} else {
		breadcrumbRule.Pass("BreadcrumbList schema is present")
	}
	rules = append(rules, breadcrumbRule)

	rules = append(rules, checkDuplicateTypes(page.URL, typesPerBlock))
	rules = append(rules, checkAggregateRating(page.URL, schemaTypes))

	return rules
}

func checkDuplicateTypes(pageURL string, typesPerBlock [][]string) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("jsonld_duplicate_types", valueobject.CategoryStructuredData, valueobject.SeverityHigh)
	rule.AffectedURL = pageURL

	typeCount := make(map[string]int)
	for _, blockTypes := range typesPerBlock {
		seen := make(map[string]bool)
		for _, schemaType := range blockTypes {
			normalized := strings.ToLower(schemaType)
			if !seen[normalized] {
				typeCount[normalized]++
				seen[normalized] = true
			}
		}
	}

	var duplicates []string
	for schemaType, count := range typeCount {
		if count > 1 {
			duplicates = append(duplicates, fmt.Sprintf("%s (%d times)", schemaType, count))
		}
	}

	if len(duplicates) > 0 {
		rule.Fail(
			fmt.Sprintf("Duplicate JSON-LD types found: %s", strings.Join(duplicates, ", ")),
			"Each schema type should appear only once per page. Merge duplicate JSON-LD blocks of the same type into a single block to avoid confusing search engines.",
		)
		return rule
	}

	rule.Pass("No duplicate JSON-LD types on this page")
	return rule
}

func checkAggregateRating(pageURL string, schemaTypes []string) valueobject.AuditRule {
	rule := valueobject.NewAuditRule("jsonld_aggregate_rating", valueobject.CategoryStructuredData, valueobject.SeverityHigh)
	rule.AffectedURL = pageURL

	if containsType(schemaTypes, "AggregateRating") {
		rule.Warn(
			"AggregateRating schema detected — verify it reflects real user reviews",
			"Google penalizes fabricated structured data. Hardcoded ratings that don't come from real user reviews can trigger a manual action in Search Console. Ensure your AggregateRating is dynamically generated from actual review data.",
		)
		return rule
	}

	rule.Pass("No AggregateRating schema requiring review")
	return rule
}

func extractTypes(raw interface{}, schemaTypes *[]string) {
	switch value := raw.(type) {
	case map[string]interface{}:
		if schemaType, exists := value["@type"]; exists {
			if typeStr, ok := schemaType.(string); ok {
				*schemaTypes = append(*schemaTypes, typeStr)
			}
		}
		for _, nested := range value {
			extractTypes(nested, schemaTypes)
		}
	case []interface{}:
		for _, item := range value {
			extractTypes(item, schemaTypes)
		}
	}
}

func containsType(types []string, target string) bool {
	for _, schemaType := range types {
		if strings.EqualFold(schemaType, target) {
			return true
		}
	}
	return false
}
