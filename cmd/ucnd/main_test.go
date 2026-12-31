package main

import "testing"

func TestLocalUIURL(t *testing.T) {
	tests := []struct {
		name string
		addr string
		want string
	}{
		{name: "loopback", addr: "127.0.0.1:8545", want: "http://127.0.0.1:8545/"},
		{name: "wildcard ipv4", addr: "0.0.0.0:8545", want: "http://127.0.0.1:8545/"},
		{name: "empty host", addr: ":8545", want: "http://127.0.0.1:8545/"},
		{name: "ipv6 loopback", addr: "[::1]:8545", want: "http://[::1]:8545/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := localUIURL(tt.addr)
			if err != nil {
				t.Fatalf("localUIURL(%q): %v", tt.addr, err)
			}
			if got != tt.want {
				t.Fatalf("localUIURL(%q) = %q, want %q", tt.addr, got, tt.want)
			}
		})
	}
}

func TestLocalUIURLRejectsInvalidAddress(t *testing.T) {
	if _, err := localUIURL("not-an-address"); err == nil {
		t.Fatal("expected invalid RPC address to fail")
	}
}
