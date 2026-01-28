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
	trimmed := strings.TrimSpace(uri)
	if !strings.HasPrefix(trimmed, "s3://") {
		return "", fmt.Errorf("unsupported transcript uri: %s", uri)
	}
	rest := strings.TrimPrefix(trimmed, "s3://")
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid transcript s3 uri: %s", uri)
	}
	key := parts[1]

	rc, err := s3.DownloadFile(ctx, key)
	if err != nil {
		return "", err
	}
	defer rc.Close()

	const maxBytes = 5 << 20 // 5MB
	b, err := io.ReadAll(io.LimitReader(rc, maxBytes+1))
	if err != nil {
		return "", err
	}
	if len(b) > maxBytes {
		return "", fmt.Errorf("transcript too large")
	}
	return string(b), nil
}

