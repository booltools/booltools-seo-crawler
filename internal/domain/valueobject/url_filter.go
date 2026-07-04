package valueobject

import (
	"net/url"
	"strings"
)

func ShouldAnalyzeURL(pageURL string, excludeURLs []string, onlyURLs []string) bool {
	pagePath := extractPath(pageURL)

	if len(onlyURLs) > 0 {
		for _, pattern := range onlyURLs {
			if matchURLPattern(pagePath, pattern) {
				return true
			}
		}
		return false
	}

	for _, pattern := range excludeURLs {
		if matchURLPattern(pagePath, pattern) {
			return false
		}
	}

	return true
}

func extractPath(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	path := parsed.Path
	if path == "" {
		return "/"
	}
	return path
}

func normalizePattern(pattern string) string {
	pattern = strings.TrimSpace(pattern)

	if strings.HasPrefix(pattern, "/") {
		return pattern
	}

	if strings.Contains(pattern, "://") {
		parsed, err := url.Parse(pattern)
		if err != nil || parsed.Host == "" {
			return pattern
		}
		path := parsed.Path
		if path == "" {
			return "/"
		}
		return path
	}

	slashIndex := strings.Index(pattern, "/")
	hostPart := pattern
	if slashIndex > 0 {
		hostPart = pattern[:slashIndex]
	}

	if strings.Contains(hostPart, ".") || strings.Contains(hostPart, ":") {
		parsed, err := url.Parse("https://" + pattern)
		if err != nil || parsed.Host == "" {
			return pattern
		}
		path := parsed.Path
		if path == "" {
			return "/"
		}
		return path
	}

	return pattern
}

func matchURLPattern(pagePath string, pattern string) bool {
	pagePath = strings.ToLower(strings.TrimSuffix(pagePath, "/"))
	pattern = normalizePattern(pattern)
	pattern = strings.ToLower(strings.TrimSuffix(pattern, "/"))

	if pagePath == "" {
		pagePath = "/"
	}
	if pattern == "" {
		pattern = "/"
	}

	if !strings.Contains(pattern, "*") {
		return pagePath == pattern
	}

	return globMatch(pagePath, pattern)
}

func globMatch(text string, pattern string) bool {
	textIndex := 0
	patternIndex := 0
	lastStarText := -1
	lastStarPattern := -1

	for textIndex < len(text) {
		if patternIndex < len(pattern) && pattern[patternIndex] == '*' {
			lastStarPattern = patternIndex
			lastStarText = textIndex
			patternIndex++
			continue
		}

		if patternIndex < len(pattern) && text[textIndex] == pattern[patternIndex] {
			textIndex++
			patternIndex++
			continue
		}

		if lastStarPattern >= 0 {
			patternIndex = lastStarPattern + 1
			lastStarText++
			textIndex = lastStarText
			continue
		}

		return false
	}

	for patternIndex < len(pattern) && pattern[patternIndex] == '*' {
		patternIndex++
	}

	return patternIndex == len(pattern)
}
