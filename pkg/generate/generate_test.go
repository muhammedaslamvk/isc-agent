package generate

import (
	"testing"

	"github.com/muhammedaslamvk/isc-agent/pkg/cluster"
)

func TestFromSnapshot_joinAndDedupe(t *testing.T) {
	snap := cluster.Snapshot{
		Subscriptions: []cluster.Subscription{
			{
				Namespace:     "openshift-operators",
				Name:          "aws-load-balancer-operator",
				Package:       "aws-load-balancer-operator",
				Channel:       "stable-v1",
				CatalogSource: "redhat-operators",
				CatalogNS:     "openshift-marketplace",
				InstalledCSV:  "aws-load-balancer-operator.v1.2.3",
			},
			// duplicate package in another namespace — should dedupe
			{
				Namespace:     "other-ns",
				Name:          "aws-load-balancer-operator-copy",
				Package:       "aws-load-balancer-operator",
				Channel:       "stable-v1",
				CatalogSource: "redhat-operators",
				CatalogNS:     "openshift-marketplace",
				InstalledCSV:  "aws-load-balancer-operator.v1.2.3",
			},
		},
		CSVList: []cluster.ClusterServiceVersion{
			{
				Namespace: "openshift-operators",
				Name:      "aws-load-balancer-operator.v1.2.3",
				Version:   "1.2.3",
				Phase:     "Succeeded",
			},
		},
		CatalogSources: []cluster.CatalogSource{
			{
				Namespace: "openshift-marketplace",
				Name:      "redhat-operators",
				Image:     "registry.redhat.io/redhat/redhat-operator-index:v4.18",
			},
		},
		ClusterVersion: &cluster.ClusterVersion{
			Channel:        "stable-4.18",
			DesiredVersion: "4.18.12",
		},
	}

	opts := cluster.DefaultGenerateOptions()
	opts.SkipNamespaces = nil

	res := FromSnapshot(snap, opts)

	if len(res.Config.Mirror.Operators) != 1 {
		t.Fatalf("expected 1 operator catalog, got %d", len(res.Config.Mirror.Operators))
	}
	op := res.Config.Mirror.Operators[0]
	if op.Catalog != "registry.redhat.io/redhat/redhat-operator-index:v4.18" {
		t.Errorf("catalog: got %q", op.Catalog)
	}
	if len(op.Packages) != 1 {
		t.Fatalf("expected 1 package after dedupe, got %d", len(op.Packages))
	}
	pkg := op.Packages[0]
	if pkg.Name != "aws-load-balancer-operator" {
		t.Errorf("package name: got %q", pkg.Name)
	}
	if len(pkg.Channels) != 1 || pkg.Channels[0].Name != "stable-v1" {
		t.Errorf("channels: %+v", pkg.Channels)
	}
	if pkg.Channels[0].MinVersion != "1.2.3" {
		t.Errorf("version pin: min=%q", pkg.Channels[0].MinVersion)
	}

	if len(res.Config.Mirror.Platform.Channels) != 0 {
		t.Errorf("platform should be omitted by default, got: %+v", res.Config.Mirror.Platform)
	}

	opts.IncludePlatform = true
	resWithPlatform := FromSnapshot(snap, opts)
	ch := resWithPlatform.Config.Mirror.Platform.Channels
	if len(ch) != 1 || ch[0].Name != "stable-4.18" || ch[0].MinVersion != "4.18.12" || ch[0].MaxVersion != "4.18.12" {
		t.Errorf("platform channel: %+v", ch)
	}
	if !resWithPlatform.Config.Mirror.Platform.Graph {
		t.Error("expected graph: true when platform included")
	}
}

func TestFromSnapshot_missingCatalogSource_warns(t *testing.T) {
	snap := cluster.Snapshot{
		Subscriptions: []cluster.Subscription{{
			Namespace:     "ns",
			Name:          "sub",
			Package:       "foo",
			Channel:       "stable",
			CatalogSource: "missing",
			CatalogNS:     "openshift-marketplace",
			InstalledCSV:  "foo.v1.0.0",
		}},
		CSVList: []cluster.ClusterServiceVersion{{
			Namespace: "ns",
			Name:      "foo.v1.0.0",
			Version:   "1.0.0",
			Phase:     "Succeeded",
		}},
	}
	res := FromSnapshot(snap, cluster.DefaultGenerateOptions())
	if len(res.Warnings) == 0 {
		t.Fatal("expected warnings for missing catalogsource")
	}
	if len(res.Config.Mirror.Operators) != 0 {
		t.Fatal("operator without catalog image should not appear in ISC")
	}
}
