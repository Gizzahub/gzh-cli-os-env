package osenv

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/spf13/cobra"
)

func TestCLIOutputPolicy(t *testing.T) {
	root := NewRootCmd()
	cli.DeclareCobraBuiltins(root)
	if err := cli.ValidateOutputTree(root); err != nil {
		t.Fatal(err)
	}
	missing := &cobra.Command{Use: "unclassified-output", Hidden: true}
	root.AddCommand(missing)
	defer root.RemoveCommand(missing)
	if cli.ValidateOutputTree(root) == nil {
		t.Fatal("unclassified hidden command accepted")
	}
}

func TestDocumentConflictBeforeExecution(t *testing.T) {
	root := NewRootCmd()
	root.SilenceErrors = true
	root.SetArgs([]string{"detect", "--json", "--summary", "--full"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "--summary") {
		t.Fatalf("conflicting selections: %v", err)
	}
}

func TestEmbeddedOutput(t *testing.T) {
	host := &cobra.Command{Use: "host"}
	cli.DeclareTextOutput(host)
	cli.AddGlobalV2Flags(host, &cli.GlobalFlags{})
	host.AddCommand(NewEmbeddedCmd())
	if err := cli.ValidateOutputTree(host); err != nil {
		t.Fatal(err)
	}
}

func TestDetectDocuments(t *testing.T) {
	var expected map[string]any
	for _, args := range [][]string{{"--json"}, {"--json", "--compact"}, {"--summary"}, {"--llm"}} {
		root := NewRootCmd()
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetArgs(append([]string{"detect"}, args...))
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil || doc["os"] == nil || doc["desktop"] == nil {
			t.Fatalf("%q: %v", out.String(), err)
		}
		if expected == nil {
			expected = doc
		}
		if !reflect.DeepEqual(expected, doc) {
			t.Fatalf("detect changed: %v vs %v", expected, doc)
		}
		compact := args[0] == "--llm" || len(args) > 1
		if (strings.Count(out.String(), "\n") == 1) != compact {
			t.Fatal(out.String())
		}
	}
}
