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
