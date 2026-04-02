package api

import (
	"net/http"

	"linkedin-automation/internal/database"
)

// ScheduleHandler saves schedule time
func ScheduleHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Error(w, "Invalid request", http.StatusMethodNotAllowed)
		return
	}

	time := r.FormValue("time")

	if time == "" {
		http.Error(w, "Time required", 400)
		return
	}

	_, err := database.DB.Exec("INSERT INTO schedules(start_time) VALUES(?)", time)
	if err != nil {
		http.Error(w, "DB error", 500)
		return
	}

	w.Write([]byte("Schedule saved successfully"))
}