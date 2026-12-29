// Package s3 adapts AWS S3 and compatible endpoints to storage.Storage.
package s3

import (
	"context"
	"errors"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	sdk "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"io"
	"wrench/storage"
)

type Options struct {
	Bucket, Region, Endpoint string
	PathStyle                bool
}
type Store struct {
	client *sdk.Client
	bucket *string
}

func New(ctx context.Context, o Options) (*Store, error) {
	if o.Bucket == "" || o.Region == "" {
		return nil, storage.ErrInvalid
	}
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(o.Region))
	if err != nil {
		return nil, translate(ctx, err)
	}
	client := sdk.NewFromConfig(cfg, func(opt *sdk.Options) {
		opt.UsePathStyle = o.PathStyle
		if o.Endpoint != "" {
			opt.BaseEndpoint = aws.String(o.Endpoint)
		}
		opt.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
	})
	return &Store{client, aws.String(o.Bucket)}, nil
}
func translate(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, storage.ErrTooLarge) {
		return storage.ErrTooLarge
	}
	var api smithy.APIError
	if errors.As(err, &api) {
		switch api.ErrorCode() {
		case "NoSuchKey", "NotFound":
			return storage.ErrNotFound
		case "AccessDenied", "Forbidden", "InvalidAccessKeyId", "SignatureDoesNotMatch":
			return storage.ErrDenied
		case "EntityTooLarge":
			return storage.ErrTooLarge
		case "InvalidArgument", "InvalidRequest":
			return storage.ErrInvalid
		}
	}
	return storage.ErrUnavailable
}
func (s *Store) Put(ctx context.Context, key string, r io.Reader, o storage.PutOptions) error {
	r, err := o.Reader(ctx, key, r)
	if err != nil {
		return err
	}
	uploader := manager.NewUploader(s.client, func(u *manager.Uploader) { u.Concurrency = 1 })
	_, err = uploader.Upload(ctx, &sdk.PutObjectInput{Bucket: s.bucket, Key: &key, Body: r, ContentType: &o.ContentType})
	return translate(ctx, err)
}
func (s *Store) Get(ctx context.Context, key string) (io.ReadCloser, storage.ObjectInfo, error) {
	if err := storage.Check(ctx, key); err != nil {
		return nil, storage.ObjectInfo{}, err
	}
	out, err := s.client.GetObject(ctx, &sdk.GetObjectInput{Bucket: s.bucket, Key: &key})
	if err != nil {
		return nil, storage.ObjectInfo{}, translate(ctx, err)
	}
	return storage.Stream(ctx, out.Body), storage.ObjectInfo{Key: key, ContentType: aws.ToString(out.ContentType), Size: aws.ToInt64(out.ContentLength)}, nil
}
func (s *Store) Stat(ctx context.Context, key string) (storage.ObjectInfo, error) {
	if err := storage.Check(ctx, key); err != nil {
		return storage.ObjectInfo{}, err
	}
	out, err := s.client.HeadObject(ctx, &sdk.HeadObjectInput{Bucket: s.bucket, Key: &key})
	if err != nil {
		return storage.ObjectInfo{}, translate(ctx, err)
	}
	return storage.ObjectInfo{Key: key, ContentType: aws.ToString(out.ContentType), Size: aws.ToInt64(out.ContentLength)}, nil
}
func (s *Store) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.Stat(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}
func (s *Store) Delete(ctx context.Context, key string) error {
	if err := storage.Check(ctx, key); err != nil {
		return err
	}
	_, err := s.client.DeleteObject(ctx, &sdk.DeleteObjectInput{Bucket: s.bucket, Key: &key})
	return translate(ctx, err)
}
func (s *Store) List(ctx context.Context, o storage.ListOptions) (storage.ListResult, error) {
	if err := o.Validate(ctx); err != nil {
		return storage.ListResult{}, err
	}
	in := &sdk.ListObjectsV2Input{Bucket: s.bucket, Prefix: &o.Prefix, MaxKeys: aws.Int32(int32(o.Limit))}
	if o.After != "" {
		in.StartAfter = &o.After
	}
	out, err := s.client.ListObjectsV2(ctx, in)
	if err != nil {
		return storage.ListResult{}, translate(ctx, err)
	}
	result := storage.ListResult{Keys: []string{}}
	for _, obj := range out.Contents {
		result.Keys = append(result.Keys, aws.ToString(obj.Key))
	}
	if aws.ToBool(out.IsTruncated) && len(result.Keys) > 0 {
		result.Next = result.Keys[len(result.Keys)-1]
	}
	return result, nil
}
