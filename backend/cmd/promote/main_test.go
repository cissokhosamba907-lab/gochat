package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		login     string
		isAdmin   bool
		wantError bool
	}{
		{name: "promote by username", args: []string{"alice"}, login: "alice", isAdmin: true},
		{name: "promote by email", args: []string{"alice@example.com"}, login: "alice@example.com", isAdmin: true},
		{name: "revoke before identifier", args: []string{"--revoke", "alice"}, login: "alice"},
		{name: "revoke after identifier", args: []string{"alice", "--revoke"}, login: "alice"},
		{name: "missing identifier", wantError: true},
		{name: "too many arguments", args: []string{"alice", "bob"}, wantError: true},
		{name: "empty identifier", args: []string{" "}, wantError: true},
		{name: "unknown option", args: []string{"--unknown", "alice"}, wantError: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			login, isAdmin, err := parseArgs(test.args)
			if test.wantError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.login, login)
			require.Equal(t, test.isAdmin, isAdmin)
		})
	}
}
