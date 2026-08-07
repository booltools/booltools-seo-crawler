package internationalization

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type HreflangReciprocityChecker struct{}

type hreflangEntry struct {
	language string
	href     string
}

func (c *HreflangReciprocityChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule

	pageHreflangs := make(map[string][]hreflangEntry)
	crawledURLs := make(map[string]bool)

	for _, page := range result.Pages {
		normalizedPageURL := normalizeURL(page.URL)
		crawledURLs[normalizedPageURL] = true

		page.Document.Find(`link[rel="alternate"][hreflang]`).Each(func(_ int, selection *goquery.Selection) {
			hreflang, _ := selection.Attr("hreflang")
			href, _ := selection.Attr("href")
			hreflang = strings.TrimSpace(hreflang)
			href = strings.TrimSpace(href)

			if hreflang == "" || href == "" {
				return
			}

			resolvedHref := resolveHref(page.URL, href)
			pageHreflangs[normalizedPageURL] = append(pageHreflangs[normalizedPageURL], hreflangEntry{
				language: hreflang,
				href:     normalizeURL(resolvedHref),
			})
		})
	}

	pagesWithHreflang := 0
	missingReturnLinks := 0
	var detailLines []string

	for sourceURL, entries := range pageHreflangs {
		if len(entries) == 0 {
			continue
		}
		pagesWithHreflang++

		for _, entry := range entries {
			if entry.language == "x-default" {
				continue
			}

			if !crawledURLs[entry.href] {
				continue
			}

			targetEntries, hasHreflangs := pageHreflangs[entry.href]
			if !hasHreflangs {
				missingReturnLinks++
				detailLines = append(detailLines, fmt.Sprintf(
					"%s → [hreflang=%s] %s (target has no hreflang tags)",
					sourceURL, entry.language, entry.href,
				))
				continue
			}

			if !hasReturnLink(targetEntries, sourceURL) {
				missingReturnLinks++
				detailLines = append(detailLines, fmt.Sprintf(
					"%s → [hreflang=%s] %s (target does not link back)",
					sourceURL, entry.language, entry.href,
				))
			}
		}
	}

	rule := valueobject.NewAuditRule("hreflang_reciprocity", valueobject.CategoryInternationalization, valueobject.SeverityMedium)

	if pagesWithHreflang == 0 {
		rule.Skip("No hreflang tags found across the site")
		rules = append(rules, rule)
		return rules
	}

	if missingReturnLinks > 0 {
		rule.Fail(
			fmt.Sprintf("%d hreflang links are missing return links", missingReturnLinks),
			"Every hreflang link must be reciprocal. If page A declares page B as an alternate, page B must also declare page A. Without reciprocity, search engines may ignore the hreflang signals entirely.",
		)
		if len(detailLines) > 20 {
			detailLines = append(detailLines[:20], fmt.Sprintf("... and %d more", len(detailLines)-20))
		}
		rule.WithDetails(strings.Join(detailLines, "\n"))
	} else {
		rule.Pass(fmt.Sprintf("All hreflang links across %d pages are reciprocal", pagesWithHreflang))
	}
	rules = append(rules, rule)

	return rules
}

func hasReturnLink(entries []hreflangEntry, targetURL string) bool {
	for _, entry := range entries {
		if entry.href == targetURL {
			return true
		}
	}
	return false
}

func normalizeURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return strings.ToLower(rawURL)
	}
	parsed.Fragment = ""
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	return parsed.String()
}

func resolveHref(baseURL string, href string) string {
	base, err := url.Parse(baseURL)
	if err != nil {
		return href
	}
	ref, err := url.Parse(href)
	if err != nil {
		return href
	}
	return base.ResolveReference(ref).String()
}
