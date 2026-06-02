// Package isc defines ImageSetConfiguration types aligned with oc-mirror v2alpha1.
package isc

// ImageSetConfiguration is the root document written for oc-mirror -c.
// Top-level "mirror" holds platform, operators, etc. (single level, not nested mirror.mirror).
type ImageSetConfiguration struct {
	APIVersion  string `json:"apiVersion" yaml:"apiVersion"`
	Kind        string `json:"kind" yaml:"kind"`
	Mirror      Mirror `json:"mirror" yaml:"mirror"`
	ArchiveSize int64  `json:"archiveSize,omitempty" yaml:"archiveSize,omitempty"`
}

type Mirror struct {
	Platform         Platform   `json:"platform,omitempty" yaml:"platform,omitempty"`
	Operators        []Operator `json:"operators,omitempty" yaml:"operators,omitempty"`
	AdditionalImages []any      `json:"additionalImages,omitempty" yaml:"additionalImages,omitempty"`
}

type Platform struct {
	Graph         bool             `json:"graph,omitempty" yaml:"graph,omitempty"`
	Channels      []ReleaseChannel `json:"channels,omitempty" yaml:"channels,omitempty"`
	Architectures []string         `json:"architectures,omitempty" yaml:"architectures,omitempty"`
}

type ReleaseChannel struct {
	Name       string `json:"name" yaml:"name"`
	MinVersion string `json:"minVersion,omitempty" yaml:"minVersion,omitempty"`
	MaxVersion string `json:"maxVersion,omitempty" yaml:"maxVersion,omitempty"`
}

type Operator struct {
	Catalog  string            `json:"catalog" yaml:"catalog"`
	Packages []OperatorPackage `json:"packages,omitempty" yaml:"packages,omitempty"`
	Full     bool              `json:"full,omitempty" yaml:"full,omitempty"`
}

type OperatorPackage struct {
	Name           string            `json:"name" yaml:"name"`
	DefaultChannel string            `json:"defaultChannel,omitempty" yaml:"defaultChannel,omitempty"`
	Channels       []OperatorChannel `json:"channels,omitempty" yaml:"channels,omitempty"`
	MinVersion     string            `json:"minVersion,omitempty" yaml:"minVersion,omitempty"`
}

type OperatorChannel struct {
	Name       string `json:"name" yaml:"name"`
	MinVersion string `json:"minVersion,omitempty" yaml:"minVersion,omitempty"`
}

// DefaultImageSet returns an empty ISC with standard apiVersion/kind.
func DefaultImageSet() ImageSetConfiguration {
	return ImageSetConfiguration{
		APIVersion: "mirror.openshift.io/v2alpha1",
		Kind:       "ImageSetConfiguration",
		Mirror:     Mirror{},
	}
}
