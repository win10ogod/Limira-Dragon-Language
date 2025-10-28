package storage

import (
	"context"
	"os"
	"testing"
)

func TestStoreUserLifecycle(t *testing.T) {
	t.Parallel()

	path := t.TempDir() + "/test.db"
	store, err := Open(path)
	if err != nil {
		t.Fatalf("failed to open store: %v", err)
	}
	t.Cleanup(func() {
		store.Close()
		os.Remove(path)
	})

	ctx := context.Background()

	user, err := store.CreateUser(ctx, "Alice", []byte("identity"))
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	loaded, err := store.GetUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}

	if string(loaded.IdentityKey) != "identity" {
		t.Fatalf("unexpected identity: %s", string(loaded.IdentityKey))
	}

	if _, err := store.GetUser(ctx, user.ID); err != nil {
		t.Fatalf("second lookup failed: %v", err)
	}
}
