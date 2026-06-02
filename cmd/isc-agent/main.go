package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/muhammedaslamvk/isc-agent/pkg/cluster"
	"github.com/muhammedaslamvk/isc-agent/pkg/generate"
	"github.com/muhammedaslamvk/isc-agent/pkg/isc"
	"github.com/muhammedaslamvk/isc-agent/pkg/kube"
)

func main() {
	if err := newRoot().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "isc-agent",
		Short: "Generate oc-mirror ImageSetConfiguration for installed operators (platform optional)",
	}
	root.AddCommand(newGenerateCmd())
	return root
}

func newGenerateCmd() *cobra.Command {
	var (
		outFile          string
		kubeconfig       string
		contextName      string
		fromDir          string
		headsOnly        bool
		includePlatform  bool
		skipNS           []string
		printWarnings    bool
		printSkipped     bool
	)

	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Build ImageSetConfiguration for installed operators (use --include-platform for OCP release)",
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := cluster.DefaultGenerateOptions()
			opts.PinVersion = !headsOnly
			opts.HeadsOnly = headsOnly
			opts.IncludePlatform = includePlatform
			if len(skipNS) > 0 {
				opts.SkipNamespaces = make(map[string]struct{})
				for _, ns := range skipNS {
					opts.SkipNamespaces[ns] = struct{}{}
				}
			}

			var snap cluster.Snapshot
			var err error

			if fromDir != "" {
				snap, err = loadFromDir(fromDir)
			} else {
				f := &kube.Fetcher{OC: "oc", Kubeconfig: kubeconfig, Context: contextName}
				snap, err = f.Snapshot(cmd.Context())
			}
			if err != nil {
				return err
			}

			res := generate.FromSnapshot(snap, opts)
			data, err := isc.MarshalYAML(res.Config)
			if err != nil {
				return err
			}

			if outFile == "" || outFile == "-" {
				fmt.Fprint(cmd.OutOrStdout(), string(data))
			} else {
				if err := os.WriteFile(outFile, data, 0o644); err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "wrote %s\n", outFile)
			}

			if printWarnings {
				for _, w := range res.Warnings {
					fmt.Fprintf(cmd.ErrOrStderr(), "WARN: %s\n", w)
				}
			}
			if printSkipped {
				for _, s := range res.Skipped {
					fmt.Fprintf(cmd.ErrOrStderr(), "SKIP: %s\n", s)
				}
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "operators: %d catalog(s), %d install(s) considered\n",
				len(res.Config.Mirror.Operators), len(res.Installs))
			return nil
		},
	}

	cmd.Flags().StringVarP(&outFile, "output", "o", "-", "output file (- for stdout)")
	cmd.Flags().StringVar(&kubeconfig, "kubeconfig", "", "kubeconfig path")
	cmd.Flags().StringVar(&contextName, "context", "", "kube context")
	cmd.Flags().StringVar(&fromDir, "from-dir", "", "offline mode: directory with sub.json, csv.json, catalogsource.json, clusterversion.json")
	cmd.Flags().BoolVar(&headsOnly, "heads-only", false, "do not pin minVersion to installed CSV version")
	cmd.Flags().BoolVar(&includePlatform, "include-platform", false, "include mirror.platform (OCP release channel with minVersion and maxVersion from cluster)")
	cmd.Flags().StringSliceVar(&skipNS, "skip-namespace", nil, "exclude subscriptions in namespace (repeatable)")
	cmd.Flags().BoolVar(&printWarnings, "print-warnings", true, "print warnings to stderr")
	cmd.Flags().BoolVar(&printSkipped, "print-skipped", false, "print skipped subscriptions to stderr")

	return cmd
}

func loadFromDir(dir string) (cluster.Snapshot, error) {
	read := func(name string) []byte {
		b, err := os.ReadFile(dir + "/" + name)
		if err != nil {
			return nil
		}
		return b
	}
	return kube.LoadSnapshotFromFiles(
		read("sub.json"),
		read("csv.json"),
		read("catalogsource.json"),
		read("clusterversion.json"),
	)
}
