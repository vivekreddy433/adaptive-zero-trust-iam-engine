package db

import "log"

func RunMigrations() {
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		role TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	auditLogsTable := `
	CREATE TABLE IF NOT EXISTS audit_logs (
		id SERIAL PRIMARY KEY,
		user_id TEXT NOT NULL,
		resource TEXT NOT NULL,
		decision TEXT NOT NULL,
		risk_score INT NOT NULL,
		reasons TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err := DB.Exec(usersTable); err != nil {
		log.Fatal("Failed to create users table:", err)
	}

	if _, err := DB.Exec(auditLogsTable); err != nil {
		log.Fatal("Failed to create audit_logs table:", err)
	}

	log.Println("✅ Database migrations completed")
}
