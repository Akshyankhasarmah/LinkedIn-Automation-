package database

import (
"database/sql"
"log"
_ "modernc.org/sqlite"

)

var DB *sql.DB

// InitDB initializes the database connection
func InitDB() {

var err error

DB, err = sql.Open("sqlite", "linkedin_automation.db")
if err != nil {
	log.Fatal("Database open error:", err)
}

err = DB.Ping()
if err != nil {
	log.Fatal("Database connection failed:", err)
}

createTables()

log.Println("Database initialized successfully")


}

// createTables creates required tables
func createTables() {


userTable := `
CREATE TABLE IF NOT EXISTS users(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email TEXT UNIQUE,
	password TEXT,
	linkedin_email TEXT,
	linkedin_password TEXT
);`

scheduleTable := `
CREATE TABLE IF NOT EXISTS schedules(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER,
	start_time TEXT,
	duration INTEGER
);`

reportTable := `
CREATE TABLE IF NOT EXISTS reports(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER,
	hiring INTEGER,
	technical INTEGER,
	motivational INTEGER,
	other INTEGER,
	toxic INTEGER,
	total INTEGER,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

_, err := DB.Exec(userTable)
if err != nil {
	log.Fatal("Error creating users table:", err)
}

_, err = DB.Exec(scheduleTable)
if err != nil {
	log.Fatal("Error creating schedules table:", err)
}

_, err = DB.Exec(reportTable)
if err != nil {
	log.Fatal("Error creating reports table:", err)
}

}
