package store

import kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

// New is the store over the kit's database, which serve opens and migrates (migrations/0001_commsgun.sql): its writer
// and its read-only pool. Close leaves them to the kit.
func New(db *kitstore.DB) *Store { return &Store{w: db.Writer(), r: db.Reader(), borrowed: true} }
