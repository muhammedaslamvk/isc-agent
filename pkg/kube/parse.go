package kube

import (
	"encoding/json"
	"fmt"

	"github.com/muhammedaslamvk/isc-agent/pkg/cluster"
)

// ParseSubscriptionList decodes `oc get sub -A -o json` items.
func ParseSubscriptionList(raw []byte) ([]cluster.Subscription, error) {
	items, err := listItems(raw)
	if err != nil {
		return nil, err
	}
	out := make([]cluster.Subscription, 0, len(items))
	for _, item := range items {
		sub, err := parseSubscription(item)
		if err != nil {
			name, _ := item["metadata"].(map[string]any)["name"].(string)
			return nil, fmt.Errorf("subscription %s: %w", name, err)
		}
		out = append(out, sub)
	}
	return out, nil
}

func parseSubscription(item map[string]any) (cluster.Subscription, error) {
	meta, _ := item["metadata"].(map[string]any)
	spec, _ := item["spec"].(map[string]any)
	status, _ := item["status"].(map[string]any)

	ns, _ := meta["namespace"].(string)
	name, _ := meta["name"].(string)

	getStr := func(m map[string]any, key string) string {
		if m == nil {
			return ""
		}
		v, _ := m[key].(string)
		return v
	}

	pkg := getStr(spec, "name")
	if pkg == "" {
		pkg = getStr(spec, "package")
	}

	return cluster.Subscription{
		Namespace:     ns,
		Name:          name,
		Package:       pkg,
		Channel:       getStr(spec, "channel"),
		CatalogSource: getStr(spec, "source"),
		CatalogNS:     firstNonEmpty(getStr(spec, "sourceNamespace"), "openshift-marketplace"),
		InstalledCSV:  getStr(status, "installedCSV"),
		State:         getStr(status, "state"),
	}, nil
}

// ParseCSVList decodes `oc get csv -A -o json`.
func ParseCSVList(raw []byte) ([]cluster.ClusterServiceVersion, error) {
	items, err := listItems(raw)
	if err != nil {
		return nil, err
	}
	out := make([]cluster.ClusterServiceVersion, 0, len(items))
	for _, item := range items {
		out = append(out, parseCSV(item))
	}
	return out, nil
}

func parseCSV(item map[string]any) cluster.ClusterServiceVersion {
	meta, _ := item["metadata"].(map[string]any)
	spec, _ := item["spec"].(map[string]any)
	status, _ := item["status"].(map[string]any)

	ns, _ := meta["namespace"].(string)
	name, _ := meta["name"].(string)
	labels, _ := meta["labels"].(map[string]any)

	pkg := ""
	for k := range labels {
		const prefix = "operators.coreos.com/"
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			rest := k[len(prefix):]
			if idx := indexDot(rest); idx > 0 {
				pkg = rest[:idx]
				break
			}
		}
	}

	ver := ""
	if spec != nil {
		ver, _ = spec["version"].(string)
	}
	phase := ""
	if status != nil {
		phase, _ = status["phase"].(string)
	}

	return cluster.ClusterServiceVersion{
		Namespace: ns,
		Name:      name,
		Package:   pkg,
		Version:   ver,
		Phase:     phase,
	}
}

// ParseCatalogSourceList decodes `oc get catalogsource -A -o json`.
func ParseCatalogSourceList(raw []byte) ([]cluster.CatalogSource, error) {
	items, err := listItems(raw)
	if err != nil {
		return nil, err
	}
	out := make([]cluster.CatalogSource, 0, len(items))
	for _, item := range items {
		meta, _ := item["metadata"].(map[string]any)
		spec, _ := item["spec"].(map[string]any)
		ns, _ := meta["namespace"].(string)
		name, _ := meta["name"].(string)
		img := ""
		disabled := false
		if spec != nil {
			img, _ = spec["image"].(string)
			if d, ok := spec["disabled"].(bool); ok {
				disabled = d
			}
		}
		out = append(out, cluster.CatalogSource{
			Namespace: ns,
			Name:      name,
			Image:     img,
			Disabled:  disabled,
		})
	}
	return out, nil
}

// ParseClusterVersion decodes `oc get clusterversion version -o json`.
func ParseClusterVersion(raw []byte) (*cluster.ClusterVersion, error) {
	var item map[string]any
	if err := json.Unmarshal(raw, &item); err != nil {
		return nil, err
	}
	spec, _ := item["spec"].(map[string]any)
	status, _ := item["status"].(map[string]any)

	desired := ""
	channel := ""
	if spec != nil {
		if du, ok := spec["desiredUpdate"].(map[string]any); ok {
			desired, _ = du["version"].(string)
		}
		channel, _ = spec["channel"].(string)
	}
	if status != nil && desired == "" {
		if d, ok := status["desired"].(map[string]any); ok {
			desired, _ = d["version"].(string)
		}
	}

	if desired == "" && channel == "" {
		return nil, nil
	}
	return &cluster.ClusterVersion{
		Channel:        channel,
		DesiredVersion: desired,
	}, nil
}

func listItems(raw []byte) ([]map[string]any, error) {
	var list struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	return list.Items, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func indexDot(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			return i
		}
	}
	return -1
}
