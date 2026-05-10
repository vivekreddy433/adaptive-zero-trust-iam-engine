package risk

type AccessRequest struct {
	UserID         string `json:"user_id"`
	Location       string `json:"location"`
	DeviceTrusted  bool   `json:"device_trusted"`
	FailedAttempts int    `json:"failed_attempts"`
	Resource       string `json:"resource"`
}

type AccessDecision struct {
	Decision  string   `json:"decision"`
	RiskScore int      `json:"risk_score"`
	Reasons   []string `json:"reasons"`
}
