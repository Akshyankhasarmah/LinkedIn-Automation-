package automation

import "strings"

// DetectToxic checks if a post contains toxic or harmful content
func DetectToxic(text string) bool {

	toxicWords := []string{
		"hate",
		"idiot",
		"stupid",
		"fraud",
		"scam",
		"fake",
		"nonsense",
	}

	text = strings.ToLower(text)

	for _, word := range toxicWords {

		if strings.Contains(text, word) {
			return true
		}

	}

	return false
}