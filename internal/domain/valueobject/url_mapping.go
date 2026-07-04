package valueobject

import (
	"net/url"
	"strings"
)

type URLMapping struct {
	From string `json:"from" yaml:"from"`
	To   string `json:"to" yaml:"to"`
}

func ApplyURLMappings(rawURL string, mappings []URLMapping) string {
	if len(mappings) == 0 {
		return rawURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}

	for _, mapping := range mappings {
		fromParsed := normalizeMappingURL(mapping.From)
		toParsed := normalizeMappingURL(mapping.To)

		if fromParsed == nil || toParsed == nil {
			continue
		}

		if !strings.EqualFold(parsed.Hostname(), fromParsed.Hostname()) {
			continue
		}

		if fromParsed.Port() != "" && parsed.Port() != fromParsed.Port() {
			continue
		}

		fromPath := strings.TrimSuffix(fromParsed.Path, "/*")
		fromPath = strings.TrimSuffix(fromPath, "/")

		pagePath := parsed.Path
		lowerPagePath := strings.ToLower(pagePath)
		lowerFromPath := strings.ToLower(fromPath)

		if fromPath == "" || lowerPagePath == lowerFromPath || strings.HasPrefix(lowerPagePath, lowerFromPath+"/") {
			remainingPath := pagePath
			if fromPath != "" {
				remainingPath = pagePath[len(fromPath):]
			}

			toPath := strings.TrimSuffix(toParsed.Path, "/*")
			toPath = strings.TrimSuffix(toPath, "/")

			newURL := toParsed.Scheme + "://" + toParsed.Host + toPath + remainingPath
			if parsed.RawQuery != "" {
				newURL += "?" + parsed.RawQuery
			}
			if parsed.Fragment != "" {
				newURL += "#" + parsed.Fragment
			}
			return newURL
		}
	}

	return rawURL
}

func ApplyURLMappingsBatch(urls []string, mappings []URLMapping) []string {
	if len(mappings) == 0 {
		return urls
	}

	result := make([]string, len(urls))
	for index, rawURL := range urls {
		result[index] = ApplyURLMappings(rawURL, mappings)
	}
	return result
}

func normalizeMappingURL(raw string) *url.URL {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	if !strings.Contains(raw, "://") {
		host := raw
		if slashIndex := strings.Index(raw, "/"); slashIndex > 0 {
			host = raw[:slashIndex]
		}
		hostWithoutPort := strings.Split(host, ":")[0]

		if isLocalhostHost(hostWithoutPort) {
			raw = "http://" + raw
		} else {
			raw = "https://" + raw
		}
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	return parsed
}

func isLocalhostHost(hostname string) bool {
	return hostname == "localhost" || hostname == "127.0.0.1" || hostname == "0.0.0.0" || hostname == "::1"
}
