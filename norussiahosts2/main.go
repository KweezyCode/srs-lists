package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/idna"

	"github.com/sagernet/sing-box/common/srs"
	"github.com/sagernet/sing-box/option"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 1 {
		return fmt.Errorf("command-line arguments are not supported; use config.json")
	}
	const output = "no-russia-hosts-upd.json"
	cfg, err := readConfig("config.json")
	if err != nil {
		return err
	}
	if len(cfg.Keys) == 0 {
		return fmt.Errorf("keys must not be empty")
	}
	for _, key := range cfg.Keys {
		if strings.TrimSpace(key) == "" {
			return fmt.Errorf("keys must not contain empty entries")
		}
	}
	catalogData, err := loadSource(cfg.RuleSetCatalogURL)
	if err != nil {
		return fmt.Errorf("Throne catalog: %w", err)
	}
	catalog, err := parseCatalog(catalogData)
	if err != nil {
		return err
	}
	codes := make([]string, 0, len(catalog))
	for key := range catalog {
		codes = append(codes, key)
	}
	sort.Strings(codes)
	selected, err := validateKeys(cfg.Keys, codes)
	if err != nil {
		return err
	}
	data, err := loadSource(cfg.NoRussiaHostsURL)
	if err != nil {
		return err
	}
	var doc struct {
		Version int                   `json:"version"`
		Rules   []map[string][]string `json:"rules"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}
	if doc.Version != 2 {
		return fmt.Errorf("expected base version 2")
	}
	fields := []string{"domain", "domain_suffix", "domain_keyword", "domain_regex"}
	sets := map[string]map[string]bool{}
	for _, field := range fields {
		sets[field] = map[string]bool{}
	}
	for _, rule := range doc.Rules {
		for field, values := range rule {
			set, ok := sets[field]
			if !ok {
				return fmt.Errorf("unsupported base field %q", field)
			}
			for _, value := range values {
				set[value] = true
			}
		}
	}
	for _, key := range selected {
		data, err := loadSource(catalog[key])
		if err != nil {
			return fmt.Errorf("geosite-%s: %w", key, err)
		}
		rules, err := decodeGeosite(data)
		if err != nil {
			return fmt.Errorf("geosite-%s: %w", key, err)
		}
		count := 0
		for _, rule := range rules {
			for field, values := range rule {
				for _, value := range values {
					sets[field][value] = true
					count++
				}
			}
		}
		fmt.Fprintf(os.Stderr, "geosite-%s: %d entries (%s)\n", key, count, catalog[key])
	}
	if err := addDomains(sets["domain"], cfg.Domain); err != nil {
		return fmt.Errorf("domain: %w", err)
	}
	if err := addDomains(sets["domain_suffix"], cfg.DomainSuffix); err != nil {
		return err
	}
	merged := map[string][]string{}
	for _, field := range fields {
		for value := range sets[field] {
			merged[field] = append(merged[field], value)
		}
		sort.Strings(merged[field])
	}
	doc.Rules = []map[string][]string{merged}
	data, err = json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	// Compile in memory first so invalid rules never replace the existing output.
	var plain option.PlainRuleSetCompat
	if err := json.Unmarshal(data, &plain); err != nil {
		return err
	}
	var binary bytes.Buffer
	if err := srs.Write(&binary, plain.Options, plain.Version); err != nil {
		return err
	}
	if err := os.WriteFile(output, append(data, '\n'), 0644); err != nil {
		return err
	}
	if err := os.WriteFile("no-russia-hosts-upd.srs", binary.Bytes(), 0644); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Written", output, "and no-russia-hosts-upd.srs")
	return nil
}

func validateKeys(keys, codes []string) ([]string, error) {
	available := make(map[string]bool, len(codes))
	for _, code := range codes {
		available[code] = true
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("keys must not be empty")
	}
	if len(keys) == 1 && strings.TrimSpace(keys[0]) == "*" {
		return codes, nil
	}
	var selected, invalid []string
	seen := map[string]bool{}
	for _, original := range keys {
		key := strings.ToLower(strings.TrimSpace(original))
		if strings.HasPrefix(key, "geoip-") || strings.HasPrefix(key, "geoip:") {
			invalid = append(invalid, fmt.Sprintf("%q (GeoIP is not supported)", original))
			continue
		}
		key = strings.TrimPrefix(key, "geosite:")
		key = strings.TrimPrefix(key, "geosite-")
		if key == "claude" {
			key = "anthropic"
		}
		if !available[key] {
			invalid = append(invalid, fmt.Sprintf("%q", original))
			continue
		}
		if !seen[key] {
			selected = append(selected, key)
			seen[key] = true
		}
	}
	if len(invalid) > 0 {
		return nil, fmt.Errorf("unknown geosite keys: %s", strings.Join(invalid, ", "))
	}
	return selected, nil
}

type Config struct {
	Domain            []string `json:"domain"`
	DomainSuffix      []string `json:"domain_suffix"`
	Keys              []string `json:"keys"`
	NoRussiaHostsURL  string   `json:"no_russia_hosts_url"`
	RuleSetCatalogURL string   `json:"rule_set_catalog_url"`
}

func addDomains(suffixes map[string]bool, domains []string) error {
	for _, original := range domains {
		domain, err := idna.Lookup.ToASCII(strings.ToLower(strings.TrimSuffix(strings.TrimSpace(original), ".")))
		if err != nil || len(domain) == 0 || len(domain) > 253 {
			return fmt.Errorf("invalid domain %q", original)
		}
		for _, label := range strings.Split(domain, ".") {
			if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
				return fmt.Errorf("invalid domain %q", original)
			}
			for _, c := range label {
				if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
					return fmt.Errorf("invalid domain %q", original)
				}
			}
		}
		covered := false
		for suffix := range suffixes {
			normalized := strings.ToLower(strings.TrimSuffix(suffix, "."))
			if domain == normalized {
				covered = true
				break
			}
		}
		if !covered {
			suffixes[domain] = true
		}
	}
	return nil
}

func readConfig(path string) (Config, error) {
	cfg := Config{
		Keys:              []string{"claude", "supercell", "discord"},
		NoRussiaHostsURL:  "https://raw.githubusercontent.com/legiz-ru/sb-rule-sets/main/no-russia-hosts.json",
		RuleSetCatalogURL: "https://raw.githubusercontent.com/throneproj/routeprofiles/rule-set/srslist.h",
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) && path == "config.json" {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("config: %w", err)
	}
	if cfg.RuleSetCatalogURL == "" || cfg.NoRussiaHostsURL == "" {
		return cfg, fmt.Errorf("config URLs must not be empty")
	}
	return cfg, nil
}

func loadSource(source string) ([]byte, error) {
	if !strings.HasPrefix(source, "https://") && !strings.HasPrefix(source, "http://") {
		return os.ReadFile(filepath.Clean(source))
	}
	client := http.Client{Timeout: 2 * time.Minute}
	response, err := client.Get(source)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", source, response.Status)
	}
	const limit = 128 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err == nil && len(data) > limit {
		return nil, fmt.Errorf("source exceeds 128 MiB")
	}
	return data, err
}

// Throne maps each geosite name to its own upstream binary rule-set URL.
func parseCatalog(data []byte) (map[string]string, error) {
	entries := regexp.MustCompile(`\{\s*"geosite-([^"\s]+)"\s*,\s*"([^"\s]+)"\s*\}`).FindAllSubmatch(data, -1)
	catalog := make(map[string]string, len(entries))
	for _, entry := range entries {
		catalog[string(entry[1])] = string(entry[2])
	}
	if len(catalog) == 0 {
		return nil, fmt.Errorf("Throne catalog contains no geosite entries")
	}
	return catalog, nil
}

// Only unconditional domain rules may be flattened into the shared domain sets.
// Reject other conditions rather than changing the meaning of an upstream rule.
func decodeGeosite(data []byte) ([]map[string][]string, error) {
	doc, err := srs.Read(bytes.NewReader(data), true)
	if err != nil {
		return nil, err
	}
	if len(doc.Options.Rules) == 0 {
		return nil, fmt.Errorf("empty geosite rule-set")
	}
	result := make([]map[string][]string, 0, len(doc.Options.Rules))
	for _, rule := range doc.Options.Rules {
		encoded, err := json.Marshal(rule)
		if err != nil {
			return nil, err
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &fields); err != nil {
			return nil, err
		}
		domains := map[string][]string{}
		for field, raw := range fields {
			switch field {
			case "domain", "domain_suffix", "domain_keyword", "domain_regex":
				var values []string
				if len(raw) > 0 && raw[0] == '"' {
					var value string
					if err := json.Unmarshal(raw, &value); err != nil {
						return nil, err
					}
					values = []string{value}
				} else if err := json.Unmarshal(raw, &values); err != nil {
					return nil, err
				}
				domains[field] = values
			default:
				return nil, fmt.Errorf("unsupported geosite field %q", field)
			}
		}
		if len(domains) == 0 {
			return nil, fmt.Errorf("geosite rule has no domain conditions")
		}
		result = append(result, domains)
	}
	return result, nil
}
