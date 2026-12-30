package security

import (
	"errors"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Outbound limits the destinations of httpRequest actions only.
type Outbound struct {
	AllowedOrigins      []string `yaml:"allowedOrigins"`
	AllowedPrivateCIDRs []string `yaml:"allowedPrivateCIDRs"`
}

func (o *Outbound) Valid() error {
	if o == nil {
		return nil
	}
	if len(o.AllowedOrigins) == 0 {
		return errors.New("outbound.allowedOrigins must not be empty")
	}
	for _, origin := range o.AllowedOrigins {
		u, err := url.Parse(origin)
		if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || origin != u.Scheme+"://"+u.Host || strings.ContainsAny(u.Host, "*%") || strings.HasSuffix(u.Host, ":") {
			return errors.New("outbound.allowedOrigins requires exact HTTP(S) origins without credentials, paths, queries or fragments")
		}
		if p := u.Port(); p != "" {
			if n, err := strconv.ParseUint(p, 10, 16); err != nil || n == 0 {
				return errors.New("outbound.allowedOrigins contains an invalid port")
			}
		}
	}
	for _, entry := range o.AllowedPrivateCIDRs {
		prefix, err := netip.ParsePrefix(entry)
		if err != nil || prefix != prefix.Masked() || !slices.ContainsFunc(outboundPrivate, func(parent netip.Prefix) bool {
			return parent.Bits() <= prefix.Bits() && parent.Contains(prefix.Addr())
		}) {
			return errors.New("outbound.allowedPrivateCIDRs requires network prefixes within private or loopback ranges")
		}
	}
	return nil
}

func (o *Outbound) AllowsOrigin(u *url.URL) bool {
	return u.User == nil && slices.Contains(o.AllowedOrigins, u.Scheme+"://"+u.Host)
}

var outboundPrivate = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"), netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("::1/128"),
}

// IsGlobalUnicast includes private and special-use networks.
var outboundReserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}
var outboundIPv6Global = netip.MustParsePrefix("2000::/3")

func (o *Outbound) AllowsIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if ip.IsLoopback() || ip.IsPrivate() {
		for _, entry := range o.AllowedPrivateCIDRs {
			if p, err := netip.ParsePrefix(entry); err == nil && p.Contains(ip) {
				return true
			}
		}
		return false
	}
	if !ip.IsGlobalUnicast() || (ip.Is6() && !outboundIPv6Global.Contains(ip)) {
		return false
	}
	return !slices.ContainsFunc(outboundReserved, func(p netip.Prefix) bool { return p.Contains(ip) })
}
