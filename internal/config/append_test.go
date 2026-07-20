package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoaderAppend(t *testing.T) {
	tests := []struct {
		name    string
		initial string
		want    string
	}{
		{
			name:    "empty file",
			initial: "",
			want:    "Host prod\n    HostName myhost\n    User admin\n    Port 2222\n",
		},
		{
			name:    "existing content ends with newline",
			initial: "Host a\n    HostName b\n",
			want:    "Host a\n    HostName b\n\nHost prod\n    HostName myhost\n    User admin\n    Port 2222\n",
		},
		{
			name:    "existing content missing trailing newline",
			initial: "Host a\n    HostName b",
			want:    "Host a\n    HostName b\n\nHost prod\n    HostName myhost\n    User admin\n    Port 2222\n",
		},
		{
			name:    "existing content already ends with blank line",
			initial: "Host a\n    HostName b\n\n",
			want:    "Host a\n    HostName b\n\nHost prod\n    HostName myhost\n    User admin\n    Port 2222\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config")
			if tt.initial != "" {
				if err := os.WriteFile(path, []byte(tt.initial), 0644); err != nil {
					t.Fatalf("setup: %v", err)
				}
			}

			l := &Loader{path: path}
			if err := l.Append(Host{Alias: "prod", Hostname: "myhost", User: "admin", Port: "2222"}); err != nil {
				t.Fatalf("Append returned error: %v", err)
			}

			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("reading result: %v", err)
			}
			if string(got) != tt.want {
				t.Fatalf("got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestLoaderAppendOmitsEmptyFields(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")

	l := &Loader{path: path}
	if err := l.Append(Host{Alias: "simple", Hostname: "simple"}); err != nil {
		t.Fatalf("Append returned error: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading result: %v", err)
	}
	want := "Host simple\n    HostName simple\n"
	if string(got) != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
}
