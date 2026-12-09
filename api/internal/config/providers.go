package config

import (
	"fmt"
	"net/http"

	"github.com/davcs86/commsgun/api/internal/model"
	"github.com/davcs86/commsgun/api/internal/provider"
)

// ProviderType is one kind of provider: the channels it serves, its credential check and its constructor.
type ProviderType struct {
	Name     string
	Channels []model.Channel
	Check    func(c *Config, path string) error
	New      func(c *Config, hc *http.Client) provider.Provider
}

var providerTypes = []ProviderType{
	{
		Name:     "resend",
		Channels: []model.Channel{model.ChannelEmail},
		Check: func(c *Config, path string) error {
			if c.ResendAPIKey == "" {
				return fmt.Errorf("RESEND_API_KEY: required when %s.name is %q", path, "resend")
			}
			return nil
		},
		New: func(c *Config, hc *http.Client) provider.Provider { return provider.NewResend(c.ResendAPIKey, hc, "") },
	},
	{
		Name:     "fake",
		Channels: model.Channels(),
		Check: func(c *Config, path string) error {
			if !c.AllowFake {
				return fmt.Errorf("COMMSGUN_ALLOW_FAKE: must be 1 when %s.name is %q", path, "fake")
			}
			return nil
		},
		New: func(*Config, *http.Client) provider.Provider { return provider.NewFake() },
	},
}

func LookupProviderType(name string) (ProviderType, bool) {
	for _, t := range providerTypes {
		if t.Name == name {
			return t, true
		}
	}
	return ProviderType{}, false
}
