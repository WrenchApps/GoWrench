package security

import (
	_ "embed"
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
		if err := validateOrigin(origin); err != nil {
			return err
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

// These are classification boundaries, never connection targets. The conservative
// ranges include special-use blocks even where IANA lists individual exceptions.
// https://www.iana.org/assignments/iana-ipv4-special-registry/
// https://www.iana.org/assignments/iana-ipv6-special-registry/
// https://www.iana.org/assignments/ipv6-address-space/
//
//go:embed outbound-prefixes.txt
var outboundPrefixes string

var outboundPrivate, outboundReserved, outboundIPv6Global = loadOutboundPrefixes()

func loadOutboundPrefixes() (private, reserved []netip.Prefix, global6 netip.Prefix) {
	for line := range strings.Lines(outboundPrefixes) {
		class, cidr, _ := strings.Cut(strings.TrimSpace(line), " ")
		prefix := netip.MustParsePrefix(cidr)
		switch class {
		case "private":
			private = append(private, prefix)
		case "reserved":
			reserved = append(reserved, prefix)
		case "global6":
			global6 = prefix
		default:
			panic("unknown outbound prefix class")
		}
	}
	if len(private) == 0 || len(reserved) == 0 || !global6.IsValid() {
		panic("incomplete outbound prefix table")
	}
	return
}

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

func validateOrigin(origin string) error {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") || origin != u.Scheme+"://"+u.Host || strings.ContainsAny(u.Host, "*%") || strings.HasSuffix(u.Host, ":") {
		return errors.New("outbound.allowedOrigins requires exact HTTP(S) origins without credentials, paths, queries or fragments")
	}
	if p := u.Port(); p != "" {
		if n, err := strconv.ParseUint(p, 10, 16); err != nil || n == 0 {
			return errors.New("outbound.allowedOrigins contains an invalid port")
		}
	}
	return nil
}
