package audit

import (
	"encoding/json"
	"log"
	"time"

	"github.com/vivek/adaptive-zero-trust-iam-engine/internal/db"
)

func Record(userID, resource, decision string, riskScore int, reasons []string) {
	reasonsJSON, _ := json.Marshal(reasons)

	_, err := db.DB.Exec(
		`INSERT INTO audit_logs (user_id, resource, decision, risk_score, reasons)
		 VALUES ($1, $2, $3, $4, $5)`,
		userID,
		resource,
		decision,
		riskScore,
		string(reasonsJSON),
	)

	if err != nil {
		log.Println("Failed to save audit log:", err)
	}
}

func GetLogs() ([]LogEntry, error) {
	rows, err := db.DB.Query(
		`SELECT user_id, resource, decision, risk_score, reasons, created_at
		 FROM audit_logs
		 ORDER BY created_at DESC`,
	)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []LogEntry

	for rows.Next() {
		var logEntry LogEntry
		var reasonsJSON string
		var createdAt time.Time

		err := rows.Scan(
			&logEntry.UserID,
			&logEntry.Resource,
			&logEntry.Decision,
			&logEntry.RiskScore,
			&reasonsJSON,
			&createdAt,
		)

		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(reasonsJSON), &logEntry.Reasons)

		logEntry.Timestamp = createdAt.Format(time.RFC3339)

		logs = append(logs, logEntry)
	}

	return logs, nil
}
