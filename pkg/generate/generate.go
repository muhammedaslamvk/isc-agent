package generate

import (
	"fmt"
	"sort"
	"strings"

	"github.com/muhammedaslamvk/isc-agent/pkg/cluster"
	"github.com/muhammedaslamvk/isc-agent/pkg/isc"
)

// Result holds the generated ISC and diagnostics.
type Result struct {
	Config   isc.ImageSetConfiguration
	Installs []cluster.OperatorInstall
	Warnings []string
	Skipped  []string
}

// FromSnapshot joins Subscription + CSV + CatalogSource data and builds an ISC.
func FromSnapshot(snap cluster.Snapshot, opts cluster.GenerateOptions) Result {
	installs, skipped, warns := joinInstalls(snap, opts)
	cfg := isc.DefaultImageSet()

	if opts.IncludePlatform && snap.ClusterVersion != nil {
		cfg.Mirror.Platform = platformFromCV(snap.ClusterVersion)
	}

	cfg.Mirror.Operators = operatorsFromInstalls(installs, opts)

	return Result{
		Config:   cfg,
		Installs: installs,
		Warnings: warns,
		Skipped:  skipped,
	}
}

// joinInstalls correlates subscriptions to CSVs and catalog images.
func joinInstalls(snap cluster.Snapshot, opts cluster.GenerateOptions) ([]cluster.OperatorInstall, []string, []string) {
	csvByKey := indexCSV(snap.CSVList)
	csByKey := indexCatalogSource(snap.CatalogSources)

	var installs []cluster.OperatorInstall
	var skipped []string
	var warns []string

	for _, sub := range snap.Subscriptions {
		if _, skip := opts.SkipNamespaces[sub.Namespace]; skip {
			skipped = append(skipped, fmt.Sprintf("subscription %s/%s: namespace excluded", sub.Namespace, sub.Name))
			continue
		}
		if sub.Package == "" {
			skipped = append(skipped, fmt.Sprintf("subscription %s/%s: empty package", sub.Namespace, sub.Name))
			continue
		}
		if opts.RequireInstalledCSV && sub.InstalledCSV == "" {
			skipped = append(skipped, fmt.Sprintf("subscription %s/%s: no installed CSV", sub.Namespace, sub.Name))
			continue
		}

		inst := cluster.OperatorInstall{
			Package:   sub.Package,
			Channel:   sub.Channel,
			Namespace: sub.Namespace,
			SubName:   sub.Name,
			CSVName:   sub.InstalledCSV,
		}

		csKey := sub.CatalogNS + "/" + sub.CatalogSource
		if sub.CatalogSource == "" {
			inst.Warnings = append(inst.Warnings, "subscription has no spec.source (catalogSource)")
		} else if cs, ok := csByKey[csKey]; ok {
			if cs.Disabled {
				inst.Warnings = append(inst.Warnings, "catalogSource is disabled")
			}
			inst.CatalogImage = strings.TrimSpace(cs.Image)
			if inst.CatalogImage == "" {
				inst.Warnings = append(inst.Warnings, "catalogSource has empty spec.image")
			}
		} else {
			inst.Warnings = append(inst.Warnings, fmt.Sprintf("catalogSource %q not found", csKey))
		}

		if sub.InstalledCSV != "" {
			csvKey := sub.Namespace + "/" + sub.InstalledCSV
			if csv, ok := csvByKey[csvKey]; ok {
				inst.Version = csv.Version
				if inst.Version == "" {
					inst.Warnings = append(inst.Warnings, "CSV has empty spec.version")
				}
				if csv.Phase != "" && csv.Phase != "Succeeded" {
					inst.Warnings = append(inst.Warnings, fmt.Sprintf("CSV phase is %q", csv.Phase))
				}
			} else {
				inst.Warnings = append(inst.Warnings, fmt.Sprintf("CSV %q not found in cluster snapshot", sub.InstalledCSV))
			}
		}

		if len(inst.Warnings) > 0 {
			for _, w := range inst.Warnings {
				warns = append(warns, fmt.Sprintf("%s/%s (%s): %s", sub.Namespace, sub.Name, sub.Package, w))
			}
		}

		installs = append(installs, inst)
	}

	installs = dedupeInstalls(installs)
	sort.Slice(installs, func(i, j int) bool {
		if installs[i].CatalogImage != installs[j].CatalogImage {
			return installs[i].CatalogImage < installs[j].CatalogImage
		}
		return installs[i].Package < installs[j].Package
	})

	return installs, skipped, warns
}

func indexCSV(list []cluster.ClusterServiceVersion) map[string]cluster.ClusterServiceVersion {
	m := make(map[string]cluster.ClusterServiceVersion, len(list))
	for _, c := range list {
		m[c.Namespace+"/"+c.Name] = c
	}
	return m
}

func indexCatalogSource(list []cluster.CatalogSource) map[string]cluster.CatalogSource {
	m := make(map[string]cluster.CatalogSource, len(list))
	for _, cs := range list {
		m[cs.Namespace+"/"+cs.Name] = cs
	}
	return m
}

// dedupeInstalls keeps one entry per (catalogImage, package, channel), preferring
// the install with a version and fewer warnings.
func dedupeInstalls(in []cluster.OperatorInstall) []cluster.OperatorInstall {
	type key struct {
		catalog, pkg, channel string
	}
	best := make(map[key]cluster.OperatorInstall)
	for _, inst := range in {
		k := key{inst.CatalogImage, inst.Package, inst.Channel}
		prev, ok := best[k]
		if !ok || scoreInstall(inst) > scoreInstall(prev) {
			best[k] = inst
		}
	}
	out := make([]cluster.OperatorInstall, 0, len(best))
	for _, inst := range best {
		out = append(out, inst)
	}
	return out
}

func scoreInstall(i cluster.OperatorInstall) int {
	s := 0
	if i.Version != "" {
		s += 10
	}
	if i.CatalogImage != "" {
		s += 5
	}
	s -= len(i.Warnings)
	return s
}

func platformFromCV(cv *cluster.ClusterVersion) isc.Platform {
	p := isc.Platform{
		Graph:         true,
		Architectures: []string{"amd64"},
	}
	if cv.Channel == "" && cv.DesiredVersion == "" {
		return p
	}
	ch := cv.Channel
	if ch == "" && cv.DesiredVersion != "" {
		// e.g. 4.18.12 -> stable-4.18
		parts := strings.Split(cv.DesiredVersion, ".")
		if len(parts) >= 2 {
			ch = fmt.Sprintf("stable-%s.%s", parts[0], parts[1])
		}
	}
	p.Channels = []isc.ReleaseChannel{{
		Name:       ch,
		MinVersion: cv.DesiredVersion,
		MaxVersion: cv.DesiredVersion,
	}}
	return p
}

func operatorsFromInstalls(installs []cluster.OperatorInstall, opts cluster.GenerateOptions) []isc.Operator {
	byCatalog := make(map[string][]cluster.OperatorInstall)
	for _, inst := range installs {
		if inst.CatalogImage == "" {
			continue
		}
		byCatalog[inst.CatalogImage] = append(byCatalog[inst.CatalogImage], inst)
	}

	catalogs := make([]string, 0, len(byCatalog))
	for c := range byCatalog {
		catalogs = append(catalogs, c)
	}
	sort.Strings(catalogs)

	var ops []isc.Operator
	for _, cat := range catalogs {
		pkgs := packagesFromInstalls(byCatalog[cat], opts)
		if len(pkgs) == 0 {
			continue
		}
		ops = append(ops, isc.Operator{
			Catalog:  cat,
			Packages: pkgs,
		})
	}
	return ops
}

func packagesFromInstalls(installs []cluster.OperatorInstall, opts cluster.GenerateOptions) []isc.OperatorPackage {
	byPkg := make(map[string]cluster.OperatorInstall)
	for _, inst := range installs {
		prev, ok := byPkg[inst.Package]
		if !ok || scoreInstall(inst) > scoreInstall(prev) {
			byPkg[inst.Package] = inst
		}
	}
	names := make([]string, 0, len(byPkg))
	for n := range byPkg {
		names = append(names, n)
	}
	sort.Strings(names)

	var pkgs []isc.OperatorPackage
	for _, name := range names {
		inst := byPkg[name]
		pkg := isc.OperatorPackage{Name: name}
		if inst.Channel != "" {
			ch := isc.OperatorChannel{Name: inst.Channel}
			if opts.PinVersion && !opts.HeadsOnly && inst.Version != "" {
				ch.MinVersion = inst.Version
			}
			pkg.Channels = []isc.OperatorChannel{ch}
		} else if opts.PinVersion && !opts.HeadsOnly && inst.Version != "" {
			pkg.MinVersion = inst.Version
		}
		pkgs = append(pkgs, pkg)
	}
	return pkgs
}
