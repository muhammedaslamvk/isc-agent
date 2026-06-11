# AGENT.md — isc-agent

## Project purpose

`isc-agent` is a standalone Go CLI that generates an **oc-mirror v2**
`ImageSetConfiguration` (ISC) YAML for **installed OLM operators** on an
OpenShift cluster. It joins Subscription, ClusterServiceVersion (CSV), and
CatalogSource data from the cluster (or offline JSON snapshots) and emits a
YAML file ready for use with `oc-mirror --v2`.

OCP platform mirroring is optional (`--include-platform`).

---

## Repository

- **Module:** `github.com/muhammedaslamvk/isc-agent`
- **Go version:** 1.22
- **Direct dependency:** `github.com/spf13/cobra v1.8.1`
- **Git remote:** `https://github.com/muhammedaslamvk/isc-agent.git`

---

## Architecture

```
cmd/isc-agent/main.go     CLI entry, flag wiring, offline file loading
pkg/kube/
  fetch.go                Live fetch via `oc get -o json` (exec, not client-go)
  parse.go                JSON []map[string]any → cluster types
pkg/cluster/types.go      Snapshot, GenerateOptions, OperatorInstall
pkg/generate/generate.go  Join algorithm + ISC builder
pkg/isc/
  types.go                ImageSetConfiguration structs (v2alpha1 subset)
  format.go               Custom YAML writer + MarshalYAML
```

Data flow:

```
Cluster / --from-dir
    └─ kube.Fetcher.Snapshot()  OR  kube.LoadSnapshotFromFiles()
           └─ cluster.Snapshot
                  └─ generate.FromSnapshot()
                         └─ isc.ImageSetConfiguration
                                └─ isc.MarshalYAML() → YAML bytes
```

---

## CLI

```
isc-agent generate [flags]
```

| Flag | Default | Description |
|------|---------|-------------|
| `-o`, `--output` | `-` (stdout) | Output file path |
| `--kubeconfig` | | Path to kubeconfig |
| `--context` | | Kube context name |
| `--from-dir` | | Offline mode: dir with `sub.json`, `csv.json`, `catalogsource.json`, `clusterversion.json` |
| `--heads-only` | `false` | Emit channel name only — no `minVersion` pin |
| `--include-platform` | `false` | Add `mirror.platform` block from `clusterversion` |
| `--skip-namespace` | | Repeatable; exclude subscriptions in namespace |
| `--print-warnings` | `true` | Print join warnings to stderr |
| `--print-skipped` | `false` | Print skipped subscriptions to stderr |

**Important default behaviour (not visible in flags):**
- `openshift-operators-redhat` is skipped by default (`DefaultGenerateOptions`).
- Passing any `--skip-namespace` **replaces** the default skip set entirely
  (known bug — see `review.md` §1.9).
- `RequireInstalledCSV = true` by default: subscriptions with no
  `status.installedCSV` are skipped.

---

## Join algorithm

```
For each Subscription (all namespaces):
  1. Skip if namespace in SkipNamespaces
  2. Skip if RequireInstalledCSV and installedCSV is empty
  3. Resolve CatalogSource → spec.image
  4. Resolve CSV (same namespace) → spec.version
  5. Emit OperatorInstall { package, channel, version, catalogImage }

Dedupe by (catalogImage, package, channel) — keep highest-scored install
  Score: +10 version present, +5 catalog present, -1 per warning

Group by catalogImage → operators[].catalog
  Per package → channels[].minVersion = CSV version  (unless --heads-only)

Platform (--include-platform only):
  clusterversion → platform.channels[]{name, minVersion, maxVersion}
```

---

## Known issues and remediation (from review.md)

These are **unresolved issues** that an AI agent must be aware of before
making changes. Do not silently work around them — fix them properly.

| ID | Severity | File | Description |
|----|----------|------|-------------|
| 1.1 | High | `cmd/isc-agent/main.go:115` | `loadFromDir` swallows file-not-found errors → silent empty ISC with exit 0 |
| 1.2 | Medium | `pkg/generate/generate.go:222` | Multi-channel installs collapse to one channel per package |
| 1.3 | Medium | `pkg/generate/generate.go:136` | Dedupe tie-break is not semver-aware |
| 1.4 | Medium | `pkg/generate/generate.go:25` | `--include-platform` silently omits platform block if ClusterVersion nil |
| 1.5 | Medium | `pkg/generate/generate.go:172` | Architecture hardcoded to `amd64` |
| 1.9 | Medium | `cmd/isc-agent/main.go:51` | `--skip-namespace` replaces default skip set instead of merging |
| 2.5 | Medium | `pkg/kube/parse.go:19` | Dead error path contains nil type-assertion (potential panic) |
| 3.4 | Low | `pkg/isc/format.go:103` | `NormalizeYAMLListIndent` exported but unused; dead assignment |
| 4.1 | High | `pkg/kube/` | Zero tests for JSON parsing and file loading |
| 4.2 | High | `cmd/isc-agent/` | No CLI or integration tests |
| 5.1 | Medium | `pkg/isc/format.go:55` | YAML values written unquoted — special chars can corrupt output |
| 5.4 | Low | `cmd/isc-agent/main.go:80` | Output file written `0644`; should be `0600` |
| 8.3 | Low | repo root | No LICENSE file |

Full details: `review.md`

---

## What is NOT supported (v1)

- OLM v1 / ClusterCatalog
- gRPC/address-based CatalogSources (`spec.address` only, no `spec.image`)
- `isc-agent validate` (planned v2)
- `isc-agent diff` (planned v2)
- Multi-architecture platform mirroring (amd64 only today)

---

## Build and test

```bash
# Build
go build -o bin/isc-agent ./cmd/isc-agent

# Test (5 tests currently in pkg/generate + pkg/isc)
go test ./...

# Vet
go vet ./...
```

All three commands currently pass cleanly. There is no CI workflow and no
`-race` check — adding both is a priority remediation item.

---

## Offline snapshot helper

```bash
mkdir -p /tmp/isc-snap
oc get sub -A -o json            > /tmp/isc-snap/sub.json
oc get csv -A -o json            > /tmp/isc-snap/csv.json
oc get catalogsource -A -o json  > /tmp/isc-snap/catalogsource.json
oc get clusterversion version -o json > /tmp/isc-snap/clusterversion.json

isc-agent generate --from-dir /tmp/isc-snap -o imageset-config.yaml
```

Note: `scripts/snapshot-cluster.sh` does not accept `--kubeconfig` or
`--context` — inconsistency with the CLI (tracked in `review.md` §10).

---

## Using the output

```bash
oc-mirror -c imageset-config.yaml file:///path/to/mirror --v2
```

Always validate the generated YAML with `oc-mirror` before a large mirror
run — package/channel/version must exist in the catalog index.

---

## Agent guidance for future work

- **Always run `go test ./... && go vet ./...`** before and after any change.
- **Do not silently work around issue 1.1** — missing required offline files
  must produce a non-zero exit and a clear error, never empty output.
- **Do not add shell-expansion to `exec.CommandContext`** — the variadic-arg
  pattern is deliberate and prevents command injection.
- **YAML output** uses a custom writer (`pkg/isc/format.go`), not
  `gopkg.in/yaml.v3`. Be aware of the quoting issue (§5.1) when adding any
  new string fields to the output.
- When adding tests, prefer table-driven tests with anonymised real `oc` JSON
  fixtures stored under `testdata/`.
- The `review.md` file at the repo root is the authoritative list of known
  issues — update it when issues are resolved or new ones are discovered.
