package main

import "testing"

func TestCheckTargetUp(t *testing.T) {
	target := Target{Name: "Google", URL: "https://www.google.com"}
	result := CheckTarget(target)

	if !result.Up {
		t.Errorf("expected Google to be up, got Up=%v", result.Up)
	}

	if result.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", result.StatusCode)
	}
}

func TestCheckTargetDown(t *testing.T) {
	target := Target{Name: "Fake Site", URL: "https://this-does-not-exist-12345.com"}
	result := CheckTarget(target)

	if result.Up {
		t.Errorf("expected fake site to be down, got Up=%v", result.Up)
	}

	if result.Error == "" {
		t.Errorf("expected an error message for unreachable site, got empty string")
	}
}
