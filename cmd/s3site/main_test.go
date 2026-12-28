package main

import (
	"errors"
	"flag"
	"testing"
)

func TestRunRefreshHelp(t *testing.T) {
	if err := runRefresh([]string{"-h"}); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("expected flag.ErrHelp, got %v", err)
	}
}

func TestEnvIntFallbacks(t *testing.T) {
	const key = "S3SITE_TEST_INT"
	for _, tc := range []struct {
		value string
		want  int
	}{{"", 7}, {"50000", 50000}, {"bad", 7}} {
		t.Setenv(key, tc.value)
		if got := envIntOr(key, 7); got != tc.want {
			t.Errorf("envIntOr(%q) = %d, want %d", tc.value, got, tc.want)
		}
		if got := envInt64Or(key, 7); got != int64(tc.want) {
			t.Errorf("envInt64Or(%q) = %d, want %d", tc.value, got, tc.want)
		}
	}
}
