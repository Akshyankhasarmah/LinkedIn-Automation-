package automation

import (
	"strconv"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"linkedin-automation/internal/logger"
)

// FeedReport stores the analyzed feed statistics
type FeedReport struct {
	Hiring       int
	Motivational int
	Technical    int
	Other        int
	Toxic        int
	Total        int
}

// ScrollFeed scrolls LinkedIn feed
func ScrollFeed(page *rod.Page) {

	logger.Info("Scrolling feed...")

	end := time.Now().Add(2 * time.Minute)

	for time.Now().Before(end) {
		page.Mouse.Scroll(0, 800, 1)
		time.Sleep(2 * time.Second)
	}

	logger.Info("Scrolling finished")
}

// AnalyzeFeed scans LinkedIn feed posts and categorizes them
func AnalyzeFeed(page *rod.Page) FeedReport {

	logger.Info("Starting LinkedIn Feed Analysis...")

	report := FeedReport{}

	// ✅ Wait for feed to load
	page.MustWaitLoad()
	time.Sleep(8 * time.Second)

	// ✅ Extra scrolling (important for lazy loading)
	for i := 0; i < 5; i++ {
		page.Mouse.Scroll(0, 1200, 1)
		time.Sleep(2 * time.Second)
	}

	// ✅ Increase timeout
	page = page.Timeout(20 * time.Second)

	// 🔥 NEW STRONG METHOD (CONTENT-BASED DETECTION)

	allDivs, _ := page.Elements("div")

	var posts []*rod.Element

	for _, div := range allDivs {

		text := div.MustText()
		textLower := strings.ToLower(text)

		// Filter real posts
		if len(text) > 100 &&
			(strings.Contains(textLower, "like") ||
				strings.Contains(textLower, "comment") ||
				strings.Contains(textLower, "share")) {

			posts = append(posts, div)
		}
	}

	logger.Info("Filtered posts found: " + strconv.Itoa(len(posts)))

	// ❌ If still no posts
	if len(posts) == 0 {
		logger.Info("No posts detected - LinkedIn structure too dynamic")
		return report
	}

	// Limit analysis
	maxPosts := 8
	if len(posts) < maxPosts {
		maxPosts = len(posts)
	}

	for i := 0; i < maxPosts; i++ {

		post := posts[i]

		text := post.MustText()
		if text == "" {
			continue
		}

		text = strings.ToLower(text)

		logger.Info("Post: " + text)

		report.Total++

		// Toxic detection
		if DetectToxic(text) {
			report.Toxic++
		}

		// Categorization
		switch {

		case strings.Contains(text, "hiring") ||
			strings.Contains(text, "job") ||
			strings.Contains(text, "opening"):

			report.Hiring++

		case strings.Contains(text, "motivation") ||
			strings.Contains(text, "inspiration") ||
			strings.Contains(text, "success"):

			report.Motivational++

		case strings.Contains(text, "java") ||
			strings.Contains(text, "golang") ||
			strings.Contains(text, "python") ||
			strings.Contains(text, "developer") ||
			strings.Contains(text, "software") ||
			strings.Contains(text, "programming"):

			report.Technical++

		default:
			report.Other++
		}
	}

	logger.Info(
		"Feed Stats -> Hiring:" +
			strconv.Itoa(report.Hiring) +
			" Motivational:" + strconv.Itoa(report.Motivational) +
			" Technical:" + strconv.Itoa(report.Technical) +
			" Other:" + strconv.Itoa(report.Other) +
			" Toxic:" + strconv.Itoa(report.Toxic) +
			" Total:" + strconv.Itoa(report.Total),
	)

	logger.Info("Feed analysis completed")

	return report
}