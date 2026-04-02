package automation

import (
	"log"
	"time"

	"linkedin-automation/internal/database"
)

// 🔒 Prevent multiple runs
var isRunning bool = false

// 🧠 Track last execution timestamp
var lastRun time.Time

func StartScheduler() {

	log.Println("Scheduler started...........")

	for {

		rows, err := database.DB.Query("SELECT start_time FROM schedules")
		if err != nil {
			log.Println("Schedule read error:", err)
			time.Sleep(60 * time.Second)
			continue
		}

		var start string

		for rows.Next() {

			rows.Scan(&start)

			now := time.Now()
			current := now.Format("15:04")

			log.Println("Current time:", current, "| Scheduled:", start)

			// ✅ Check match
			if current == start {

				// ✅ Cooldown: prevent multiple runs within 1 minute
				if time.Since(lastRun) < time.Minute {
					log.Println("Already executed recently, skipping...")
					continue
				}

				// ✅ Prevent parallel runs
				if isRunning {
					log.Println("Automation already running, skipping...")
					continue
				}

				log.Println("Scheduled automation started")

				isRunning = true
				lastRun = time.Now()

				go func() {
					RunAutomation()
					isRunning = false
				}()
			}
		}

		rows.Close()

		time.Sleep(10 * time.Second)
	}
}