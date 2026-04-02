package automation

import (
	"log"
	"time"

	"linkedin-automation/internal/browser"
	"linkedin-automation/internal/database"
)

func RunAutomation() {

	// ✅ prevent crash
	defer func() {
		if r := recover(); r != nil {
			log.Println("Recovered from panic:", r)
		}
	}()

	log.Println("Starting LinkedIn Automation")

	br, err := browser.StartBrowser()
	if err != nil {
		log.Println(err)
		return
	}
	defer br.Close()

	// STEP 1: OPEN LOGIN PAGE
	page, err := browser.OpenPage(br, "https://www.linkedin.com/login")
	if err != nil {
		log.Println(err)
		return
	}

	page.MustWaitLoad()
	time.Sleep(3 * time.Second)

	log.Println("Login page opened")

	// STEP 2: ENTER EMAIL
	page.MustElement(`input[name="session_key"]`).MustWaitVisible()
	page.MustElement(`input[name="session_key"]`).MustInput("akshyankhapapon@gmail.com")

	log.Println("Email entered")

	// STEP 3: ENTER PASSWORD
	page.MustElement(`input[name="session_password"]`).MustInput("Angarrag123@")

	log.Println("Password entered")

	// STEP 4: CLICK LOGIN
	page.MustElement(`button[type="submit"]`).MustClick()

	log.Println("Login button clicked")

	// STEP 5: WAIT FOR LOGIN
	time.Sleep(6 * time.Second)

	// STEP 6: GO TO FEED
	page.MustNavigate("https://www.linkedin.com/feed/")
	page.MustWaitLoad()
	time.Sleep(6 * time.Second)

	log.Println("Redirected to home feed")

	// STEP 7: SCROLL
	ScrollFeed(page)

	log.Println("Scrolling done")

	// STEP 8: ANALYZE FEED
	report := AnalyzeFeed(page)

	// STEP 9: SAVE TO DATABASE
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

	log.Println("Automation + Analysis + Saved to DB")
}