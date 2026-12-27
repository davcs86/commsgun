package provider

import (
	"net/http"
	"slices"

	"github.com/davcs86/commsgun/api/internal/model"
)

// Region is where Mailgun keeps a domain; it decides the API's address.
const (
	RegionUS = "us"
	RegionEU = "eu"
)

// Spec is what tells one provider of a type from another.
type Spec struct{ Type, Domain, Region, Credential string }

// Type is one kind of provider: the channels it serves, what its Spec needs and its constructor. TestOnly types exist
// only under COMMSGUN_ALLOW_FAKE.
type Type struct {
	Name, Label      string
	Channels         []model.Channel
	Credential       bool
	Domain, TestOnly bool
	New              func(s Spec, hc *http.Client) Provider
}

var types = []Type{
	{Name: "resend", Label: "Resend", Channels: []model.Channel{model.ChannelEmail}, Credential: true,
		New: func(s Spec, hc *http.Client) Provider { return NewResend(s.Credential, hc, "") }},
	{Name: "mailgun", Label: "Mailgun", Channels: []model.Channel{model.ChannelEmail}, Credential: true, Domain: true,
		New: func(s Spec, hc *http.Client) Provider {
			return NewMailgun(s.Credential, s.Domain, hc, mailgunURL(s.Region))
		}},
	{Name: "fake", Label: "Fake", Channels: model.Channels(), TestOnly: true,
		New: func(Spec, *http.Client) Provider { return NewFake() }},
}

// Types returns a copy of every type, in the order the dashboard offers them.
func Types() []Type { return slices.Clone(types) }

// LookupType finds a type that serves ch.
func LookupType(name string, ch model.Channel) (Type, bool) {
	for _, t := range types {
		if t.Name == name && slices.Contains(t.Channels, ch) {
			return t, true
		}
	}
	return Type{}, false
}
