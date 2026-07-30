package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/verifydream/configdiff/diff"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: configdiff <file1> <file2> [--ci]\n")
		fmt.Fprintf(os.Stderr, "Compares Docker Compose, K8s YAML, or Terraform HCL files semantically.\n")
		os.Exit(2)
	}

	file1 := os.Args[1]
	file2 := os.Args[2]
	ciMode := false
	for _, arg := range os.Args[3:] {
		if arg == "--ci" {
			ciMode = true
		}
	}

	results, err := diff.Compare(file1, file2)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	if len(results) == 0 {
		fmt.Println("✓ Configs are identical")
		os.Exit(0)
	}

	hasBreaking := false
	for _, r := range results {
		fmt.Println(r.FormatTerminal())
		if r.Severity == diff.Breaking {
			hasBreaking = true
		}
	}

	fmt.Printf("\n%s\n", summary(results))

	if ciMode && hasBreaking {
		os.Exit(1)
	}
}

func summary(results []diff.Change) string {
	var safe, moderate, breaking int
	for _, r := range results {
		switch r.Severity {
		case diff.Safe:
			safe++
		case diff.Moderate:
			moderate++
		case diff.Breaking:
			breaking++
		}
	}
	parts := []string{}
	if safe > 0 {
		parts = append(parts, fmt.Sprintf("%d safe", safe))
	}
	if moderate > 0 {
		parts = append(parts, fmt.Sprintf("%d moderate", moderate))
	}
	if breaking > 0 {
		parts = append(parts, fmt.Sprintf("%d BREAKING", breaking))
	}
	return fmt.Sprintf("Total: %d changes (%s)", len(results), strings.Join(parts, ", "))
}
