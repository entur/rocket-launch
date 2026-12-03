// Package gcp provides clients for Google Cloud Platform services.
package gcp

import (
	"context"
	"fmt"
	"io"
	"sync"

	"cloud.google.com/go/storage"
	"github.com/entur/go-logging"
)

// BucketReader reads objects from a GCS bucket with an in-memory cache.
type BucketReader struct {
	bucketName string
	client     *storage.Client
	cache      map[string]string
	mu         sync.RWMutex
}

// NewBucketReader creates a new BucketReader for the given bucket.
// Returns an error if the GCS client cannot be created.
func NewBucketReader(ctx context.Context, bucketName string) (*BucketReader, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating storage client: %w", err)
	}
	return &BucketReader{
		bucketName: bucketName,
		client:     client,
		cache:      make(map[string]string),
	}, nil
}

// GetObject returns the content of a blob, using cache if available.
func (br *BucketReader) GetObject(ctx context.Context, blobName string) (string, error) {
	br.mu.RLock()
	if cached, ok := br.cache[blobName]; ok {
		br.mu.RUnlock()
		return cached, nil
	}
	br.mu.RUnlock()

	content, err := br.downloadObject(ctx, blobName)
	if err != nil {
		return "", err
	}

	br.mu.Lock()
	br.cache[blobName] = content
	br.mu.Unlock()

	return content, nil
}

func (br *BucketReader) downloadObject(ctx context.Context, blobName string) (string, error) {
	logging.Info().Str("blob", blobName).Str("bucket", br.bucketName).Msg("downloading object from bucket")

	reader, err := br.client.Bucket(br.bucketName).Object(blobName).NewReader(ctx)
	if err != nil {
		return "", fmt.Errorf("opening object %s: %w", blobName, err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("reading object %s: %w", blobName, err)
	}

	return string(data), nil
}

// Close releases resources held by the BucketReader.
func (br *BucketReader) Close() error {
	return br.client.Close()
}
