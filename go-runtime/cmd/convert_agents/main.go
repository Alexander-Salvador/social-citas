package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ovav/ovav/internal/convert"
)

// findRepoRoot walks up from wd looking for .ovav/ + (go.mod or go-runtime/go.mod).
// Returns the repo root path or an error if not found.
func findRepoRoot(wd string) (string, error) {
	repoRoot := wd
	for {
		hasGov := false
		if _, err := os.Stat(filepath.Join(repoRoot, ".ovav")); err == nil {
			hasGov = true
		}
		hasMod := false
		if _, err := os.Stat(filepath.Join(repoRoot, "go.mod")); err == nil {
			hasMod = true
		}
		if _, err := os.Stat(filepath.Join(repoRoot, "go-runtime", "go.mod")); err == nil {
			hasMod = true
		}
		// Require canonical agents dir to distinguish real root from go-runtime/ (which has .ovav/vault)
		hasAgents := false
		if _, err := os.Stat(filepath.Join(repoRoot, "ovav", "agents", "areas")); err == nil {
			hasAgents = true
		}
		if hasGov && hasMod && hasAgents {
			return repoRoot, nil
		}
		parent := filepath.Dir(repoRoot)
		if parent == repoRoot {
			return "", fmt.Errorf("could not find repo root")
		}
		repoRoot = parent
	}
}

// cleanOldOutput removes generated .md files from agentDir, preserving ovav.md.
func cleanOldOutput(agentDir string) error {
	entries, err := os.ReadDir(agentDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".md") && e.Name() != "ovav.md" {
			if err := os.Remove(filepath.Join(agentDir, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

// countGenerated counts area-, lead-, and team- prefixed entries.
func countGenerated(entries []fs.DirEntry) (areas, leads, teams int) {
	for _, e := range entries {
		switch {
		case len(e.Name()) > 5 && e.Name()[:5] == "area-":
			areas++
		case len(e.Name()) > 5 && e.Name()[:5] == "lead-":
			leads++
		case len(e.Name()) > 5 && e.Name()[:5] == "team-":
			teams++
		}
	}
	return
}

// generateTarget generates agents for a single CLI target.
func generateTarget(canonicalRoot, outputRoot string, target convert.Target, levelsOverride string) (int, int, int, error) {
	c, err := convert.GetConverter(target)
	if err != nil {
		return 0, 0, 0, err
	}

	agentDir := filepath.Join(outputRoot, c.OutputDir())
	if err := cleanOldOutput(agentDir); err != nil {
		return 0, 0, 0, fmt.Errorf("cleaning old output: %w", err)
	}

	if err := convert.GenerateAllWithFilter(canonicalRoot, target, outputRoot, levelsOverride); err != nil {
		return 0, 0, 0, err
	}

	entries, _ := os.ReadDir(agentDir)
	areas, leads, teams := countGenerated(entries)
	return areas, leads, teams, nil
}

func main() {
	wd, _ := os.Getwd()
	repoRoot, err := findRepoRoot(wd)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}

	canonicalRoot := filepath.Join(repoRoot, "ovav", "agents")
	outputRoot := repoRoot

	fmt.Printf("Converting canonical agents from %s\n", canonicalRoot)
	fmt.Printf("Output root: %s\n", outputRoot)

	// Parse flags: --target <name>, --levels <all|areas>
	targetFilter := ""
	levelsOverride := ""
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--target":
			if i+1 < len(args) {
				targetFilter = args[i+1]
				i++
			}
		case "--levels":
			if i+1 < len(args) {
				levelsOverride = args[i+1]
				i++
			}
		}
	}

	targets := convert.AvailableTargets()

	for _, target := range targets {
		if targetFilter != "" && string(target) != targetFilter {
			continue
		}

		areas, leads, teams, err := generateTarget(canonicalRoot, outputRoot, target, levelsOverride)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  ❌ %s: %v\n", target, err)
			continue
		}

		c, _ := convert.GetConverter(target)
		label := string(target)
		if levelsOverride == "all" {
			label += " (forced all)"
		} else if levelsOverride == "areas" {
			label += " (forced areas)"
		}
		fmt.Printf("  ✅ %s: %d areas, %d leads, %d teams → %s\n",
			label, areas, leads, teams, c.OutputDir())
	}

	fmt.Println("Done.")
}
