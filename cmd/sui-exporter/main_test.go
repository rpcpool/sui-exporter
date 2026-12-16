package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveToken(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good := write("token", "secret-token\n")
	empty := write("empty", " \n")

	tests := []struct {
		name, flag, path, want string
		wantErr                bool
	}{
		{name: "none"},
		{name: "flag only", flag: "abc", want: "abc"},
		{name: "file trims newline", path: good, want: "secret-token"},
		{name: "both set", flag: "abc", path: good, wantErr: true},
		{name: "empty file", path: empty, wantErr: true},
		{name: "missing file", path: filepath.Join(dir, "missing"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveToken(tc.flag, tc.path)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("token = %q, want %q", got, tc.want)
			}
		})
	}
}
