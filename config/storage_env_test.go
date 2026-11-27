package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStorageSettingsAreReadFromRustFSVariables(t *testing.T) {
	previous := Cfg
	t.Cleanup(func() { Cfg = previous })

	// The shipped example, with the values it leaves empty filled in.
	example, err := os.ReadFile("../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	filled := string(example) + "\n" +
		"JWT_SECRET=0123456789-0123456789-0123456789\n" +
		"ENCRYPT_KEY=0123456789-01234\n" +
		"SMTP_HOST=h\nSMTP_USER=u\nSMTP_PASS=p\n" +
		"RUSTFS_ACCESS_KEY=access\nRUSTFS_SECRET_KEY=secret\n"
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(filled), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := LoadConfig(path); err != nil {
		t.Fatalf("load config: %v", err)
	}

	got := []string{Cfg.MinioEndpoint, Cfg.MinioAccess, Cfg.MinioSecret, Cfg.MinioBucket, Cfg.MinioPublicURL}
	want := []string{"localhost:9000", "access", "secret", "hcmosi", "http://localhost:9000"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("settings = %q, want %q", got, want)
		}
	}
}
