package keys

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func TestManagerGenerateAndLoad(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	mgr := NewManager(dir)

	profile, err := mgr.Generate("secret-pass")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	if profile.ID == (uuid.UUID{}) {
		t.Fatal("expected profile ID to be set")
	}

	loaded, err := mgr.Load("secret-pass")
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	if loaded.ID != profile.ID {
		t.Fatalf("unexpected profile id: %s", loaded.ID)
	}

	backupPath := filepath.Join(dir, "backup.json")
	if err := mgr.Export(backupPath); err != nil {
		t.Fatalf("export: %v", err)
	}

	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("backup missing: %v", err)
	}

	if _, err := mgr.ExportString(); err != nil {
		t.Fatalf("export string: %v", err)
	}
}
