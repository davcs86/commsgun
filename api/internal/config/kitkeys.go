package config

import (
	"context"

	"github.com/davcs86/homelab-tenant-kit/go/acl"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
)

// KitKeys is serve's KeyAuth: keys.Authenticate (constant time, the same for an unknown name), then authz.Allow for
// the class's permission (roles.yaml's service_classes).
func KitKeys(keys *rpc.ServiceKeys, authz acl.Authorizer) KeyAuth {
	return func(app, key, permission string) bool {
		p, ok := keys.Authenticate(app, key)
		if !ok {
			return false
		}
		allowed, err := authz.Allow(context.Background(), p, permission, "", "")
		return err == nil && allowed
	}
}
