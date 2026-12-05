Go generator merging SagerNet geosite.db categories into the upstream
legiz-ru no-russia-hosts.json. Run from this directory:

```sh
go run .
```

Configuration is loaded from `config.json` in the working directory.
Command-line arguments are not supported. Missing config and omitted
fields use built-in defaults:

```json
{
  "domain": ["api.example.com"],
  "domain_suffix": ["example.org"],
  "keys": ["claude", "supercell", "discord"],
  "no_russia_hosts_url": "https://raw.githubusercontent.com/legiz-ru/sb-rule-sets/main/no-russia-hosts.json",
  "geosite_url": "https://github.com/SagerNet/sing-geosite/releases/latest/download/geosite.db"
}
```

The database is downloaded on every run from the latest GitHub release.
Optional `domain` and `domain_suffix` arrays are empty by default.
`domain` matches exact names; `domain_suffix` also matches subdomains.
Entries are added to their corresponding fields, with exact duplicates
removed per field. Values are normalized to lowercase ASCII (IDN supported).
Invalid names cause an error. Enter domain names without URLs or wildcards.
Both source settings also accept local file paths.
Output: `no-russia-hosts-upd.json`.
The release workflow moves it to the repository root, compiles
`no-russia-hosts-upd.srs`, and publishes both alongside the other lists
in the `release` branch and the `latest` GitHub release.
`claude` is an alias for the upstream category `anthropic`.
Setting `"keys": ["*"]` includes every category, including ads and country lists; it is usually
too broad for selective routing.

All four domain rule types are preserved. Exact duplicates are removed per
field, arrays are sorted. Existing base rules must be unconditional domain
rules; unsupported fields cause an error rather than being silently lost.
GeoIP and SRS compilation are not included yet.
