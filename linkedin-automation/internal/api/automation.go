package api

import (
	"net/http"
	"strconv"

	"linkedin-automation/internal/automation"
	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/database"
	"linkedin-automation/internal/logger"
)

func StartAutomationHandler(w http.ResponseWriter, r *http.Request) {

	logger.Info("Automation started from website")

	// Start browser
	br, err := browser.StartBrowser()
	if err != nil {
		http.Error(w, "Browser start failed", 500)
		return
	}

	defer br.Close()

	// Open LinkedIn login page
	page, err := browser.OpenPage(br, "https://www.linkedin.com/login")
	if err != nil {
		http.Error(w, "Failed to open LinkedIn", 500)
		return
	}

	// temporary credentials (later we will load from database)
	email := "akshyankhapapon@gmail.com"
	password := "Angarrag123@"

	// Login to LinkedIn
	err = automation.LoginLinkedln(page, email, password)
	if err != nil {
		http.Error(w, "Login failed", 500)
		return
	}

	logger.Info("Login successful")

	// Scroll feed
	automation.ScrollFeed(page)

	// Analyze feed
	report := automation.AnalyzeFeed(page)

	// Save report to database
	database.DB.Exec(
		"INSERT INTO reports(user_id,hiring,technical,motivational,other,toxic,total) VALUES(?,?,?,?,?,?,?)",
		1,
		report.Hiring,
		report.Technical,
		report.Motivational,
		report.Other,
		report.Toxic,
		report.Total,
	)

	logger.Info("Feed analysis completed")

	logger.Info("Hiring posts: " + strconv.Itoa(report.Hiring))
	logger.Info("Technical posts: " + strconv.Itoa(report.Technical))
	logger.Info("Motivational posts: " + strconv.Itoa(report.Motivational))
	logger.Info("Other posts: " + strconv.Itoa(report.Other))
	logger.Info("Toxic posts: " + strconv.Itoa(report.Toxic))

	w.Write([]byte("Automation finished"))
}