package ossimport

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var durationPattern = regexp.MustCompile(`(?i)^([0-9]+)(?:\s+hari(?:\s+kerja)?)?$`)

func parseDate(value string) (time.Time, bool) {
	for _, layout := range []string{"2006-01-02", "2-1-2006", "2/1/2006", "2-1-06", "2/1/06"} {
		date, err := time.Parse(layout, value)
		if err == nil && date.Year() >= 1 {
			return date, true
		}
	}
	return time.Time{}, false
}

func parseDuration(value string) (int, bool) {
	match := durationPattern.FindStringSubmatch(strings.TrimSpace(value))
	if match == nil {
		return 0, false
	}
	days, err := strconv.Atoi(match[1])
	return days, err == nil
}

// weekdaysBetween excludes the request date and includes the issuance date.
func weekdaysBetween(start, end time.Time) int {
	days := int((end.Unix() - start.Unix()) / 86400)
	weeks, remainder := days/7, days%7
	total := weeks * 5
	for i := 1; i <= remainder; i++ {
		day := (int(start.Weekday()) + i) % 7
		if day != int(time.Saturday) && day != int(time.Sunday) {
			total++
		}
	}
	return total
}
