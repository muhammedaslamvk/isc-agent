#!/usr/bin/env bash
# Capture cluster JSON for isc-agent generate --from-dir
set -euo pipefail
OUT="${1:-./cluster-snapshot}"
mkdir -p "$OUT"
oc get sub -A -o json >"$OUT/sub.json"
oc get csv -A -o json >"$OUT/csv.json"
oc get catalogsource -A -o json >"$OUT/catalogsource.json"
oc get clusterversion version -o json >"$OUT/clusterversion.json" 2>/dev/null || true
echo "wrote snapshot to $OUT"
