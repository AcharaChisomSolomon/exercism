package logs

import "unicode/utf8"

// Application identifies the application emitting the given log.
func Application(log string) string {
	app := map[rune]string{
		'❗': "recommendation",
		'🔍': "search",
		'☀':  "weather",
	}
	for _, char := range log {
		if val, exists := app[char]; exists {
			return val
		}
	}
	return "default"
}

// Replace replaces all occurrences of old with new, returning the modified log
// to the caller.
func Replace(log string, oldRune, newRune rune) string {
	logRunes := []rune(log)
	for i, char := range logRunes {
		if char == oldRune {
			logRunes[i] = newRune
		}
	}
	return string(logRunes)
}

// WithinLimit determines whether or not the number of characters in log is
// within the limit.
func WithinLimit(log string, limit int) bool {
	return utf8.RuneCountInString(log) <= limit
}
