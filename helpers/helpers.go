package helpers

import "time"

const DATE_LAYOUT = "02.01.2006 15:04"

func FormatDate(t time.Time) string {
	return t.Format(DATE_LAYOUT)
}
