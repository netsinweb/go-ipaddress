package ip_test

import (
	"testing"

	"github.com/netsinweb/go-ipaddress/ip"
)

func TestIp2bit(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want string
	}{
		{
			name: "Zero IP",
			ip:   "0.0.0.0",
			want: "00000000000000000000000000000000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ip.Ip2bit(tt.ip); got != tt.want {
				t.Errorf("Bit2ip() = %v, want %v", got, tt.want)
			}
		})
	}
}
