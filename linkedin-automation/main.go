package main

import (
	"log"
	"net/http"

	"linkedin-automation/internal/api"
	"linkedin-automation/internal/database"
	"linkedin-automation/internal/automation"
)

func main() {

	// Initialize DB
	database.InitDB()

	go automation.StartScheduler()

	log.Println("Starting LinkedIn Automation Server...")

	// ================= API ROUTES =================
	http.HandleFunc("/register", api.RegisterHandler)
	http.HandleFunc("/login", api.LoginHandler)
	http.HandleFunc("/start", api.StartAutomationHandler)
	http.HandleFunc("/schedule", api.ScheduleHandler)
	http.HandleFunc("/dashboard-data", api.DashboardHandler)

	// ================= FRONTEND =================

	fs := http.FileServer(http.Dir("./frontend"))
    http.Handle("/", fs)

	// ================= START SERVER =================
	log.Println("Web Server running on http://localhost:8081")

	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		log.Fatal(err)
	}
}
