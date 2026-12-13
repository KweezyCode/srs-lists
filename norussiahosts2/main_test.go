package main

import (
	"bytes"
	"encoding/json"
	"github.com/sagernet/sing-box/common/srs"
	"github.com/sagernet/sing-box/option"
	"os"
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

func TestThroneKeys(t *testing.T) {
	got, err := validateKeys([]string{"geosite-discord", "geosite:CLAUDE", "discord"}, []string{"anthropic", "discord"})
	if err != nil || !reflect.DeepEqual(got, []string{"discord", "anthropic"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := validateKeys([]string{"geoip-ru"}, []string{"ru"}); err == nil {
		t.Fatal("accepted GeoIP")
	}
}

func TestParseCatalog(t *testing.T) {
	catalog, err := parseCatalog([]byte(`{{"geoip-ru", "ip.srs"}, {"geosite-ru", "ru.srs"}, {"geosite-openai", "openai.srs"}}`))
	if err != nil || len(catalog) != 2 || catalog["ru"] != "ru.srs" {
		t.Fatalf("got %v, %v", catalog, err)
	}
	if _, err := parseCatalog([]byte("invalid")); err == nil {
		t.Fatal("accepted invalid catalog")
	}
}

func TestBuildThroneWithBase(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	oldArgs := os.Args
	os.Args = []string{"generator"}
	defer func() { os.Args = oldArgs }()
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	upstream := option.PlainRuleSet{Rules: []option.HeadlessRule{{Type: "default", DefaultOptions: option.DefaultHeadlessRule{
		Domain: []string{"exact.example"}, DomainSuffix: []string{"suffix.example"},
		DomainKeyword: []string{"keyword"}, DomainRegex: []string{`^regex\.`},
	}}}}
	var binary bytes.Buffer
	if err := srs.Write(&binary, upstream, 2); err != nil {
		t.Fatal(err)
	}
	write("site.srs", binary.Bytes())
	write("catalog.h", []byte(`{{"geosite-anthropic", "site.srs"}}`))
	write("base.json", []byte(`{"version":2,"rules":[{"domain":["base.example","exact.example"]}]}`))
	write("config.json", []byte(`{"keys":["claude"],"no_russia_hosts_url":"base.json","rule_set_catalog_url":"catalog.h","domain":["custom.example"],"domain_suffix":["custom-suffix.example"]}`))
	if err := run(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("no-russia-hosts-upd.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Rules []map[string][]string `json:"rules"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	rules := doc.Rules[0]
	if !reflect.DeepEqual(rules["domain"], []string{"base.example", "custom.example", "exact.example"}) {
		t.Fatalf("lost base or exact domains: %v", rules)
	}
	for _, field := range []string{"domain_suffix", "domain_keyword", "domain_regex"} {
		if len(rules[field]) == 0 {
			t.Fatalf("lost %s", field)
		}
	}
	data, err = os.ReadFile("no-russia-hosts-upd.srs")
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := decodeGeosite(data)
	if err != nil || !reflect.DeepEqual(decoded, doc.Rules) {
		t.Fatalf("JSON/SRS mismatch: %v, %v", decoded, err)
	}
	// An unavailable category must fail without falling back to another source.
	write("config.json", []byte(`{"keys":["missing"],"no_russia_hosts_url":"base.json","rule_set_catalog_url":"catalog.h"}`))
	if err := run(); err == nil {
		t.Fatal("accepted missing category")
	}
}

func TestRejectNonDomainRules(t *testing.T) {
	for _, rule := range []option.DefaultHeadlessRule{
		{IPCIDR: []string{"192.0.2.0/24"}},
		{Domain: []string{"example.com"}, Invert: true},
		{Domain: []string{"example.com"}, Port: []uint16{443}},
	} {
		var binary bytes.Buffer
		if err := srs.Write(&binary, option.PlainRuleSet{Rules: []option.HeadlessRule{{Type: "default", DefaultOptions: rule}}}, 2); err != nil {
			t.Fatal(err)
		}
		if _, err := decodeGeosite(binary.Bytes()); err == nil {
			t.Fatalf("accepted non-domain rule: %+v", rule)
		}
	}
}
