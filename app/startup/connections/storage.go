package connections

import (
	"context"
	"fmt"
	"strings"
	"wrench/app/manifest/application_settings"
	"wrench/storage/local"
	"wrench/storage/memory"
	"wrench/storage/s3"
)

// LoadStorage validates the merged configuration before constructing any clients.
func LoadStorage(ctx context.Context, cfg *application_settings.ApplicationSettings) error {
	c := cfg.Connections
	if result := c.ValidateStorage(); result.HasError() {
		return fmt.Errorf("invalid storage configuration: %s", strings.Join(result.GetErrors(), ", "))
	}
	if c == nil {
		return nil
	}
	for i := range c.Storage {
		item := &c.Storage[i]
		var err error
		switch item.Provider {
		case "memory":
			item.Client = memory.New()
		case "local":
			item.Client, err = local.New(item.Local.Root)
		case "s3":
			v := item.S3
			item.Client, err = s3.New(ctx, s3.Options{Bucket: v.Bucket, Region: v.Region, Endpoint: v.Endpoint, PathStyle: v.PathStyle})
		}
		if err != nil {
			return fmt.Errorf("storage connection %q failed: %w", item.ID, err)
		}
	}
	return nil
}
