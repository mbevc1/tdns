package cmd

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/spf13/viper"
)

func resetRootFlag(t *testing.T, name, def string) {
	t.Helper()
	t.Cleanup(func() {
		if f := rootCmd.PersistentFlags().Lookup(name); f != nil {
			_ = f.Value.Set(def)
			f.Changed = false
		}
	})
}

func TestInsecureFlagRegistered(t *testing.T) {
	f := rootCmd.PersistentFlags().Lookup("insecure")
	if f == nil {
		t.Fatal("expected --insecure persistent flag on rootCmd")
	}
	if f.Shorthand != "k" {
		t.Errorf("--insecure shorthand = %q, want %q", f.Shorthand, "k")
	}
	if f.DefValue != "false" {
		t.Errorf("--insecure default = %q, want %q", f.DefValue, "false")
	}
}

func TestInsecureFlagAndEnvWithSelfSignedTLS(t *testing.T) {
	tests := []struct {
		name string
		env  string
		args []string
	}{
		{
			name: "long flag --insecure",
			args: []string{"list", "--insecure"},
		},
		{
			name: "short flag -k",
			args: []string{"list", "-k"},
		},
		{
			name: "env var TDNS_INSECURE=true",
			env:  "true",
			args: []string{"list"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, `{"status":"ok","response":{"zones":[]}}`)
			}))
			defer srv.Close()

			oldHost := viper.GetString("host")
			viper.Set("host", srv.URL)
			t.Cleanup(func() { viper.Set("host", oldHost) })

			resetRootFlag(t, "insecure", "false")
			if tt.env != "" {
				t.Setenv("TDNS_INSECURE", tt.env)
			}

			// Reset list command package vars.
			listJSON = false
			listFilterName = ""
			listFilterType = ""
			listPage = 0
			listPerPage = 0

			oldStdout := os.Stdout
			rp, wp, _ := os.Pipe()
			os.Stdout = wp
			t.Cleanup(func() { os.Stdout = oldStdout })
			go func() { _, _ = io.Copy(io.Discard, rp) }()

			rootCmd.SetArgs(tt.args)
			t.Cleanup(func() { rootCmd.SetArgs(nil) })

			if err := rootCmd.Execute(); err != nil {
				t.Fatalf("command failed against self-signed TLS server: %v", err)
			}
			wp.Close()

			if !called {
				t.Error("expected TLS server to receive request")
			}
		})
	}
}
