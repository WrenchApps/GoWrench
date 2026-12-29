package connection_settings

import (
	"fmt"
	"net/url"
	"strings"
	"wrench/app/manifest/validation"
	"wrench/storage"
)

type StorageConnection struct {
	ID       string          `yaml:"id"`
	Provider string          `yaml:"provider"`
	Local    *LocalStorage   `yaml:"local"`
	S3       *S3Storage      `yaml:"s3"`
	Extra    map[string]any  `yaml:",inline"`
	Client   storage.Storage `yaml:"-"`
}
type LocalStorage struct {
	Root  string         `yaml:"root"`
	Extra map[string]any `yaml:",inline"`
}
type S3Storage struct {
	Bucket    string         `yaml:"bucket"`
	Region    string         `yaml:"region"`
	Endpoint  string         `yaml:"endpoint"`
	PathStyle bool           `yaml:"pathStyle"`
	Extra     map[string]any `yaml:",inline"`
}

func (s *ConnectionSettings) StorageByID(id string) *StorageConnection {
	if s != nil {
		for i := range s.Storage {
			if s.Storage[i].ID == id {
				return &s.Storage[i]
			}
		}
	}
	return nil
}
func missing(v string) bool { return strings.TrimSpace(v) == "" || strings.Contains(v, "{{") }
func (s *ConnectionSettings) ValidateStorage() validation.ValidateResult {
	var result validation.ValidateResult
	if s == nil {
		return result
	}
	seen := map[string]bool{}
	for _, c := range s.Storage {
		add := func(msg string) { result.AddError(fmt.Sprintf("connections.storage[%s].%s", c.ID, msg)) }
		if missing(c.ID) {
			add("id is required")
		}
		if seen[c.ID] {
			add("id duplicated")
		}
		seen[c.ID] = true
		for k := range c.Extra {
			add(k + " is not supported")
		}
		if c.Provider != "local" && c.Local != nil {
			add("local is incompatible with provider " + c.Provider)
		}
		if c.Provider != "s3" && c.S3 != nil {
			add("s3 is incompatible with provider " + c.Provider)
		}
		switch c.Provider {
		case "memory":
		case "local":
			if c.Local == nil || missing(c.Local.Root) {
				add("local.root is required")
			} else {
				for k := range c.Local.Extra {
					add("local." + k + " is not supported")
				}
			}
		case "s3":
			v := c.S3
			if v == nil {
				add("s3 is required")
				continue
			}
			if missing(v.Bucket) || strings.ContainsAny(v.Bucket, " /\\") {
				add("s3.bucket is required and must be a bucket name")
			}
			if missing(v.Region) {
				add("s3.region is required")
			}
			if v.Endpoint != "" {
				u, e := url.Parse(v.Endpoint)
				if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") || missing(v.Endpoint) {
					add("s3.endpoint must be an HTTP(S) URL without credentials or query")
				}
			}
			for k := range v.Extra {
				add("s3." + k + " is not supported")
			}
		default:
			add("provider must be local, memory or s3")
		}
	}
	return result
}
