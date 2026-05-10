package risk

func EvaluateRisk(request AccessRequest) AccessDecision {
	riskScore := 0
	reasons := []string{}

	// New/untrusted device
	if !request.DeviceTrusted {
		riskScore += 30
		reasons = append(reasons, "Untrusted device")
	}

	// Failed login attempts
	if request.FailedAttempts >= 3 {
		riskScore += 40
		reasons = append(reasons, "Multiple failed login attempts")
	}

	// Sensitive resource
	if request.Resource == "admin-dashboard" {
		riskScore += 20
		reasons = append(reasons, "Sensitive admin resource requested")
	}

	decision := "ALLOW"

	if riskScore >= 70 {
		decision = "DENY"
	} else if riskScore >= 40 {
		decision = "REQUIRE_MFA"
	}

	return AccessDecision{
		Decision:  decision,
		RiskScore: riskScore,
		Reasons:   reasons,
	}
}
