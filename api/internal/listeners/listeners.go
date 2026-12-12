// Package listeners holds commsgun's own listeners, which serve starts after migrations beside the kit's.
package listeners

import (
	"net/http"

	"github.com/davcs86/homelab-tenant-kit/go/app"

	"github.com/davcs86/commsgun/api/internal/service"
)

// List returns the listeners serve starts: their names and ports must equal tenantkit.yaml's listeners, or serve
// refuses to start. Each sets Handler (HTTP) or Serve (any other protocol), not both.
func List(svc *service.Service, d app.Deps) ([]app.Listener, error) {
	return []app.Listener{
		{Name: "enqueue", Port: 9200, Handler: http.NotFoundHandler()},
		{Name: "smtp", Port: 9203, Handler: http.NotFoundHandler()},
	}, nil
}
