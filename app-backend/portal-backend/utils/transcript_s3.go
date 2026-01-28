package utils

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/apadlab/portal-backend/pkg/s3"
)

func PersistTranscriptToS3(ctx context.Context, workspaceID string, inviteID string, roomName string, transcriptText string) (string, error) {
	ts := time.Now().UTC().Format("20060102T150405Z")
	key := fmt.Sprintf("workspaces/%s/invites/%s/transcripts/%s-%s.txt", workspaceID, inviteID, roomName, ts)

	dir := filepath.Join(os.TempDir(), "apad-portal", "transcripts", workspaceID, inviteID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	localPath := filepath.Join(dir, fmt.Sprintf("%s-%s.txt", roomName, ts))
	if err := os.WriteFile(localPath, []byte(transcriptText), 0o600); err != nil {
		return "", err
	}

	f, err := os.Open(localPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if err := s3.UploadFile(ctx, key, f, "text/plain; charset=utf-8"); err != nil {
		return "", err
	}

	_ = os.Remove(localPath)
	return fmt.Sprintf("s3://%s/%s", s3.GetBucketName(), key), nil
}

func DownloadTranscriptTextFromS3(ctx context.Context, uri string) (string, error) {
	_, key, err := ParseS3URI(uri)
	if err != nil {
		return "", err
	}
	b, err := DownloadS3Object(ctx, key, 5<<20)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func ParseS3URI(uri string) (bucket string, key string, err error) {
	trimmed := strings.TrimSpace(uri)
	if !strings.HasPrefix(trimmed, "s3://") {
		return "", "", fmt.Errorf("unsupported s3 uri: %s", uri)
	}
	rest := strings.TrimPrefix(trimmed, "s3://")
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return "", "", fmt.Errorf("invalid s3 uri: %s", uri)
	}
	return parts[0], parts[1], nil
}

func DownloadS3Object(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	rc, err := s3.DownloadFile(ctx, key)
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	limit := maxBytes
	if limit <= 0 {
		limit = 5 << 20
	}
	b, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("s3 object too large")
	}
	return b, nil
}

func DeleteS3ObjectFromURI(ctx context.Context, uri string) error {
	bucket, key, err := ParseS3URI(uri)
	if err != nil {
		return err
	}
	// Prevent accidental deletion in a different bucket than configured.
	if bucket != "" && s3.GetBucketName() != "" && bucket != s3.GetBucketName() {
		return fmt.Errorf("bucket mismatch: %s", bucket)
	}
	return s3.DeleteFile(ctx, key)
}
