# isc-agent

Standalone CLI to generate an **oc-mirror v2** `ImageSetConfiguration` for **installed operators** on an OpenShift cluster (OLM Subscriptions, CSVs, and CatalogSources). OCP **platform** mirroring is optional (`--include-platform`).

## Install

```bash
go install github.com/muhammedaslamvk/isc-agent/cmd/isc-agent@latest
```

## Quick start

```bash
# From a cluster with oc logged in
git clone https://github.com/muhammedaslamvk/isc-agent.git
cd isc-agent
go build -o bin/isc-agent ./cmd/isc-agent

# Installed operators only (default)
bin/isc-agent generate -o imageset-config.yaml

# Include OCP release (platform) as well
bin/isc-agent generate --include-platform -o imageset-config.yaml

# Offline: save JSON first, then generate
mkdir -p /tmp/isc-snap
oc get sub -A -o json > /tmp/isc-snap/sub.json
oc get csv -A -o json > /tmp/isc-snap/csv.json
oc get catalogsource -A -o json > /tmp/isc-snap/catalogsource.json
oc get clusterversion version -o json > /tmp/isc-snap/clusterversion.json

bin/isc-agent generate --from-dir /tmp/isc-snap -o imageset-config.yaml
```

Use the result with oc-mirror:

```bash
oc-mirror -c imageset-config.yaml file:///path/to/mirror --v2
```

## CLI specification

| Command | Description |
|---------|-------------|
| `isc-agent generate` | Build ISC YAML |

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-o`, `--output` | `-` | Output file (`-` = stdout with `---` header) |
| `--kubeconfig` | | Kubeconfig for `oc` |
| `--context` | | Cluster context |
| `--from-dir` | | Offline inputs: `sub.json`, `csv.json`, `catalogsource.json`, `clusterversion.json` |
| `--heads-only` | `false` | Mirror channel heads only (no version pin) |
| `--include-platform` | `false` | Add `mirror.platform` (OCP release with minVersion and maxVersion) |
| `--skip-namespace` | | Repeatable; skip subs in namespace |
| `--print-warnings` | `true` | Log join warnings |
| `--print-skipped` | `false` | Log skipped subscriptions |

### Planned commands (v2)

| Command | Description |
|---------|-------------|
| `isc-agent validate -c isc.yaml` | Run `oc-mirror list` or dry-run checks |
| `isc-agent diff` | Compare generated ISC vs previous run |

## Join algorithm

```
For each Subscription (all namespaces):
  1. Skip if namespace in --skip-namespace
  2. Skip if RequireInstalledCSV and status.installedCSV is empty
  3. Resolve CatalogSource (spec.sourceNamespace/spec.source) → catalog.spec.image
  4. Resolve CSV (same namespace, name = installedCSV) → spec.version
  5. Emit OperatorInstall { package, channel, version, catalogImage }

Dedupe by (catalogImage, package, channel) — keep best scored install

Group by catalogImage → operators[].catalog
  For each package → operators[].packages[]
    With --pin-version (default): channels[].minVersion = installed CSV version
    With --heads-only: channel name only

Platform (only with --include-platform):
  clusterversion.spec.channel + desired version → platform.channels[] (minVersion + maxVersion)
```

## Project layout

```
isc-agent/
├── cmd/isc-agent/main.go      # Cobra CLI
├── pkg/
│   ├── isc/types.go           # ImageSetConfiguration structs (v2alpha1 subset)
│   ├── cluster/types.go       # Snapshot + GenerateOptions
│   ├── generate/generate.go   # Join + ISC builder
│   └── kube/
│       ├── fetch.go           # oc get … -o json
│       └── parse.go           # JSON → cluster types
└── README.md
```

## Example output (default: installed operators only)

```yaml
apiVersion: mirror.openshift.io/v2alpha1
kind: ImageSetConfiguration
mirror:
  operators:
    - catalog: registry.redhat.io/redhat/redhat-operator-index:v4.18
      packages:
        - name: aws-load-balancer-operator
          channels:
            - name: stable-v1
              minVersion: "1.2.3"
```

With `--include-platform`, a `mirror.platform` block is added (from `clusterversion`).

## Caveats

- **Catalog image** comes from `CatalogSource`, not Subscription/CSV.
- **OCP platform** is opt-in (`--include-platform`); requires `clusterversion` in the snapshot.
- **Dependencies** between operators are not listed; oc-mirror resolves them from the catalog when `skipDependencies` is false.
- **Validate** generated YAML with `oc-mirror` before large mirrors (package/channel/version must exist in the index).
- **OLM v1 / ClusterCatalog** is not supported in v1 of this agent.

## Tests

```bash
go test ./...
```
