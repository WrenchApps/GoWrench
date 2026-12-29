package action_settings

import (
	"context"
	"strings"
	"wrench/app/manifest/validation"
	"wrench/storage"
)

type ObjectStorageSettings struct {
	ConnectionID string         `yaml:"connectionId"`
	Provider     string         `yaml:"provider"`
	Operation    string         `yaml:"operation"`
	Key          string         `yaml:"key"`
	Prefix       string         `yaml:"prefix"`
	After        string         `yaml:"after"`
	Limit        int            `yaml:"limit"`
	MaxBytes     int64          `yaml:"maxBytes"`
	Extra        map[string]any `yaml:",inline"`
}

func (o *ObjectStorageSettings) SizeLimit() int64 {
	if o.MaxBytes > 0 {
		return o.MaxBytes
	}
	return 32 << 20
}

// Body expressions must still see the original request.
func (o *ObjectStorageSettings) DirectUpload() bool {
	_, expr, dynamic := strings.Cut(o.Key, "{{")
	return o.Operation == "put" && (!dynamic || strings.HasPrefix(expr, "wrenchContext.request.headers.") && !strings.Contains(expr, "??"))
}

func (a *ActionSettings) ValidateStorage() validation.ValidateResult {
	var r validation.ValidateResult
	add := func(msg string) { r.AddError("actions[" + a.Id + "].objectStorage " + msg) }
	o := a.ObjectStorage
	if a.Type != ActionTypeObjectStorage {
		if o != nil || a.Type == "storageS3" || a.Type == "storageLocal" || a.Type == "storageMemory" {
			add("requires type objectStorage")
		}
		return r
	}
	if strings.TrimSpace(a.Id) == "" {
		add("requires action id")
	}
	if o == nil {
		add("is required")
		return r
	}
	if a.Http != nil || a.File != nil || a.Kafka != nil || a.DynamoDb != nil || a.Nats != nil || a.SNS != nil || a.Func != nil {
		add("cannot use other action settings")
	}
	for k := range o.Extra {
		add(k + " is not supported")
	}
	for _, v := range []string{o.Key, o.Prefix, o.After} {
		if strings.Contains(v, "{{") && (!strings.HasSuffix(v, "}}") || strings.Count(v, "{{") != 1 || strings.Count(v, "}}") != 1) {
			add("expected one expression at the end of key, prefix or after")
		}
	}
	if strings.TrimSpace(o.ConnectionID) == "" {
		add("connectionId is required")
	}
	if o.MaxBytes < 0 || o.MaxBytes > 0 && o.Operation != "put" && o.Operation != "get" {
		add("maxBytes requires put or get and a positive size")
	}
	if use, _ := a.ShouldUseBodyRef(); use && o.Operation != "put" {
		add("body.use requires put")
	}
	switch o.Operation {
	case "list":
		if o.Key != "" {
			add("key is incompatible with list")
		}
		options := storage.ListOptions{Prefix: o.Prefix, After: o.After, Limit: o.Limit}
		if strings.Contains(o.Prefix, "{{") || strings.Contains(o.After, "{{") {
			options.Prefix = ""
			options.After = ""
		}
		if options.Validate(context.Background()) != nil {
			add("invalid prefix, after or limit")
		}
	case "put", "get", "delete", "exists", "stat":
		if storage.Check(context.Background(), o.Key) != nil {
			add("key is required and must be valid")
		}
		if o.Prefix != "" || o.After != "" || o.Limit != 0 {
			add("prefix, after and limit require list")
		}
	default:
		add("operation must be put, get, delete, exists, stat or list")
	}
	return r
}
