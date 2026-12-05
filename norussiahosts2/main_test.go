package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestValidateKeys(t *testing.T) {
	codes := []string{"anthropic", "discord"}
	got, err := validateKeys([]string{"geosite:DISCORD", "claude", "discord"}, codes)
	if err != nil || !reflect.DeepEqual(got, []string{"discord", "anthropic"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	got, err = validateKeys([]string{"*"}, codes)
	if err != nil || !reflect.DeepEqual(got, codes) {
		t.Fatalf("wildcard: %v, %v", got, err)
	}
	got, err = validateKeys([]string{"discord", "geosite:HUIEBANIY", "missing"}, codes)
	if got != nil || err == nil || !strings.Contains(err.Error(), "geosite:HUIEBANIY") || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("invalid keys: %v, %v", got, err)
	}
}

func TestAddDomains(t *testing.T) {
	set := map[string]bool{"example.com": true}
	if err := addDomains(set, []string{"EXAMPLE.COM.", "api.example.com", "new.org", "new.org"}); err != nil {
		t.Fatal(err)
	}
	if len(set) != 3 || !set["new.org"] || !set["api.example.com"] {
		t.Fatalf("unexpected domains: %v", set)
	}
	for _, invalid := range []string{"", "https://example.com", "*.example.com", "bad..com", "-bad.com"} {
		if err := addDomains(set, []string{invalid}); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}
