package isc

import (
	"strings"
	"testing"
)

func TestMarshalYAML_listIndentUnderChannels(t *testing.T) {
	cfg := DefaultImageSet()
	cfg.Mirror.Operators = []Operator{{
		Catalog: "registry.example/index:v1",
		Packages: []OperatorPackage{{
			Name: "file-integrity-operator",
			Channels: []OperatorChannel{{
				Name:       "stable",
				MinVersion: "1.3.8",
			}},
		}},
	}}

	b, err := MarshalYAML(cfg)
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	want := `      channels:
      - name: stable
        minVersion: 1.3.8`
	if !strings.Contains(out, want) {
		t.Errorf("expected flush list under channels, got:\n%s", out)
	}
	if strings.Contains(out, "channels:\n        -") {
		t.Errorf("channels list should not be over-indented:\n%s", out)
	}
}

func TestMarshalYAML_platformChannels(t *testing.T) {
	cfg := DefaultImageSet()
	cfg.Mirror.Platform = Platform{
		Graph: true,
		Channels: []ReleaseChannel{{
			Name:       "stable-4.22",
			MinVersion: "4.22.0",
			MaxVersion: "4.22.0",
		}},
		Architectures: []string{"amd64"},
	}

	b, err := MarshalYAML(cfg)
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	want := `    channels:
    - name: stable-4.22
      minVersion: 4.22.0
      maxVersion: 4.22.0`
	if !strings.Contains(out, want) {
		t.Errorf("expected platform channel flush list, got:\n%s", out)
	}
}

func TestMarshalYAML_noNestedMirror(t *testing.T) {
	cfg := DefaultImageSet()
	b, err := MarshalYAML(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "mirror:\n  mirror:") {
		t.Errorf("nested mirror:\n%s", b)
	}
}
