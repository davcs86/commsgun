// Package storetest opens the migrated database commsgun's store runs on, for tests. It does not import the store, so
// the store's own tests can use it.
package storetest

import (
	"context"
	"testing"

	"github.com/davcs86/homelab-tenant-kit/go/acl"
	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	aclfiles "github.com/davcs86/commsgun/api/acl"
	"github.com/davcs86/commsgun/api/internal/store/migrations"
)

// DB opens and migrates the kit's sqlite store under a temp dir, as serve does, and closes it with the test.
func DB(t testing.TB) *kitstore.DB {
	t.Helper()
	return DBAt(t, t.TempDir())
}

// DBAt is DB under dir.
func DBAt(t testing.TB, dir string) *kitstore.DB {
	t.Helper()
	ctx := context.Background()
	db, err := kitstore.Open(ctx, kitstore.Config{Driver: "sqlite", DataDir: dir, Name: "commsgun", SecureDelete: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := migrations.Run(ctx, db, roles); err != nil {
		t.Fatal(err)
	}
	return db
}
