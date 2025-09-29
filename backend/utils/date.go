package utils

import "time"

func AddDaysToDate(date time.Time, days int) time.Time {
	return date.AddDate(0, 0, days)
}

func CalculateExpiryDate(startDate time.Time) time.Time {
	return AddDaysToDate(startDate, 30)
}

func IsExpiringSoon(expiryDate time.Time, daysThreshold int) bool {
	now := time.Now()
	diff := expiryDate.Sub(now)
	return diff.Hours()/24 <= float64(daysThreshold) && diff.Hours() > 0
}