package cipipeline

import (
	"errors"
	"strings"
	"testing"
)

// Preflight runs the gates in CI order and stops at the first that fails,
// naming it: verify alone passed while CI failed in the audit.
func TestPreflightRunsTheCIGatesInOrderAndStopsAtTheFirstFailure(t *testing.T) {
	var ran []string
	var out strings.Builder
	err := runPreflight(PreflightSteps(false, false), &out, func(argv []string) error {
		ran = append(ran, strings.Join(argv, " "))
		if argv[1] == "audit" {
			return errors.New("exit status 1")
		}
		return nil
	})
	if !errors.Is(err, ErrPreflight) || len(ran) != 1 || ran[0] != "ci audit --no-cache" {
		t.Fatalf("ran %v, err %v", ran, err)
	}
	if !strings.Contains(out.String(), "audit failed") || !strings.Contains(out.String(), "smith ci audit") {
		t.Fatalf("the failed phase is not named:\n%s", out.String())
	}
}

func TestPreflightPassesWhenEveryGatePasses(t *testing.T) {
	var ran []string
	var out strings.Builder
	err := runPreflight(PreflightSteps(true, true), &out, func(argv []string) error {
		ran = append(ran, strings.Join(argv, " "))
		return nil
	})
	want := []string{"ci setup", "ci audit --no-cache", "verify --no-cache", "release --dry-run"}
	if err != nil || strings.Join(ran, "|") != strings.Join(want, "|") {
		t.Fatalf("ran %v, err %v", ran, err)
	}
	if !strings.Contains(out.String(), "Preflight passed") {
		t.Fatalf("no summary:\n%s", out.String())
	}
}
