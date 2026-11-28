package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"testing"
)

// The command line interface of Kibtab is frozen at v1.0.0. This suite
// pins the arguments and the exit codes of the command. A change to one
// element fails the suite. Read the command guide in docs/cli.md for the
// frozen form.

func TestFrozenExitCodes(t *testing.T) {
	failure := errors.New("serve stopped")
	tests := []struct {
		name      string
		args      []string
		port      string
		database  bool
		engineErr error
		serveErr  error
		wantExit  bool
		wantCode  int
		wantServe bool
	}{
		{
			name:      "the serve call ends with no error",
			wantCode:  0,
			wantServe: true,
		},
		{
			name:      "the serve call fails",
			serveErr:  failure,
			wantExit:  true,
			wantCode:  1,
			wantServe: true,
		},
		{
			name:     "PORT is not a number",
			port:     "http",
			wantExit: true,
			wantCode: 1,
		},
		{
			name:      "the database fails",
			database:  true,
			engineErr: errors.New("no connection"),
			wantExit:  true,
			wantCode:  1,
		},
		{
			name:     "the command gets an argument",
			args:     []string{"--version"},
			wantExit: true,
			wantCode: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			port := test.port
			if port == "" {
				free, err := listenAddressPortOnly()
				if err != nil {
					t.Fatalf("reserve a port: %v", err)
				}
				port = free
			}
			t.Setenv("PORT", port)
			t.Setenv("KIBTAB_HOST", "")
			t.Setenv("DATABASE_URL", "")
			if test.database {
				t.Setenv("DATABASE_URL", "postgres://localhost/kibtab")
			}

			originalArgs := os.Args
			os.Args = append([]string{"kibtab"}, test.args...)
			t.Cleanup(func() { os.Args = originalArgs })

			var served bool
			originalServe := serve
			serve = func(net.Listener, http.Handler) error {
				served = true
				return test.serveErr
			}
			t.Cleanup(func() { serve = originalServe })

			originalEngine := newEngine
			newEngine = func(context.Context,
				func(string) string) (dbEngine, error) {
				return &fakeEngine{}, test.engineErr
			}
			t.Cleanup(func() { newEngine = originalEngine })

			var exited bool
			code := 0
			originalExit := exit
			exit = func(value int) {
				exited = true
				code = value
			}
			t.Cleanup(func() { exit = originalExit })

			main()

			if served != test.wantServe {
				t.Fatalf("serve: got %t, want %t", served, test.wantServe)
			}
			if exited != test.wantExit {
				t.Fatalf("exit call: got %t, want %t", exited, test.wantExit)
			}
			if exited && code != test.wantCode {
				t.Fatalf("exit code: got %d, want %d", code, test.wantCode)
			}
		})
	}
}
