package kube

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/muhammedaslamvk/isc-agent/pkg/cluster"
)

// Fetcher loads cluster state via the oc CLI.
type Fetcher struct {
	OC          string // path to oc binary, default "oc"
	Kubeconfig  string
	Context     string
	Namespace   string // optional; empty = all namespaces
}

func (f *Fetcher) ocArgs(resource string, extra ...string) []string {
	args := []string{"get", resource}
	if f.Namespace != "" {
		args = append(args, "-n", f.Namespace)
	} else if needsAllNamespaces(resource) {
		args = append(args, "-A")
	}
	args = append(args, "-o", "json")
	args = append(args, extra...)
	if f.Kubeconfig != "" {
		args = append([]string{"--kubeconfig", f.Kubeconfig}, args...)
	}
	if f.Context != "" {
		args = append([]string{"--context", f.Context}, args...)
	}
	return args
}

func needsAllNamespaces(resource string) bool {
	switch resource {
	case "sub", "subscription", "subscriptions.operators.coreos.com",
		"csv", "clusterserviceversion", "clusterserviceversions.operators.coreos.com",
		"catalogsource", "catalogsources.operators.coreos.com":
		return true
	default:
		return false
	}
}

func (f *Fetcher) run(ctx context.Context, resource string, extra ...string) ([]byte, error) {
	oc := f.OC
	if oc == "" {
		oc = "oc"
	}
	args := f.ocArgs(resource, extra...)
	cmd := exec.CommandContext(ctx, oc, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("oc %s: %w\n%s", strings.Join(args, " "), err, string(out))
	}
	return out, nil
}

// Snapshot fetches subscriptions, CSVs, catalog sources, and cluster version.
func (f *Fetcher) Snapshot(ctx context.Context) (cluster.Snapshot, error) {
	var snap cluster.Snapshot

	subRaw, err := f.run(ctx, "sub")
	if err != nil {
		return snap, fmt.Errorf("subscriptions: %w", err)
	}
	snap.Subscriptions, err = ParseSubscriptionList(subRaw)
	if err != nil {
		return snap, err
	}

	csvRaw, err := f.run(ctx, "csv")
	if err != nil {
		return snap, fmt.Errorf("csv: %w", err)
	}
	snap.CSVList, err = ParseCSVList(csvRaw)
	if err != nil {
		return snap, err
	}

	csRaw, err := f.run(ctx, "catalogsource")
	if err != nil {
		return snap, fmt.Errorf("catalogsource: %w", err)
	}
	snap.CatalogSources, err = ParseCatalogSourceList(csRaw)
	if err != nil {
		return snap, err
	}

	cvRaw, err := f.run(ctx, "clusterversion", "version")
	if err != nil {
		// non-fatal: platform block can be filled manually
		snap.ClusterVersion = nil
	} else {
		snap.ClusterVersion, err = ParseClusterVersion(cvRaw)
		if err != nil {
			return snap, fmt.Errorf("clusterversion: %w", err)
		}
	}

	return snap, nil
}

// LoadSnapshotFromFiles reads JSON files produced by oc ... -o json (offline mode).
func LoadSnapshotFromFiles(sub, csv, catalogSource, clusterVersion []byte) (cluster.Snapshot, error) {
	var snap cluster.Snapshot
	var err error
	if len(sub) > 0 {
		snap.Subscriptions, err = ParseSubscriptionList(sub)
		if err != nil {
			return snap, err
		}
	}
	if len(csv) > 0 {
		snap.CSVList, err = ParseCSVList(csv)
		if err != nil {
			return snap, err
		}
	}
	if len(catalogSource) > 0 {
		snap.CatalogSources, err = ParseCatalogSourceList(catalogSource)
		if err != nil {
			return snap, err
		}
	}
	if len(clusterVersion) > 0 {
		snap.ClusterVersion, err = ParseClusterVersion(clusterVersion)
		if err != nil {
			return snap, err
		}
	}
	return snap, nil
}
