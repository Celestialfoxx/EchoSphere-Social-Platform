package handler

import "testing"

func TestValidUsername(t *testing.T) {
	tests := []struct {
		name     string
		username string
		want     bool
	}{
		{name: "letters and numbers", username: "alice123", want: true},
		{name: "underscore", username: "alice_123", want: true},
		{name: "too short", username: "ab", want: false},
		{name: "space rejected", username: "alice smith", want: false},
		{name: "symbol rejected", username: "alice!", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validUsername(tt.username); got != tt.want {
				t.Fatalf("validUsername(%q) = %v, want %v", tt.username, got, tt.want)
			}
		})
	}
}

func TestValidPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{name: "minimum length", password: "12345678", want: true},
		{name: "too short", password: "1234567", want: false},
		{name: "bcrypt max length", password: string(make([]byte, 72)), want: true},
		{name: "too long for bcrypt", password: string(make([]byte, 73)), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validPassword(tt.password); got != tt.want {
				t.Fatalf("validPassword(%q) = %v, want %v", tt.password, got, tt.want)
			}
		})
	}
}
