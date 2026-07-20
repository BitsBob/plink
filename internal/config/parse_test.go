package config

import "testing"

func TestParseHostInput(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Host
		wantErr bool
	}{
		{"alias only", "prod", Host{Alias: "prod", Hostname: "prod"}, false},
		{"alias and host", "prod myhost", Host{Alias: "prod", Hostname: "myhost"}, false},
		{"user at host", "prod admin@myhost", Host{Alias: "prod", Hostname: "myhost", User: "admin"}, false},
		{"host colon port", "prod myhost:2222", Host{Alias: "prod", Hostname: "myhost", Port: "2222"}, false},
		{"user host port combined", "prod admin@myhost:2222", Host{Alias: "prod", Hostname: "myhost", User: "admin", Port: "2222"}, false},
		{"host then bare port token", "prod myhost 2222", Host{Alias: "prod", Hostname: "myhost", Port: "2222"}, false},
		{"host then user token", "prod myhost admin", Host{Alias: "prod", Hostname: "myhost", User: "admin"}, false},
		{"host user port positional", "prod myhost admin 2222", Host{Alias: "prod", Hostname: "myhost", User: "admin", Port: "2222"}, false},
		{"empty input", "", Host{}, true},
		{"whitespace only", "   ", Host{}, true},
		{"alias with trailing space", "prod   ", Host{Alias: "prod", Hostname: "prod"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseHostInput(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
