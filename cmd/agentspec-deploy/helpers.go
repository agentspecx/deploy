package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/agentspecx/agentspec/pkg/ir"
	"github.com/agentspecx/agentspec/pkg/parser"
	"github.com/agentspecx/agentspec/pkg/state"
)

// State backend flags.
var (
	stateBackend  string
	stateDSN      string
	stateBucket   string
	stateEndpoint string
)

func resolveFiles(args []string) ([]string, error) {
	if len(args) == 0 {
		args = []string{"."}
	}

	var files []string
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			return nil, fmt.Errorf("cannot access %s: %w", arg, err)
		}
		if info.IsDir() {
			matches, err := filepath.Glob(filepath.Join(arg, "*.ias"))
			if err != nil {
				return nil, err
			}
			files = append(files, matches...)
		} else {
			if strings.HasSuffix(arg, ".az") {
				return nil, fmt.Errorf("%s: .az files are no longer supported, run 'agentspec migrate' to convert to .ias", arg)
			}
			files = append(files, arg)
		}
	}
	return files, nil
}

func parseAndLower(files []string) (*ir.Document, error) {
	if len(files) == 0 {
		files, _ = resolveFiles(nil)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("no .ias files found")
	}

	input, err := os.ReadFile(files[0])
	if err != nil {
		return nil, err
	}

	f, parseErrs := parser.Parse(string(input), files[0])
	if parseErrs != nil {
		for _, e := range parseErrs {
			fmt.Fprintln(os.Stderr, e.Error())
		}
		return nil, fmt.Errorf("parse errors")
	}

	return ir.Lower(f)
}

func resolveBackendFromArgs(args []string) (state.Backend, string, error) {
	if stateBackend != "" {
		props := buildProps(stateBackend, stateDSN, stateBucket, stateEndpoint)
		b, err := state.New(stateBackend, props)
		return b, stateBackend, err
	}

	if len(args) > 0 {
		files, err := resolveFiles(args)
		if err == nil {
			doc, err := parseAndLower(files)
			if err == nil && doc.StateConfig != nil {
				b, err := state.New(doc.StateConfig.Type, doc.StateConfig.Properties)
				return b, doc.StateConfig.Type, err
			}
		}
	}

	b, err := state.New("local", map[string]string{"path": stateFile})
	return b, "local", err
}

func resolveStateBackend(doc *ir.Document) (state.Backend, error) {
	if stateBackend != "" {
		props := buildProps(stateBackend, stateDSN, stateBucket, stateEndpoint)
		return state.New(stateBackend, props)
	}

	if doc != nil && doc.StateConfig != nil {
		return state.New(doc.StateConfig.Type, doc.StateConfig.Properties)
	}

	return state.New("local", map[string]string{"path": stateFile})
}

func buildProps(backendType, dsn, bucket, endpoint string) map[string]string {
	props := make(map[string]string)
	switch backendType {
	case "local":
		if stateFile != defaultStateFile {
			props["path"] = stateFile
		}
	case "postgres":
		if dsn != "" {
			props["dsn"] = dsn
		}
	case "etcd":
		if dsn != "" {
			props["endpoints"] = dsn
		}
		if endpoint != "" {
			props["endpoints"] = endpoint
		}
	case "s3":
		if bucket != "" {
			props["bucket"] = bucket
		}
		if endpoint != "" {
			props["endpoint"] = endpoint
		}
	case "kubernetes":
		if strings.Contains(dsn, "/") {
			parts := strings.SplitN(dsn, "/", 2)
			props["namespace"] = parts[0]
			props["name"] = parts[1]
		}
	}
	return props
}
