package domain

import "time"

// AdmissionPolicy 控制單一售票 API 程序的排隊入口流量。
type AdmissionPolicy struct {
	MaxInFlight int
	RetryAfter  time.Duration
}
