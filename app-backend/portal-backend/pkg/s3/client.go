package s3

import (
	"context"
	"errors"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/apadlab/portal-backend/pkg/log4v"
)

var (
	client     *s3.Client
	bucketName string
	region     string
	presignURL string
	pathStyle  bool
)

// Init initializes the S3 client using environment variables.
// Required environment variables:
//   - AWS_REGION or AWS_DEFAULT_REGION: AWS region (e.g., "us-east-1")
//   - AWS_S3_BUCKET or S3_BUCKET: S3 bucket name
//   - AWS_ACCESS_KEY_ID: AWS access key (optional if using IAM role)
//   - AWS_SECRET_ACCESS_KEY: AWS secret key (optional if using IAM role)
//
// Optional environment variables (for MinIO/local S3):
//   - AWS_ENDPOINT_URL: Custom endpoint URL (e.g., "http://localhost:9000")
//   - AWS_S3_FORCE_PATH_STYLE: Enable path-style addressing (set to "true" for MinIO)
//   - AWS_S3_PRESIGNED_URL: Public endpoint for presigned URLs (e.g., "https://storage.example.com")
func Init() error {
	// Support both AWS_REGION and AWS_DEFAULT_REGION
	region = os.Getenv("AWS_REGION")
	if region == "" {
		region = os.Getenv("AWS_DEFAULT_REGION")
	}

	// Support both AWS_S3_BUCKET and S3_BUCKET
	bucketName = os.Getenv("AWS_S3_BUCKET")
	if bucketName == "" {
		bucketName = os.Getenv("S3_BUCKET")
	}

	var missing []string
	if region == "" {
		missing = append(missing, "AWS_REGION or AWS_DEFAULT_REGION")
	}
	if bucketName == "" {
		missing = append(missing, "AWS_S3_BUCKET or S3_BUCKET")
	}

	if len(missing) > 0 {
		log4v.WithField("missing_vars", strings.Join(missing, ", ")).Fatal("S3 initialization failed: missing required environment variables")
	}

	// Check for custom endpoint (MinIO support)
	endpointURL := os.Getenv("AWS_ENDPOINT_URL")
	forcePathStyle := os.Getenv("AWS_S3_FORCE_PATH_STYLE")
	if forcePathStyle != "" {
		var err error
		pathStyle, err = strconv.ParseBool(forcePathStyle)
		if err != nil {
			log4v.WithError(err).WithField("value", forcePathStyle).Warn("Invalid AWS_S3_FORCE_PATH_STYLE value, defaulting to false")
			pathStyle = false
		}
	}
	presignURL = strings.TrimSpace(os.Getenv("AWS_S3_PRESIGNED_URL"))

	// Load AWS config
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion(region),
	)
	if err != nil {
		log4v.WithError(err).Error("Failed to load AWS config")
		return err
	}

	// Configure S3 client options
	s3Options := []func(*s3.Options){}

	// Configure custom endpoint if provided (MinIO support)
	if endpointURL != "" {
		_, err := url.Parse(endpointURL)
		if err != nil {
			log4v.WithError(err).WithField("endpoint", endpointURL).Error("Failed to parse AWS_ENDPOINT_URL")
			return err
		}

		s3Options = append(s3Options, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(endpointURL)
			o.UsePathStyle = pathStyle
		})

		log4v.WithField("endpoint", endpointURL).WithField("path_style", pathStyle).Info("Using custom S3 endpoint (MinIO/local S3)")
	} else if pathStyle {
		// Only set path-style if no custom endpoint (for AWS S3 with path-style)
		s3Options = append(s3Options, func(o *s3.Options) {
			o.UsePathStyle = true
		})
		log4v.Info("Path-style addressing enabled for S3")
	}

	client = s3.NewFromConfig(cfg, s3Options...)

	// Verify connection by checking if bucket exists
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucketName),
	})
	if err != nil {
		log4v.WithError(err).WithField("bucket", bucketName).Error("Failed to verify S3 bucket access")
		return err
	}

	log4v.Info("S3 client initialized successfully")
	return nil
}

// GetClient returns the S3 client instance.
func GetClient() *s3.Client {
	return client
}

// GetBucketName returns the configured bucket name.
func GetBucketName() string {
	return bucketName
}

// GetRegion returns the configured AWS region.
func GetRegion() string {
	return region
}

// UploadFile uploads a file to S3.
func UploadFile(ctx context.Context, key string, body io.Reader, contentType string) error {
	if client == nil {
		return errors.New("S3 client not initialized")
	}

	input := &s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	}

	_, err := client.PutObject(ctx, input)
	if err != nil {
		log4v.WithError(err).WithField("key", key).Error("Failed to upload file to S3")
		return err
	}

	log4v.WithField("key", key).Info("File uploaded to S3 successfully")
	return nil
}

// DownloadFile downloads a file from S3.
func DownloadFile(ctx context.Context, key string) (io.ReadCloser, error) {
	if client == nil {
		return nil, errors.New("S3 client not initialized")
	}

	input := &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(key),
	}

	result, err := client.GetObject(ctx, input)
	if err != nil {
		log4v.WithError(err).WithField("key", key).Error("Failed to download file from S3")
		return nil, err
	}

	return result.Body, nil
}

// DeleteFile deletes a file from S3.
func DeleteFile(ctx context.Context, key string) error {
	if client == nil {
		return errors.New("S3 client not initialized")
	}

	input := &s3.DeleteObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(key),
	}

	_, err := client.DeleteObject(ctx, input)
	if err != nil {
		log4v.WithError(err).WithField("key", key).Error("Failed to delete file from S3")
		return err
	}

	log4v.WithField("key", key).Info("File deleted from S3 successfully")
	return nil
}

// DeleteFiles deletes multiple files from S3.
func DeleteFiles(ctx context.Context, keys []string) error {
	if client == nil {
		return errors.New("S3 client not initialized")
	}

	if len(keys) == 0 {
		return nil
	}

	objects := make([]types.ObjectIdentifier, len(keys))
	for i, key := range keys {
		objects[i] = types.ObjectIdentifier{
			Key: aws.String(key),
		}
	}

	input := &s3.DeleteObjectsInput{
		Bucket: aws.String(bucketName),
		Delete: &types.Delete{
			Objects: objects,
			Quiet:   aws.Bool(true),
		},
	}

	_, err := client.DeleteObjects(ctx, input)
	if err != nil {
		log4v.WithError(err).WithField("count", len(keys)).Error("Failed to delete files from S3")
		return err
	}

	log4v.WithField("count", len(keys)).Info("Files deleted from S3 successfully")
	return nil
}

// FileExists checks if a file exists in S3.
func FileExists(ctx context.Context, key string) (bool, error) {
	if client == nil {
		return false, errors.New("S3 client not initialized")
	}

	input := &s3.HeadObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(key),
	}

	_, err := client.HeadObject(ctx, input)
	if err != nil {
		// Check if it's a "not found" error
		if strings.Contains(err.Error(), "NotFound") || strings.Contains(err.Error(), "NoSuchKey") {
			return false, nil
		}
		log4v.WithError(err).WithField("key", key).Error("Failed to check file existence in S3")
		return false, err
	}

	return true, nil
}

// GeneratePresignedURL generates a presigned URL for temporary access to an S3 object.
func GeneratePresignedURL(ctx context.Context, key string, duration time.Duration) (string, error) {
	if client == nil {
		return "", errors.New("S3 client not initialized")
	}

	presignClient := s3.NewPresignClient(client, func(o *s3.PresignOptions) {
		if presignURL == "" {
			return
		}
		if _, err := url.Parse(presignURL); err != nil {
			log4v.WithError(err).WithField("endpoint", presignURL).Warn("Invalid AWS_S3_PRESIGNED_URL; falling back to client endpoint")
			return
		}
		o.ClientOptions = append(o.ClientOptions, func(opts *s3.Options) {
			opts.BaseEndpoint = aws.String(presignURL)
			opts.UsePathStyle = pathStyle
		})
	})

	request, err := presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = duration
	})
	if err != nil {
		log4v.WithError(err).WithField("key", key).Error("Failed to generate presigned URL")
		return "", err
	}

	return request.URL, nil
}

// ListFiles lists files in S3 with the given prefix.
func ListFiles(ctx context.Context, prefix string, maxKeys int32) ([]string, error) {
	if client == nil {
		return nil, errors.New("S3 client not initialized")
	}

	input := &s3.ListObjectsV2Input{
		Bucket:  aws.String(bucketName),
		Prefix:  aws.String(prefix),
		MaxKeys: aws.Int32(maxKeys),
	}

	result, err := client.ListObjectsV2(ctx, input)
	if err != nil {
		log4v.WithError(err).WithField("prefix", prefix).Error("Failed to list files in S3")
		return nil, err
	}

	keys := make([]string, 0, len(result.Contents))
	for _, obj := range result.Contents {
		if obj.Key != nil {
			keys = append(keys, *obj.Key)
		}
	}

	return keys, nil
}

// CopyFile copies a file within S3.
func CopyFile(ctx context.Context, sourceKey, destKey string) error {
	if client == nil {
		return errors.New("S3 client not initialized")
	}

	source := bucketName + "/" + sourceKey
	input := &s3.CopyObjectInput{
		Bucket:     aws.String(bucketName),
		CopySource: aws.String(source),
		Key:        aws.String(destKey),
	}

	_, err := client.CopyObject(ctx, input)
	if err != nil {
		log4v.WithError(err).
			WithField("source", sourceKey).
			WithField("dest", destKey).
			Error("Failed to copy file in S3")
		return err
	}

	log4v.WithField("source", sourceKey).WithField("dest", destKey).Info("File copied in S3 successfully")
	return nil
}
