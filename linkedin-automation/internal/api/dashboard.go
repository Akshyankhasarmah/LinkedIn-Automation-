package api

import (
"encoding/json"
"net/http"

"linkedin-automation/internal/database"
)

type Report struct {
Hiring int
Technical int
Motivational int
Other int
Toxic int
Total int
}

func DashboardHandler(w http.ResponseWriter, r *http.Request){

var report Report

err := database.DB.QueryRow(`
SELECT hiring,technical,motivational,other,toxic,total
FROM reports
ORDER BY id DESC
LIMIT 1
`).Scan(
&report.Hiring,
&report.Technical,
&report.Motivational,
&report.Other,
&report.Toxic,
&report.Total,
)

// If no data exists, return empty report with zeros instead of error
if err != nil {
	report = Report{
		Hiring: 0,
		Technical: 0,
		Motivational: 0,
		Other: 0,
		Toxic: 0,
		Total: 0,
	}
}

w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(report)

}