// Package main is the entry point for the agentspec-deploy binary.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

// Global flags.
var (
	stateFile     string
	verbose       bool
	noColor       bool
	correlationID string
)

const defaultStateFile = ".agentspec.state.json"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "agentspec-deploy",
		Short: "AgentSpec deploy and packaging tool",
		Long: `AgentSpec Deploy manages the deployment lifecycle for IntentLang agents.
It handles planning, applying, packaging, publishing, and rollback operations.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().StringVar(&stateFile, "state-file", defaultStateFile, "Path to state file")
	root.PersistentFlags().BoolVar(&verbose, "verbose", false, "Enable verbose output")
	root.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable colored output")
	root.PersistentFlags().StringVar(&correlationID, "correlation-id", "", "Set explicit correlation ID")
	root.PersistentFlags().StringVar(&stateBackend, "state-backend", "", "Override state backend type (local, kubernetes, etcd, postgres, s3)")
	root.PersistentFlags().StringVar(&stateDSN, "state-dsn", "", "Backend DSN (postgres, etcd endpoints)")
	root.PersistentFlags().StringVar(&stateBucket, "state-bucket", "", "S3 bucket name")
	root.PersistentFlags().StringVar(&stateEndpoint, "state-endpoint", "", "Custom endpoint (S3-compatible, etcd)")

	root.AddCommand(newVersionCmd())
	root.AddCommand(newApplyCmd())
	root.AddCommand(newPlanCmd())
	root.AddCommand(newDiffCmd())
	root.AddCommand(newDestroyCmd())
	root.AddCommand(newRollbackCmd())
	root.AddCommand(newPackageCmd())
	root.AddCommand(newPublishCmd())
	root.AddCommand(newInstallCmd())
	root.AddCommand(newExportCmd())

	return root
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("agentspec-deploy %s (commit: %s, built: %s)\n", version, commit, date)
		},
	}
}

// resolveCompileInputs resolves .ias file arguments, expanding directories.
func resolveCompileInputs(args []string) ([]string, error) {
	var files []string
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			return nil, fmt.Errorf("cannot access %q: %w", arg, err)
		}

		if info.IsDir() {
			entries, err := os.ReadDir(arg)
			if err != nil {
				return nil, fmt.Errorf("reading directory %q: %w", arg, err)
			}
			for _, e := range entries {
				if !e.IsDir() && filepath.Ext(e.Name()) == ".ias" {
					files = append(files, filepath.Join(arg, e.Name()))
				}
			}
		} else {
			files = append(files, arg)
		}
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no .ias files found in the specified paths")
	}
	return files, nil
}

func main() {
	root := newRootCmd()
	if err := root.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
