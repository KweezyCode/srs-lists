package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/idna"

	"github.com/sagernet/sing-box/common/geosite"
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
	dbData, err := loadSource(cfg.GeositeURL)
	if err != nil {
		return fmt.Errorf("geosite: %w", err)
	}
	temp, err := os.CreateTemp("", "geosite-*.db")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err := temp.Write(dbData); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	reader, codes, err := geosite.Open(temp.Name())
	if err != nil {
		return err
	}
	defer reader.Upstream().(io.Closer).Close()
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
		items, err := reader.Read(key)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		for _, item := range items {
			if int(item.Type) >= len(fields) {
				return fmt.Errorf("unknown item type %d", item.Type)
			}
			sets[fields[item.Type]][item.Value] = true
		}
		fmt.Fprintf(os.Stderr, "%s: %d rules\n", key, len(items))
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
	if err := os.WriteFile(output, append(data, '\n'), 0644); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Written", output)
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
		key = strings.TrimPrefix(key, "geosite:")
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
	Domain           []string `json:"domain"`
	DomainSuffix     []string `json:"domain_suffix"`
	Keys             []string `json:"keys"`
	NoRussiaHostsURL string   `json:"no_russia_hosts_url"`
	GeositeURL       string   `json:"geosite_url"`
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
		Keys:             []string{"claude", "supercell", "discord"},
		NoRussiaHostsURL: "https://raw.githubusercontent.com/legiz-ru/sb-rule-sets/main/no-russia-hosts.json",
		GeositeURL:       "https://github.com/SagerNet/sing-geosite/releases/latest/download/geosite.db",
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
	if cfg.GeositeURL == "" || cfg.NoRussiaHostsURL == "" {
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
