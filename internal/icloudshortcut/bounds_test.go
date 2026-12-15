package icloudshortcut

import (
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestRetryDelayBounds(t *testing.T) {
	cases := []struct {
		name   string
		header string
		want   time.Duration
	}{
		{"missing", "", 250 * time.Millisecond},
		{"zero", "0", 0},
		{"ordinary", "2", 2 * time.Second},
		{"limit", "30", 30 * time.Second},
		{"above_limit", "31", 30 * time.Second},
		{"largest_integer", strconv.Itoa(int(^uint(0) >> 1)), 30 * time.Second},
		{"negative", "-1", 250 * time.Millisecond},
		{"invalid", "later", 250 * time.Millisecond},
		{"past_date", time.Now().Add(-time.Hour).UTC().Format(http.TimeFormat), 0},
		{"future_date", time.Now().Add(time.Hour).UTC().Format(http.TimeFormat), 30 * time.Second},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := &http.Response{Header: make(http.Header)}
			response.Header.Set("Retry-After", tc.header)
			if got := retryDelay(response, 0); got != tc.want {
				t.Fatalf("delay = %s, want %s", got, tc.want)
			}
		})
	}
	if got := retryDelay(&http.Response{Header: make(http.Header)}, 1); got != 500*time.Millisecond {
		t.Fatalf("second fallback = %s", got)
	}
}

func TestPublicIPRequiresGlobalUnicast(t *testing.T) {
	cases := []struct {
		name string
		ip   string
		want bool
	}{
		// Documentation addresses provide ordinary global-unicast classification
		// controls without making any network request or claiming reachability.
		{"global_unicast_ipv4", "192.0.2.1", true},
		{"global_unicast_ipv6", "2001:db8::1", true},
		{"loopback_ipv4", "127.0.0.1", false},
		{"loopback_ipv6", "::1", false},
		{"private_ipv4", "10.0.0.1", false},
		{"private_ipv6", "fc00::1", false},
		{"link_local_ipv4", "169.254.1.1", false},
		{"link_local_ipv6", "fe80::1", false},
		{"unspecified_ipv4", "0.0.0.0", false},
		{"unspecified_ipv6", "::", false},
		{"multicast_ipv4", "239.1.2.3", false},
		{"multicast_ipv6", "ff02::1", false},
		{"broadcast_ipv4", "255.255.255.255", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ip := net.ParseIP(tc.ip)
			if ip == nil {
				t.Fatal("invalid test address")
			}
			if got := isPublicIP(ip); got != tc.want {
				t.Fatalf("classification = %t, want %t", got, tc.want)
			}
		})
	}
	if isPublicIP(nil) {
		t.Fatal("missing address was classified as public")
	}
}
