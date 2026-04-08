package time

import (
	"time"
)

// GetTodayAndYesterdayTime returns the start of today and yesterday
func GetTodayAndYesterdayTime() (time.Time, time.Time) {
	today := time.Now()
	yesterday := today.AddDate(0, 0, -1)
	startTime := time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, time.Local)
	endTime := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	return startTime, endTime
}

// GetTheMonth returns the first day of the current month
func GetTheMonth() time.Time {
	now := time.Now()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	return month
}

// GetLastMonth returns the first day of the previous month
func GetLastMonth() time.Time {
	lastMonth := time.Now().AddDate(0, -1, 0)
	month := time.Date(lastMonth.Year(), lastMonth.Month(), 1, 0, 0, 0, 0, time.Local)
	return month
}
