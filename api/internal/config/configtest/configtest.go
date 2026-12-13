// Package configtest gives a test's config serve's KeyAuth over real SERVICE_KEYS.
package configtest

import (
	"encoding/json"

	"github.com/davcs86/homelab-tenant-kit/go/acl"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"

	aclfiles "github.com/davcs86/commsgun/api/acl"
	"github.com/davcs86/commsgun/api/internal/config"
)

// ServiceKeys parses SERVICE_KEYS giving each app in keys its key, class smtp for an smtp_submission app and app
// otherwise, against commsgun's roles.yaml.
func ServiceKeys(c *config.Config, keys map[string]string) (*rpc.ServiceKeys, acl.RoleSet, error) {
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		return nil, acl.RoleSet{}, err
	}
	raw := map[string]map[string]string{}
	for id, key := range keys {
		class := "app"
		if c.Apps[id].SMTPSubmission {
			class = "smtp"
		}
		raw[id] = map[string]string{"key": key, "class": class}
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return nil, acl.RoleSet{}, err
	}
	sk, err := rpc.ParseServiceKeys(string(b), roles)
	return sk, roles, err
}

// UseKeys is ServiceKeys, then c.UseKeys with serve's KeyAuth; it panics on a key the kit refuses.
func UseKeys(c *config.Config, keys map[string]string) *config.Config {
	sk, roles, err := ServiceKeys(c, keys)
	if err != nil {
		panic(err)
	}
	c.UseKeys(config.KitKeys(sk, acl.NewAuthorizer(nil, roles)))
	return c
}
