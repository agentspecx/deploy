package main

import (
	"fmt"
	"os"

	"github.com/agentspecx/agentspec/pkg/state"
	"github.com/agentspecx/deploy/internal/plan"
	"github.com/spf13/cobra"
)

func newPlanCmd() *cobra.Command {
	var (
		target string
		env    string
		format string
		out    string
	)

	cmd := &cobra.Command{
		Use:   "plan",
		Short: "Show what changes would be made without applying",
		RunE: func(cmd *cobra.Command, args []string) error {
			if env != "" {
				return fmt.Errorf("--env is not yet implemented; environment overlays will be available in a future release")
			}

			files, err := resolveFiles(args)
			if err != nil {
				return err
			}

			doc, err := parseAndLower(files)
			if err != nil {
				return err
			}

			backend, err := resolveStateBackend(doc)
			if err != nil {
				return fmt.Errorf("resolving state backend: %w", err)
			}
			if c, ok := backend.(state.Closer); ok {
				defer func() { _ = c.Close() }()
			}
			current, err := backend.Load()
			if err != nil {
				return fmt.Errorf("loading state: %w", err)
			}

			binding, _ := plan.ResolveBinding(doc.Bindings, target)

			p := plan.ComputePlan(doc.Resources, current)
			if binding != nil {
				p.TargetBinding = binding.Adapter + " (binding " + fmt.Sprintf("%q", binding.Name) + ")"
			}

			var output string
			switch format {
			case "json":
				output, err = plan.FormatJSON(p)
				if err != nil {
					return err
				}
			default:
				output = plan.FormatText(p)
			}

			if out != "" {
				if err := os.WriteFile(out, []byte(output), 0644); err != nil {
					return err
				}
			} else {
				fmt.Print(output)
			}

			if p.HasChanges {
				os.Exit(2)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&target, "target", "", "Binding name")
	cmd.Flags().StringVar(&env, "env", "", "Environment name")
	cmd.Flags().StringVar(&format, "format", "text", "Output format (text|json)")
	cmd.Flags().StringVar(&out, "out", "", "Write plan to file")

	return cmd
}

// parseAndLower is defined in helpers.go
