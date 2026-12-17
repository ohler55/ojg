// Package timeconv provides time conversions shared by OJG packages.
package timeconv

import "time"

// UnixSeconds returns the time in seconds since the Unix epoch as a float64.
func UnixSeconds(t time.Time) float64 {
	sec, nsec := t.Unix(), t.Nanosecond()
	if sec < 0 && nsec != 0 {
		// Keep both parts negative to avoid cancellation just before the epoch.
		sec++
		nsec -= int(time.Second)
	}
	return float64(sec) + float64(nsec)/float64(time.Second)
}
