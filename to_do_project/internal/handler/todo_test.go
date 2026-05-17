package handler

import (
	"strings"
	"testing"
)

// TestValidateTitle covers the three cases acceptance criteria call out:
// empty, valid, and too-long.
func TestValidateTitle(t *testing.T) {
	cases := []struct {
		name    string
		title   string
		wantOK  bool
		wantSub string // substring expected in the error message when !ok
	}{
		{"empty", "", false, "empty"},
		{"valid", "buy milk", true, ""},
		{"max length OK", strings.Repeat("a", maxTitleLen), true, ""},
		{"over max length", strings.Repeat("a", maxTitleLen+1), false, "255"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg, ok := validateTitle(tc.title)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (msg=%q)", ok, tc.wantOK, msg)
			}
			if !ok && !strings.Contains(strings.ToLower(msg), tc.wantSub) {
				t.Errorf("error msg %q missing substring %q", msg, tc.wantSub)
			}
		})
	}
}
