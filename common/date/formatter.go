package date

import (
	"log"
	"time"
)

const DATE_LAYOUT = "2006-01-02T15:04:05.999Z"

func FormatDate(date string) string {
	if date == "" {
		return ""
	}
	parsedDate, err := time.Parse(DATE_LAYOUT, date)
	if err != nil {
		parsedDate, err = time.Parse(time.RFC3339, date)
		if err != nil {
			log.Printf("Error parsing time %q: %v", date, err)
			return date
		}
	}
	return parsedDate.Format("2006.01.02")
}
