package storage

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	smithyhttp "github.com/aws/smithy-go/transport/http"

	"github.com/jpunique/clare-vogue/backend/pkg/media/model"
)

// Storage is the private object storage the media service depends on.
type Storage interface {
	CreateUploadURL(ctx context.Context, key, contentType string, size int64) (string, error)
	CreateDownloadURL(ctx context.Context, key string) (string, error)
	InspectObject(ctx context.Context, key string) (int64, error)
	ReadObjectPrefix(ctx context.Context, key string) ([]byte, error)
	DeleteObject(ctx context.Context, key string) error
}

// S3 wraps S3-compatible private storage.
type S3 struct {
	bucket    string
	client    *s3.Client
	presigner *s3.PresignClient
}

// New reads the OBJECT_STORAGE_* env vars. Missing configuration
// is not an error here; it surfaces on first use.
func New() *S3 {
	endpoint := os.Getenv("OBJECT_STORAGE_ENDPOINT")
	publicEndpoint := os.Getenv("OBJECT_STORAGE_PUBLIC_ENDPOINT")
	if publicEndpoint == "" {
		publicEndpoint = endpoint
	}
	accessKey := os.Getenv("OBJECT_STORAGE_ACCESS_KEY_ID")
	secretKey := os.Getenv("OBJECT_STORAGE_SECRET_ACCESS_KEY")
	bucket := os.Getenv("OBJECT_STORAGE_BUCKET")
	region := os.Getenv("OBJECT_STORAGE_REGION")
	if region == "" {
		region = "us-east-1"
	}
	if endpoint == "" || accessKey == "" || secretKey == "" || bucket == "" {
		return &S3{}
	}

	newClient := func(base string) *s3.Client {
		return s3.New(s3.Options{
			Region:       region,
			BaseEndpoint: aws.String(base),
			UsePathStyle: true,
			Credentials:  credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		})
	}
	client := newClient(endpoint)
	public := client
	if publicEndpoint != endpoint {
		public = newClient(publicEndpoint)
	}
	return &S3{bucket: bucket, client: client, presigner: s3.NewPresignClient(public)}
}

func (s *S3) require() error {
	if s.client == nil {
		return model.ErrStorageNotConfigured
	}
	return nil
}

func (s *S3) CreateUploadURL(ctx context.Context, key, contentType string, size int64) (string, error) {
	if err := s.require(); err != nil {
		return "", err
	}
	req, err := s.presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        &s.bucket,
		Key:           &key,
		ContentType:   &contentType,
		ContentLength: &size,
	}, s3.WithPresignExpires(model.SignedURLLifetime))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

func (s *S3) CreateDownloadURL(ctx context.Context, key string) (string, error) {
	if err := s.require(); err != nil {
		return "", err
	}
	req, err := s.presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucket,
		Key:    &key,
	}, s3.WithPresignExpires(model.SignedURLLifetime))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

// InspectObject returns the stored object's size.
func (s *S3) InspectObject(ctx context.Context, key string) (int64, error) {
	if err := s.require(); err != nil {
		return 0, err
	}
	out, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &s.bucket, Key: &key})
	if err != nil {
		return 0, wrapNotFound(err)
	}
	if out.ContentLength == nil {
		return 0, nil
	}
	return *out.ContentLength, nil
}

func (s *S3) ReadObjectPrefix(ctx context.Context, key string) ([]byte, error) {
	if err := s.require(); err != nil {
		return nil, err
	}
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucket,
		Key:    &key,
		Range:  aws.String("bytes=0-4100"),
	})
	if err != nil {
		return nil, wrapNotFound(err)
	}
	defer out.Body.Close()
	return io.ReadAll(out.Body)
}

func (s *S3) DeleteObject(ctx context.Context, key string) error {
	if err := s.require(); err != nil {
		return err
	}
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.bucket, Key: &key})
	return err
}

func wrapNotFound(err error) error {
	var re *smithyhttp.ResponseError
	if errors.As(err, &re) && re.HTTPStatusCode() == 404 {
		return model.ErrStorageNotFound
	}
	return err
}
