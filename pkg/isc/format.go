package isc

import (
	"bytes"
	"fmt"
	"strings"
)

// MarshalYAML writes ImageSetConfiguration using oc-mirror list indentation:
// sequence items under channels/packages/operators start on the line below the key,
// aligned with the key (not extra-indented).
func MarshalYAML(cfg ImageSetConfiguration) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("kind: ImageSetConfiguration\n")
	b.WriteString("apiVersion: " + cfg.APIVersion + "\n")
	b.WriteString("mirror:\n")

	if hasPlatform(cfg.Mirror.Platform) {
		writePlatform(&b, cfg.Mirror.Platform)
	}
	if len(cfg.Mirror.Operators) > 0 {
		writeOperators(&b, cfg.Mirror.Operators)
	}
	if cfg.ArchiveSize > 0 {
		fmt.Fprintf(&b, "  archiveSize: %d\n", cfg.ArchiveSize)
	}

	return b.Bytes(), nil
}

func hasPlatform(p Platform) bool {
	return p.Graph || len(p.Channels) > 0 || len(p.Architectures) > 0
}

func writePlatform(b *bytes.Buffer, p Platform) {
	b.WriteString("  platform:\n")
	if len(p.Channels) > 0 {
		b.WriteString("    channels:\n")
		for _, ch := range p.Channels {
			writeReleaseChannel(b, "    ", ch)
		}
	}
	if p.Graph {
		b.WriteString("    graph: true\n")
	}
	if len(p.Architectures) > 0 {
		b.WriteString("    architectures:\n")
		for _, arch := range p.Architectures {
			fmt.Fprintf(b, "    - %s\n", arch)
		}
	}
}

func writeReleaseChannel(b *bytes.Buffer, listIndent string, ch ReleaseChannel) {
	fmt.Fprintf(b, "%s- name: %s\n", listIndent, ch.Name)
	fieldIndent := listIndent + "  "
	if ch.MinVersion != "" {
		fmt.Fprintf(b, "%sminVersion: %s\n", fieldIndent, ch.MinVersion)
	}
	if ch.MaxVersion != "" {
		fmt.Fprintf(b, "%smaxVersion: %s\n", fieldIndent, ch.MaxVersion)
	}
}

func writeOperators(b *bytes.Buffer, ops []Operator) {
	b.WriteString("  operators:\n")
	for _, op := range ops {
		fmt.Fprintf(b, "  - catalog: %s\n", op.Catalog)
		if op.Full {
			b.WriteString("    full: true\n")
		}
		if len(op.Packages) > 0 {
			b.WriteString("    packages:\n")
			for _, pkg := range op.Packages {
				writeOperatorPackage(b, pkg)
			}
		}
	}
}

func writeOperatorPackage(b *bytes.Buffer, pkg OperatorPackage) {
	b.WriteString("    - name: " + pkg.Name + "\n")
	if pkg.DefaultChannel != "" {
		fmt.Fprintf(b, "      defaultChannel: %s\n", pkg.DefaultChannel)
	}
	if len(pkg.Channels) > 0 {
		b.WriteString("      channels:\n")
		for _, ch := range pkg.Channels {
			writeOperatorChannel(b, "      ", ch)
		}
	} else if pkg.MinVersion != "" {
		fmt.Fprintf(b, "      minVersion: %s\n", pkg.MinVersion)
	}
}

func writeOperatorChannel(b *bytes.Buffer, listIndent string, ch OperatorChannel) {
	fmt.Fprintf(b, "%s- name: %s\n", listIndent, ch.Name)
	if ch.MinVersion != "" {
		fmt.Fprintf(b, "%s  minVersion: %s\n", listIndent, ch.MinVersion)
	}
}

// NormalizeYAMLListIndent is a fallback that adjusts yaml.v3 output for channel/package lists.
func NormalizeYAMLListIndent(raw []byte) []byte {
	lines := strings.Split(string(raw), "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if strings.HasSuffix(trimmed, "channels:") || strings.HasSuffix(trimmed, "packages:") ||
			strings.HasSuffix(trimmed, "architectures:") {
			out = append(out, line)
			keyIndent := len(line) - len(strings.TrimLeft(line, " "))
			wantPrefix := strings.Repeat(" ", keyIndent)
			for j := i + 1; j < len(lines); j++ {
				next := lines[j]
				if next == "" {
					out = append(out, next)
					i = j
					break
				}
				lead := next[:len(next)-len(strings.TrimLeft(next, " "))]
				if strings.HasPrefix(strings.TrimSpace(next), "- ") {
					rest := strings.TrimSpace(next[1:]) // drop leading spaces and -
					if strings.HasPrefix(next, wantPrefix+"  -") {
						out = append(out, wantPrefix+"-"+strings.TrimPrefix(strings.TrimSpace(next), "-"))
					} else {
						out = append(out, wantPrefix+"-"+strings.TrimSpace(next))
					}
					_ = rest
					i = j
					continue
				}
				if len(lead) <= keyIndent && !strings.HasPrefix(strings.TrimSpace(next), "-") {
					break
				}
				out = append(out, next)
				i = j
			}
			continue
		}
		out = append(out, line)
	}
	return []byte(strings.Join(out, "\n"))
}
