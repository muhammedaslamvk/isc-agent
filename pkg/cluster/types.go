// Package cluster holds normalized snapshots from OpenShift/OLM API objects.
package cluster

import "time"

// Snapshot is the input to ISC generation.
type Snapshot struct {
	Subscriptions  []Subscription
	CSVList        []ClusterServiceVersion
	CatalogSources []CatalogSource
	ClusterVersion *ClusterVersion
}

type Subscription struct {
	Namespace      string
	Name           string
	Package        string
	Channel        string
	CatalogSource  string
	CatalogNS      string
	InstalledCSV   string
	State          string
}

type ClusterServiceVersion struct {
	Namespace string
	Name      string
	Package   string // parsed from labels when possible
	Version   string // spec.version
	Phase     string
}

type CatalogSource struct {
	Namespace string
	Name      string
	Image     string // spec.image
	Disabled  bool
}

type ClusterVersion struct {
	Channel        string // e.g. stable-4.18 from status/desired
	DesiredVersion string // e.g. 4.18.12
}

// OperatorInstall is one logical operator after joining sub + csv + catalogsource.
type OperatorInstall struct {
	Package      string
	Channel      string
	Version      string
	CatalogImage string
	Namespace    string
	SubName      string
	CSVName      string
	Warnings     []string
}

// GenerateOptions controls how installs become ISC operator entries.
type GenerateOptions struct {
	// PinVersion sets minVersion to the installed CSV version (channel or package level).
	PinVersion bool
	// HeadsOnly omits version pins (package + channel only).
	HeadsOnly bool
	// IncludePlatform adds mirror.platform (OCP release) from ClusterVersion; off by default (operators only).
	IncludePlatform bool
	// SkipNamespaces excludes subscriptions in these namespaces.
	SkipNamespaces map[string]struct{}
	// SkipStates excludes subscriptions whose status.state matches (e.g. AtLatestKnown only).
	RequireInstalledCSV bool
}

func DefaultGenerateOptions() GenerateOptions {
	return GenerateOptions{
		PinVersion:          true,
		IncludePlatform:     false,
		RequireInstalledCSV: true,
		SkipNamespaces: map[string]struct{}{
			"openshift-operators-redhat": {}, // often duplicate of openshift-operators
		},
	}
}

// Warning records non-fatal issues during generation.
type Warning struct {
	At      time.Time
	Message string
}
