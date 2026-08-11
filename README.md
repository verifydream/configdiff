# ConfigDiff

Semantic diff for infrastructure configs. Not just text diff — understands Docker Compose, Kubernetes YAML, and Terraform configs.

## What It Does

Compares two config files and classifies each change by severity:

- 🟢 **Safe** — Renamed keys, reordered fields, cosmetic changes
- 🟡 **Moderate** — Image tag bumps, env var changes, command modifications
- 🔴 **Breaking** — Removed volumes, added privileged mode, port changes

## Install

```bash
go install github.com/verifydream/configdiff@latest
```

Or build from source:

```bash
git clone https://github.com/verifydream/configdiff
cd configdiff
go build -o configdiff .
```

## Usage

```bash
configdiff docker-compose.old.yaml docker-compose.new.yaml
```

### CI Mode

Exit with code 1 if breaking changes detected:

```bash
configdiff base.yaml current.yaml --ci
```

### Example Output

```
🟢 [safe]     ~ services.web.image: nginx:1.25 → nginx:1.26
🟡 [moderate] - services.db.volumes: [pgdata:/var/lib/postgresql/data] → <nil>
🔴 [breaking] + services.app.privileged: <nil> → true

Total: 3 changes (1 safe, 1 moderate, 1 BREAKING)
```

## Supported Formats

| Format | Extensions | Status |
|--------|-----------|--------|
| YAML | `.yaml`, `.yml` | ✅ Full support |
| JSON | `.json` | ✅ Full support |
| TOML | `.toml` | ✅ Via YAML parser |
| Terraform HCL | `.hcl`, `.tf` | ⚠️ Partial (JSON-like only) |

## Severity Rules

### Breaking Changes (🔴)
- Volume mounts removed
- Ports removed
- `privileged: true` added
- `cap_add`, `seccomp`, `apparmor` changes
- `network_mode` modified
- `restart`, `dns`, `extra_hosts` changes

### Moderate Changes (🟡)
- Ports exposed/added
- Image tag/version changes
- Environment variable changes
- Command/entrypoint modifications
- `depends_on`, `replicas`, `resources` changes
- Volume mounts added

### Safe Changes (🟢)
- Key renaming (if values unchanged)
- Comment changes
- Whitespace/formatting differences

## Tests

```bash
go test ./...
```

## License

MIT
