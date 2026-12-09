package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestEnumerations(t *testing.T) {
	if got := fmt.Sprint(Channels()); got != "[email sms]" {
		t.Fatalf("Channels %s", got)
	}
	if got := fmt.Sprint(States()); got != "[queued sending sent delivered bounced complained failed expired]" {
		t.Fatalf("States %s", got)
	}
	for _, c := range Channels() {
		if !c.Valid() {
			t.Errorf("%s invalid", c)
		}
	}
	for _, s := range States() {
		if !s.Valid() {
			t.Errorf("%s invalid", s)
		}
	}
	for _, c := range []Channel{"", "Email", "push"} {
		if c.Valid() {
			t.Errorf("%q valid", c)
		}
	}
	for _, s := range []State{"", "Queued", "held"} {
		if s.Valid() {
			t.Errorf("%q valid", s)
		}
	}
}

func TestMessageJSON(t *testing.T) {
	m := Message{ID: "m1", CreatedAt: time.Date(2026, 11, 13, 1, 2, 3, 0, time.UTC)}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, frag := range []string{`"created_at":"2026-11-13T01:02:03Z"`, `"sent_at":null`, `"error_type":null`} {
		if !strings.Contains(s, frag) {
			t.Errorf("%s missing %s", s, frag)
		}
	}
}

func TestEnumerationsAreCopies(t *testing.T) {
	c, s := Channels(), States()
	c[0], s[0] = "x", "x"
	if Channels()[0] != ChannelEmail || States()[0] != StateQueued || !ChannelEmail.Valid() || !StateQueued.Valid() {
		t.Fatal("a caller's write reached the shared enumeration")
	}
}
