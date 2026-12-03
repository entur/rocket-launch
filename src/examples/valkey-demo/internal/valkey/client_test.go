package valkey

import "testing"

func TestNormalizeServiceAccount(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty", "", ""},
		{"whitespace", "   ", ""},
		{"plain email", "svc@proj.iam.gserviceaccount.com", "svc@proj.iam.gserviceaccount.com"},
		{"padded email", "  svc@proj.iam.gserviceaccount.com  ", "svc@proj.iam.gserviceaccount.com"},
		{
			"full principal",
			"projects/-/serviceAccounts/svc@proj.iam.gserviceaccount.com",
			"svc@proj.iam.gserviceaccount.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeServiceAccount(tt.input); got != tt.want {
				t.Errorf("normalizeServiceAccount(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestBuildTLSConfig(t *testing.T) {
	t.Run("empty PEM returns nil config", func(t *testing.T) {
		cfg, err := buildTLSConfig("")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg != nil {
			t.Errorf("expected nil config for empty PEM, got %#v", cfg)
		}
	})

	t.Run("invalid PEM returns error", func(t *testing.T) {
		_, err := buildTLSConfig("not a certificate")
		if err == nil {
			t.Fatal("expected error for invalid PEM, got nil")
		}
	})
}
