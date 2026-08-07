package eeat

import (
	"strings"

	"github.com/booltools/booltools-seo-crawler/internal/domain/valueobject"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/crawler"
)

type EEATSiteChecker struct{}

var aboutPatterns = []string{
	"/about", "/about-us",
	"/sobre", "/sobre-nos", "/sobre-nosotros", "/quem-somos",
	"/a-propos", "/ueber-uns", "/chi-siamo",
}

var contactPatterns = []string{
	"/contact", "/contact-us",
	"/contato", "/contacto", "/fale-conosco",
	"/kontakt", "/contatti",
}

var privacyPatterns = []string{
	"/privacy", "/privacy-policy",
	"/privacidade", "/politica-de-privacidade", "/politicas-de-privacidade",
	"/privacidad", "/politica-de-privacidad",
	"/confidentialite", "/datenschutz", "/informativa-privacy",
}

var termsPatterns = []string{
	"/terms", "/tos", "/terms-of-service", "/terms-of-use",
	"/termos", "/termos-de-uso", "/termos-de-servico",
	"/terminos", "/condiciones",
	"/mentions-legales", "/nutzungsbedingungen", "/agb", "/termini",
}

func matchesAnyPattern(pageURL string, patterns []string) bool {
	lowered := strings.ToLower(pageURL)
	for _, pattern := range patterns {
		if strings.Contains(lowered, pattern) {
			return true
		}
	}
	return false
}

func (c *EEATSiteChecker) Check(result crawler.CrawlResult) []valueobject.AuditRule {
	var rules []valueobject.AuditRule

	hasAbout := false
	hasContact := false
	hasPrivacy := false
	hasTerms := false
	foundAnchors := make(map[string]bool)

	for _, page := range result.Pages {
		if matchesAnyPattern(page.URL, aboutPatterns) {
			hasAbout = true
		}
		if matchesAnyPattern(page.URL, contactPatterns) {
			hasContact = true
		}
		if matchesAnyPattern(page.URL, privacyPatterns) {
			hasPrivacy = true
		}
		if matchesAnyPattern(page.URL, termsPatterns) {
			hasTerms = true
		}

		for _, link := range page.InternalLinks {
			loweredLink := strings.ToLower(link.URL)
			for _, anchor := range []string{"#about", "#contact"} {
				if strings.Contains(loweredLink, anchor) {
					foundAnchors[anchor] = true
				}
			}
		}

		if page.Document != nil {
			if page.Document.Find("#about, [id='about'], #about-us, [id='about-us']").Length() > 0 {
				foundAnchors["#about"] = true
			}
			if page.Document.Find("#contact, [id='contact'], #contact-us, [id='contact-us']").Length() > 0 {
				foundAnchors["#contact"] = true
			}
		}
	}

	aboutRule := valueobject.NewAuditRule("eeat_about_page", valueobject.CategoryEEAT, valueobject.SeverityLow)
	if hasAbout {
		aboutRule.Pass("About page exists")
	} else if foundAnchors["#about"] {
		aboutRule.Pass("About section found as anchor on page")
	} else {
		aboutRule.Warn(
			"No About page or section found",
			"Create an About page (/about or /about-us) or add an #about section to your homepage.",
		)
	}
	rules = append(rules, aboutRule)

	contactRule := valueobject.NewAuditRule("eeat_contact_page", valueobject.CategoryEEAT, valueobject.SeverityLow)
	if hasContact {
		contactRule.Pass("Contact page exists")
	} else if foundAnchors["#contact"] {
		contactRule.Pass("Contact section found as anchor on page")
	} else {
		contactRule.Warn(
			"No Contact page or section found",
			"Create a Contact page (/contact or /contact-us) or add a #contact section to your homepage.",
		)
	}
	rules = append(rules, contactRule)

	privacyRule := valueobject.NewAuditRule("eeat_privacy_policy", valueobject.CategoryEEAT, valueobject.SeverityMedium)
	if hasPrivacy {
		privacyRule.Pass("Privacy Policy page exists")
	} else {
		privacyRule.Warn(
			"No Privacy Policy page found",
			"Create a Privacy Policy page (/privacy or /privacy-policy) as required by most privacy regulations.",
		)
	}
	rules = append(rules, privacyRule)

	termsRule := valueobject.NewAuditRule("eeat_terms", valueobject.CategoryEEAT, valueobject.SeverityLow)
	if hasTerms {
		termsRule.Pass("Terms of Service page exists")
	} else {
		termsRule.Warn(
			"No Terms of Service page found",
			"Create a Terms of Service page to establish legal trust and transparency.",
		)
	}
	rules = append(rules, termsRule)

	return rules
}
