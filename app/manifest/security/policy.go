package security

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/http/httpguts"
	"gopkg.in/yaml.v3"
)

type Policy struct {
	ID             string            `yaml:"id"`
	TrustedProxies []string          `yaml:"trustedProxies"`
	Allow          []string          `yaml:"allow"`
	Deny           []string          `yaml:"deny"`
	Countries      []string          `yaml:"allowedCountries"`
	Remove         []string          `yaml:"removeHeaders"`
	Propagate      []string          `yaml:"allowedPropagation"`
	Headers        map[string]string `yaml:"responseHeaders"`
	APIKey         *KeyRule          `yaml:"apiKey"`
	Replay         *Replay           `yaml:"antiReplay"`
	Introspection  *Introspection    `yaml:"introspection"`
	Authorization  string            `yaml:"authorizationUrl"`
	WAF            string            `yaml:"wafUrl"`
	Audit          bool              `yaml:"audit"`
	MaskTags       []string          `yaml:"maskTraceTags"`
}
type KeyRule struct {
	IDs    []string `yaml:"ids"`
	Scopes []string `yaml:"requiredScopes"`
}
type Key struct {
	ID        string   `yaml:"id"`
	Hash      string   `yaml:"keyHash"`
	Scopes    []string `yaml:"scopes"`
	ExpiresAt string   `yaml:"expiresAt"`
}
type Replay struct {
	RedisID string `yaml:"redisConnectionId"`
	Key     string `yaml:"key"`
	Window  int64  `yaml:"windowSeconds"`
}
type Introspection struct {
	URL      string   `yaml:"url"`
	ClientID string   `yaml:"clientId"`
	Secret   string   `yaml:"clientSecret"`
	Scopes   []string `yaml:"requiredScopes"`
}

// Reject misspelled controls without changing legacy manifest decoding.
func strictSecurity(n *yaml.Node, v any) error {
	data, err := yaml.Marshal(n)
	if err != nil {
		return errors.New("invalid security configuration")
	}
	d := yaml.NewDecoder(strings.NewReader(string(data)))
	d.KnownFields(true)
	if d.Decode(v) != nil {
		return errors.New("unknown field or invalid type in security configuration")
	}
	return nil
}

func (p *Policy) UnmarshalYAML(n *yaml.Node) error {
	type raw Policy
	return strictSecurity(n, (*raw)(p))
}

func (k *Key) UnmarshalYAML(n *yaml.Node) error { type raw Key; return strictSecurity(n, (*raw)(k)) }

type Rule struct {
	Policy
	trusted, allow, deny []netip.Prefix
	keys                 []credential
}
type credential struct {
	Key
	digest []byte
	expiry time.Time
}

func controlURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == ""
}

func CompilePolicies(policies []Policy, keys []Key, redis map[string]bool) (map[string]*Rule, error) {
	known := map[string]credential{}
	used := map[string]bool{}
	for _, k := range keys {
		digest, err := hex.DecodeString(k.Hash)
		if k.ID == "" || known[k.ID].ID != "" || err != nil || len(digest) != sha256.Size || used[string(digest)] {
			return nil, fmt.Errorf("apiKeys %q requires unique id and unique SHA-256 keyHash", k.ID)
		}
		used[string(digest)] = true
		c := credential{Key: k, digest: digest}
		if k.ExpiresAt != "" {
			c.expiry, err = time.Parse(time.RFC3339, k.ExpiresAt)
			if err != nil {
				return nil, fmt.Errorf("apiKeys %q invalid expiresAt", k.ID)
			}
		}
		known[k.ID] = c
	}
	rules := map[string]*Rule{}
	for _, p := range policies {
		if p.ID == "" || rules[p.ID] != nil {
			return nil, fmt.Errorf("securityPolicies requires unique id %q", p.ID)
		}
		r := &Rule{Policy: p}
		if err := r.compile(known, redis); err != nil {
			return nil, fmt.Errorf("securityPolicies %q: %w", p.ID, err)
		}
		rules[p.ID] = r
	}
	return rules, nil
}

func (r *Rule) compile(known map[string]credential, redis map[string]bool) error {
	if err := r.compileNetworks(); err != nil {
		return err
	}
	if err := r.validateCountries(); err != nil {
		return err
	}
	if err := r.validateHeaders(); err != nil {
		return err
	}
	if err := r.compileKeys(known); err != nil {
		return err
	}
	return r.validateServices(redis)
}

func (r *Rule) validateServices(redis map[string]bool) error {
	if a := r.Replay; a != nil {
		if !redis[a.RedisID] || a.RedisID == "" || len(a.Key) < 32 || strings.Contains(a.Key, "{{") || a.Window < 1 || a.Window > 3600 {
			return errors.New("antiReplay requires redisConnectionId, key of at least 32 bytes and windowSeconds 1..3600")
		}
	}
	if a := r.Introspection; a != nil {
		if !controlURL(a.URL) || a.ClientID == "" || a.Secret == "" || strings.Contains(a.Secret, "{{") {
			return errors.New("introspection requires HTTPS url, clientId and clientSecret")
		}
	}
	if r.Authorization != "" && !controlURL(r.Authorization) || r.WAF != "" && !controlURL(r.WAF) {
		return errors.New("authorizationUrl and wafUrl require HTTPS")
	}
	return nil
}

func containsIP(list []netip.Prefix, ip netip.Addr) bool {
	for _, p := range list {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// Walk from the socket peer towards the first untrusted hop.
func (r *Rule) Client(peer, forwarded, country string) (string, bool) {
	addr, err := netip.ParseAddrPort(peer)
	if err != nil {
		return "", len(r.trusted)+len(r.allow)+len(r.deny) == 0
	}
	ip := addr.Addr().Unmap()
	trusted := containsIP(r.trusted, ip)
	if len(r.Countries) > 0 && (!trusted || !slices.Contains(r.Countries, country)) {
		return "", false
	}
	if trusted {
		hops := strings.Split(forwarded, ",")
		for i := len(hops) - 1; i >= 0 && containsIP(r.trusted, ip); i-- {
			ip, err = netip.ParseAddr(strings.TrimSpace(hops[i]))
			if err != nil || ip.Zone() != "" {
				return "", false
			}
			ip = ip.Unmap()
		}
	}
	return ip.String(), !containsIP(r.deny, ip) && (len(r.allow) == 0 || containsIP(r.allow, ip))
}

func HasScopes(scopes, required []string) bool {
	for _, s := range required {
		if s == "" || !slices.Contains(scopes, s) {
			return false
		}
	}
	return true
}

func (r *Rule) Authenticate(value string, now time.Time) (string, int) {
	sum := sha256.Sum256([]byte(value))
	for _, k := range r.keys {
		if value != "" && subtle.ConstantTimeCompare(k.digest, sum[:]) == 1 && (k.ExpiresAt == "" || now.Before(k.expiry)) {
			if !HasScopes(k.Scopes, r.APIKey.Scopes) {
				return "", 403
			}
			return k.ID, 0
		}
	}
	return "", 401
}

func (r *Rule) compileNetworks() error {
	for _, group := range []struct {
		name string
		raw  []string
		dst  *[]netip.Prefix
	}{
		{"trustedProxies", r.TrustedProxies, &r.trusted}, {"allow", r.Allow, &r.allow}, {"deny", r.Deny, &r.deny}} {
		for _, s := range group.raw {
			prefix, err := netip.ParsePrefix(s)
			if err != nil || prefix.Addr().Is4In6() {
				return fmt.Errorf("invalid %s CIDR", group.name)
			}
			*group.dst = append(*group.dst, prefix)
		}
	}
	return nil
}

func (r *Rule) validateCountries() error {
	for _, cc := range r.Countries {
		if len(r.trusted) == 0 || len(cc) != 2 || cc[0] < 'A' || cc[0] > 'Z' || cc[1] < 'A' || cc[1] > 'Z' {
			return errors.New("allowedCountries requires trustedProxies and uppercase two-letter codes")
		}
	}
	return nil
}

func (r *Rule) validateHeaders() error {
	for _, h := range slices.Concat(r.Remove, r.Propagate) {
		if !httpguts.ValidHeaderFieldName(h) {
			return errors.New("invalid request header name")
		}
	}
	seenHeaders := map[string]bool{}
	for h, v := range r.Headers {
		name := strings.ToLower(h)
		if seenHeaders[name] {
			return fmt.Errorf("duplicate responseHeaders name %q", h)
		}
		seenHeaders[name] = true
		switch strings.ToLower(h) {
		case "strict-transport-security", "content-security-policy", "x-frame-options", "x-content-type-options", "referrer-policy", "permissions-policy", "cross-origin-opener-policy", "cross-origin-resource-policy", "cache-control":
		default:
			return fmt.Errorf("unsupported responseHeaders name %q", h)
		}
		if v == "" || !httpguts.ValidHeaderFieldValue(v) {
			return errors.New("invalid responseHeaders value")
		}
	}
	return nil
}

func (r *Rule) compileKeys(known map[string]credential) error {
	if a := r.APIKey; a != nil {
		if len(a.IDs) == 0 {
			return errors.New("apiKey.ids required")
		}
		for _, id := range a.IDs {
			c, ok := known[id]
			if !ok {
				return fmt.Errorf("unknown apiKey id %q", id)
			}
			r.keys = append(r.keys, c)
		}
	}
	return nil
}
