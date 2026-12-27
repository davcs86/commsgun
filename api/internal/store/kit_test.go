package store_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/davcs86/commsgun/api/internal/store"
	"github.com/davcs86/commsgun/api/internal/store/storetest"
)

// tenantSchema is the DDL sqlite keeps for commsgun's five tables and their indexes.
func tenantSchema(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	rows, err := db.Query(`SELECT name, sql FROM sqlite_master WHERE sql IS NOT NULL AND tbl_name IN
		('requests', 'messages', 'attempts', 'rate_counters', 'provider_pauses') ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var name, ddl string
		if err := rows.Scan(&name, &ddl); err != nil {
			t.Fatal(err)
		}
		out[name] = ddl
	}
	return out
}

// addedColumns are the nullable columns 0002 adds to schema version 2's tables; the importer leaves them null.
var addedColumns = map[string]string{"messages": "pinned_until INTEGER", "attempts": "provider TEXT"}

// TestKitMigrationEqualsLegacySchema: the migrations keep schema version 2's tables and indexes verbatim but for
// addedColumns, so the importer can copy every row as it is.
func TestKitMigrationEqualsLegacySchema(t *testing.T) {
	legacy, err := sql.Open("sqlite", "file:"+t.TempDir()+"/legacy.db")
	if err != nil {
		t.Fatal(err)
	}
	defer legacy.Close()
	if _, err := legacy.Exec(store.LegacySchema()); err != nil {
		t.Fatal(err)
	}
	want := tenantSchema(t, legacy)
	got := tenantSchema(t, storetest.DB(t).Writer())
	if len(want) != 8 {
		t.Fatalf("legacy schema has %d tables and indexes, want 8 (5 tables, 3 indexes)", len(want))
	}
	for name, ddl := range want {
		if add := addedColumns[name]; add != "" {
			if !strings.Contains(got[name], add) {
				t.Errorf("%s lacks %s", name, add)
			}
			got[name] = strings.Replace(got[name], add+", ", "", 1)
			got[name] = strings.Replace(got[name], ", "+add, "", 1)
		}
		if got[name] != ddl {
			t.Errorf("%s differs:\n kit: %s\nwant: %s", name, oneLine(got[name]), oneLine(ddl))
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("%s is in the kit migration, not in schema version 2", name)
		}
	}
}

// TestNewServesTheKitStore: the store over the kit's database answers, and Close leaves the kit's pools open.
func TestNewServesTheKitStore(t *testing.T) {
	db := storetest.DB(t)
	st := store.New(db)
	if err := st.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.Writer().Ping(); err != nil {
		t.Fatalf("Close closed the kit's writer: %v", err)
	}
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
