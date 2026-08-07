package valueobject

import "fmt"

type AgentReadinessScore struct {
	Overall           float64
	Discoverability   float64
	ContentAccess     float64
	BotControl        float64
	ProtocolDiscovery float64
	Commerce          float64
	TotalRules        int
	PassedRules       int
	FailedRules       int
	WarningRules      int
}

func NewAgentReadinessScore() AgentReadinessScore {
	return AgentReadinessScore{}
}

var agentSubcategoryWeights = map[string]float64{
	"discover": 0.15,
	"content":  0.15,
	"bot":      0.15,
	"protocol": 0.40,
	"commerce": 0.15,
}

func (s *AgentReadinessScore) Calculate(rules []AuditRule) {
	type ruleScore struct {
		maxPoints float64
		earned    float64
	}

	subcategoryRules := map[string][]ruleScore{
		"discover": {},
		"content":  {},
		"bot":      {},
		"protocol": {},
		"commerce": {},
	}

	for _, rule := range rules {
		if rule.Category != CategoryAgentReadiness {
			continue
		}
		if rule.Result == RuleResultSkipped {
			continue
		}

		s.TotalRules++
		subcat := classifyAgentRule(rule.Key)
		severityWeight := float64(rule.Severity.Weight())
		if severityWeight == 0 {
			severityWeight = 1
		}

		var earned float64
		switch rule.Result {
		case RuleResultPass:
			s.PassedRules++
			earned = severityWeight
		case RuleResultFail:
			s.FailedRules++
			earned = 0
		case RuleResultWarning:
			s.WarningRules++
			earned = severityWeight * 0.5
		}

		subcategoryRules[subcat] = append(subcategoryRules[subcat], ruleScore{
			maxPoints: severityWeight,
			earned:    earned,
		})
	}

	weightedSum := 0.0
	totalWeight := 0.0

	for subcat, scores := range subcategoryRules {
		if len(scores) == 0 {
			continue
		}

		var maxPoints, earnedPoints float64
		for _, score := range scores {
			maxPoints += score.maxPoints
			earnedPoints += score.earned
		}

		var subcatScore float64
		if maxPoints > 0 {
			subcatScore = (earnedPoints / maxPoints) * 100
		}

		weight := agentSubcategoryWeights[subcat]
		weightedSum += subcatScore * weight
		totalWeight += weight

		switch subcat {
		case "discover":
			s.Discoverability = subcatScore
		case "content":
			s.ContentAccess = subcatScore
		case "bot":
			s.BotControl = subcatScore
		case "protocol":
			s.ProtocolDiscovery = subcatScore
		case "commerce":
			s.Commerce = subcatScore
		}
	}

	if totalWeight > 0 {
		s.Overall = weightedSum / totalWeight
	}
}

func (s AgentReadinessScore) Validate() error {
	if s.Overall < 0 || s.Overall > 100 {
		return fmt.Errorf("Agent Readiness score must be between 0 and 100, got %.2f", s.Overall)
	}
	return nil
}

func (s AgentReadinessScore) Grade() string {
	switch {
	case s.Overall >= 90:
		return "A"
	case s.Overall >= 80:
		return "B"
	case s.Overall >= 70:
		return "C"
	case s.Overall >= 60:
		return "D"
	default:
		return "F"
	}
}

func classifyAgentRule(key string) string {
	prefixes := map[string]string{
		"agent_discover_":  "discover",
		"agent_content_":   "content",
		"agent_bot_":       "bot",
		"agent_protocol_":  "protocol",
		"agent_commerce_":  "commerce",
	}
	for prefix, subcat := range prefixes {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			return subcat
		}
	}
	return "protocol"
}
