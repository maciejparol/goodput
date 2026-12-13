package clientip

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestAddress(t *testing.T) {
	resolver := NewResolver([]netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")})
	tests := map[string]struct {
		peer      string
		forwarded []string
		want      string
	}{
		"direct":                     {"192.168.1.2:5000", nil, "192.168.1.2"},
		"behind a proxy":             {"10.0.0.1:5000", []string{"192.168.1.2"}, "192.168.1.2"},
		"behind two proxies":         {"10.0.0.1:5000", []string{"192.168.1.2, 10.0.0.2"}, "192.168.1.2"},
		"in two headers":             {"10.0.0.1:5000", []string{"192.168.1.2", "10.0.0.2"}, "192.168.1.2"},
		"forged in front of a proxy": {"10.0.0.1:5000", []string{"1.1.1.1, 192.168.1.2"}, "192.168.1.2"},
		"forged without a proxy":     {"192.168.1.2:5000", []string{"1.1.1.1"}, "192.168.1.2"},
		"proxy without the header":   {"10.0.0.1:5000", nil, "10.0.0.1"},
		"nonsense in the header":     {"10.0.0.1:5000", []string{"unknown"}, "10.0.0.1"},
		"IPv6":                       {"10.0.0.1:5000", []string{"fd00::5"}, "fd00::5"},
		"IPv4 on an IPv6 socket":     {"[::ffff:10.0.0.1]:5000", []string{"192.168.1.2"}, "192.168.1.2"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = test.peer
			r.Header["X-Forwarded-For"] = test.forwarded
			if got := resolver.Address(r).String(); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}
