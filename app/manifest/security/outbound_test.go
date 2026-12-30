package security

import (
	"net/netip"
	"testing"
)

func TestOutboundConfiguration(t *testing.T) {
	for _, v := range []string{"", "http://", "https://*.example.invalid", "https://example.invalid/", "https://a@b", "https://host:65536", "ftp://host", "http://host?q"} {
		if (&Outbound{AllowedOrigins: []string{v}}).Valid() == nil {
			t.Errorf("accepted %q", v)
		}
	}
	for _, v := range []string{"", "10.1.1.0/8", "10.0.0.0/7", "169.254.0.0/16", "::/0"} {
		if (&Outbound{AllowedOrigins: []string{"https://catalog.example.invalid"}, AllowedPrivateCIDRs: []string{v}}).Valid() == nil {
			t.Errorf("accepted %q", v)
		}
	}
}

func TestOutboundIP(t *testing.T) {
	p := &Outbound{AllowedOrigins: []string{"https://catalog.example.invalid"}, AllowedPrivateCIDRs: []string{"10.1.0.0/16"}}
	if err := p.Valid(); err != nil {
		t.Fatal(err)
	}
	for _, addr := range []string{"10.1.0.7", "8.8.8.8", "2606:4700:4700::1111"} {
		if !p.AllowsIP(netip.MustParseAddr(addr)) {
			t.Errorf("denied %s", addr)
		}
	}
	for _, addr := range []string{"10.2.0.1", "::ffff:127.0.0.1", "169.254.169.254", "100.100.100.200", "0.0.0.0", "224.0.0.1", "::1", "fc00::1", "fe80::1", "64:ff9b::1", "192.168.0.1", "172.16.0.1"} {
		if p.AllowsIP(netip.MustParseAddr(addr)) {
			t.Errorf("allowed %s", addr)
		}
	}
}

func TestOutboundRegistry(t *testing.T) {
	if len(outboundPrivate) != 6 || len(outboundReserved) != 13 || outboundIPv6Global.String() != "2000::/3" {
		t.Fatal("unexpected outbound network boundaries")
	}
	policy := &Outbound{AllowedOrigins: []string{"https://catalog.example.invalid"}}
	for _, group := range [][]netip.Prefix{outboundPrivate, outboundReserved} {
		for _, prefix := range group {
			if policy.AllowsIP(prefix.Addr()) {
				t.Errorf("allowed %s by default", prefix)
			}
			explicit := *policy
			explicit.AllowedPrivateCIDRs = []string{prefix.String()}
			private := prefix.Addr().IsPrivate() || prefix.Addr().IsLoopback()
			if (explicit.Valid() == nil) != private || explicit.AllowsIP(prefix.Addr()) != private {
				t.Errorf("incorrect exception for %s", prefix)
			}
		}
	}
}
