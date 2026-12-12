package listeners

import (
	"testing"

	"github.com/davcs86/homelab-tenant-kit/go/app"
)

// TestListIsEnqueueAndSMTP holds List to tenantkit.yaml's listeners: enqueue on 9200 and smtp on 9203, nothing else.
func TestListIsEnqueueAndSMTP(t *testing.T) {
	ls, err := List(nil, app.Deps{})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"enqueue": 9200, "smtp": 9203}
	if len(ls) != len(want) {
		t.Fatalf("List returned %d listeners, want %d", len(ls), len(want))
	}
	for _, l := range ls {
		if port, ok := want[l.Name]; !ok || l.Port != port {
			t.Errorf("listener %q on %d; want exactly %v", l.Name, l.Port, want)
		}
		delete(want, l.Name)
	}
}
