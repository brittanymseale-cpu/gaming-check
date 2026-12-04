package main

import (
	"net/http"
	"time"
)

type Target struct {
	Name string
	URL  string
}

type CheckResult struct {
	Target       Target
	Up           bool
	StatusCode   int
	ResponseTime time.Duration
	CheckedAt    time.Time
	Error        string
}

func CheckTarget(t Target) CheckResult {
	start := time.Now()

	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(t.URL)

	elapsed := time.Since(start)

	if err != nil {
		return CheckResult{
			Target:       t,
			Up:           false,
			ResponseTime: elapsed,
			CheckedAt:    time.Now(),
			Error:        err.Error(),
		}
	}
	defer resp.Body.Close()

	return CheckResult{
		Target:       t,
		Up:           resp.StatusCode < 400,
		StatusCode:   resp.StatusCode,
		ResponseTime: elapsed,
		CheckedAt:    time.Now(),
	}
}
