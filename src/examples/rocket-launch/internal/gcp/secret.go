package gcp

import (
	"context"
	"fmt"
	"hash/crc32"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	secretmanagerpb "cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"github.com/entur/go-logging"
)

// SecretCRCError is returned when the CRC32C checksum of a secret payload
// does not match the expected value.
type SecretCRCError struct {
	SecretName string
}

func (e *SecretCRCError) Error() string {
	return fmt.Sprintf("CRC32C check failed for secret %s", e.SecretName)
}

// SecretManager provides access to GCP Secret Manager with CRC32C verification.
type SecretManager struct {
	client    *secretmanager.Client
	projectID string
}

// NewSecretManager creates a new SecretManager client.
func NewSecretManager(ctx context.Context, projectID string) (*SecretManager, error) {
	client, err := secretmanager.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating secret manager client: %w", err)
	}
	return &SecretManager{
		client:    client,
		projectID: projectID,
	}, nil
}

// GetSecret retrieves a secret by name from GCP Secret Manager.
// It verifies the CRC32C checksum of the payload before returning.
func (sm *SecretManager) GetSecret(ctx context.Context, secretName string) (string, error) {
	name := fmt.Sprintf("projects/%s/secrets/%s/versions/latest", sm.projectID, secretName)

	resp, err := sm.client.AccessSecretVersion(ctx, &secretmanagerpb.AccessSecretVersionRequest{
		Name: name,
	})
	if err != nil {
		return "", fmt.Errorf("accessing secret %s: %w", secretName, err)
	}

	// Verify CRC32C checksum to ensure data integrity.
	// CRC32C verification is required per Entur security standards.
	if resp.Payload.DataCrc32C == nil {
		return "", fmt.Errorf("CRC32C checksum missing for secret %s, cannot verify integrity", secretName)
	}
	crc32c := crc32.MakeTable(crc32.Castagnoli)
	checksum := int64(crc32.Checksum(resp.Payload.Data, crc32c))
	if checksum != *resp.Payload.DataCrc32C {
		return "", &SecretCRCError{SecretName: secretName}
	}

	return string(resp.Payload.Data), nil
}

// GetSecretOrDefault retrieves a secret, returning a default value on failure.
func (sm *SecretManager) GetSecretOrDefault(ctx context.Context, secretName, defaultValue string) string {
	secret, err := sm.GetSecret(ctx, secretName)
	if err != nil {
		logging.Error().Err(err).Str("secret", secretName).Msg("failed to access secret, using default")
		return defaultValue
	}
	return secret
}

// Close releases resources held by the SecretManager.
func (sm *SecretManager) Close() error {
	return sm.client.Close()
}
