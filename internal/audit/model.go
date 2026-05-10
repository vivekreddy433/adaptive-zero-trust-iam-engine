package audit

type LogEntry struct {
	UserID    string   `json:"user_id"`
	Resource  string   `json:"resource"`
	Decision  string   `json:"decision"`
	RiskScore int      `json:"risk_score"`
	Reasons   []string `json:"reasons"`
	Timestamp string   `json:"timestamp"`
}
