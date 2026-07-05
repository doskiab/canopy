package rpc

import (
	"testing"

	"github.com/canopy-network/canopy/lib"
)

func TestIsTrustedAdminOrigin(t *testing.T) {
	s := &Server{
		config: lib.Config{
			RPCConfig: lib.RPCConfig{
				WalletPort:   "50000",
				ExplorerPort: "50001",
				RPCPort:      "50002",
				AdminPort:    "50003",
			},
		},
	}
	tests := []struct {
		name   string
		origin string
		want   bool
	}{
		{"wallet on localhost", "http://localhost:50000", true},
		{"explorer on localhost", "http://localhost:50001", true},
		{"wallet on remote host", "http://192.168.1.5:50000", true},
		{"explorer over https", "https://node.example.com:50001", true},
		{"admin port itself is not a front-end", "http://localhost:50003", false},
		{"rpc port is not a front-end", "http://localhost:50002", false},
		{"third-party website (https)", "https://evil.com", false},
		{"third-party website (http)", "http://evil.com", false},
		{"third-party website with wallet-like path", "https://evil.com:443", false},
		{"empty origin", "", false},
		{"malformed origin", "http://%zz", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := s.isTrustedAdminOrigin(tt.origin); got != tt.want {
				t.Fatalf("isTrustedAdminOrigin(%q) = %v, want %v", tt.origin, got, tt.want)
			}
		})
	}
}
