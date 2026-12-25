package rcd

import (
	"errors"
	"fmt"
	"testing"
)

func TestParseEnabledValueOutput(t *testing.T) {
	for _, test := range []struct {
		name   string
		stdout string
		want   bool
	}{
		{name: "mixed case with whitespace", stdout: " \tYeS\r\n", want: true},
		{name: "empty"},
		{name: "whitespace only", stdout: " \t\r\n"},
		{name: "numeric true is not yes", stdout: "1"},
		{name: "boolean true is not yes", stdout: "true"},
		{name: "prefixed value", stdout: "sshd_enable=YES"},
		{name: "multiple values", stdout: "YES\nNO\n"},
		{name: "embedded whitespace", stdout: "Y ES"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseEnabledValue(test.stdout, nil)
			if err != nil || got != test.want {
				t.Fatalf("parseEnabledValue(%q, nil) = %v, %v; want %v, nil", test.stdout, got, err, test.want)
			}
		})
	}
}

func TestParseEnabledValueFailedCommand(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		keep bool
	}{
		{name: "unknown variable", err: errors.New("unknown variable")},
		{name: "wrapped timeout", err: fmt.Errorf("sysrc: %w", ErrExecTimeout), keep: true},
		{name: "wrapped permission failure", err: fmt.Errorf("sysrc: %w", ErrInsufficientPermissions), keep: true},
		{name: "joined failure", err: errors.Join(errors.New("exit status 1"), ErrInsufficientPermissions), keep: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Partial output must never enable a service after a failed command.
			got, err := parseEnabledValue("YES\n", test.err)
			if got {
				t.Fatal("failed command reported service enabled")
			}
			if test.keep {
				if err != test.err {
					t.Fatalf("error = %v; want original error %v", err, test.err)
				}
			} else if err != nil {
				t.Fatalf("error = %v; want nil for unset variable", err)
			}
		})
	}
}
