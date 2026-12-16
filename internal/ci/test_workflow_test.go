package ci_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTestWorkflowContracts(t *testing.T) {
	root := repoRoot(t)
	testYMLPath := filepath.Join(root, ".github", "workflows", "test.yml")
	raw, err := os.ReadFile(testYMLPath)
	if err != nil {
		t.Fatalf("read test.yml: %v", err)
	}
	content := string(raw)

	for _, want := range []string{
		"fetch-depth: 0",
		"go vet ./...",
		".github/scripts/select-test-packages.sh",
		"go test -race",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("test.yml missing expected substring %q", want)
		}
	}
}

func setupSelectPackagesRepo(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	originDir := filepath.Join(tmp, "origin.git")
	workDir := filepath.Join(tmp, "work")

	runGit(t, tmp, "init", "--bare", "--initial-branch=main", originDir)
	runGit(t, tmp, "clone", originDir, workDir)
	runGit(t, workDir, "checkout", "-B", "main")
	runGit(t, workDir, "config", "user.name", "Test User")
	runGit(t, workDir, "config", "user.email", "test@example.com")

	writeRepoFile(t, workDir, "go.mod", "module example.com/test\n\ngo 1.22\n")
	writeRepoFile(t, workDir, "controller/foo/foo.go", "package foo\n")
	writeRepoFile(t, workDir, "internal/puzzle/p.go", "package puzzle\n")
	writeRepoFile(t, workDir, "proto/x.go", "package proto\n")
	writeRepoFile(t, workDir, "solver/registry/reg.go", "package registry\n")
	writeRepoFile(t, workDir, "solver/puzzles/all.go", "package puzzles\n")
	writeRepoFile(t, workDir, "solver/puzzles/y2015/day01.go", "package y2015\n")
	writeRepoFile(t, workDir, "solver/puzzles/y2026/day07.go", "package y2026\n")
	writeRepoFile(t, workDir, ".github/workflows/test.yml", "name: Test\n")

	commitAll(t, workDir, "initial commit")
	runGit(t, workDir, "push", "-u", "origin", "main")
	runGit(t, workDir, "checkout", "-b", "feature/change")
	return workDir
}

func runSelectTestPackages(t *testing.T, workDir, baseRef, diffMode string) []string {
	t.Helper()
	scriptPath := filepath.Join(repoRoot(t), ".github", "scripts", "select-test-packages.sh")
	cmd := exec.Command("bash", scriptPath)
	cmd.Dir = workDir
	cmd.Env = append(
		os.Environ(),
		"BASE_REF="+baseRef,
		"HEAD_REF=HEAD",
		"DIFF_MODE="+diffMode,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("select-test-packages.sh failed: %v\noutput:\n%s", err, string(out))
	}

	var pkgs []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			pkgs = append(pkgs, trimmed)
		}
	}
	return pkgs
}

func TestSelectTestPackagesScript(t *testing.T) {
	nonPuzzlePkgs := []string{
		"example.com/test/controller/foo",
		"example.com/test/internal/puzzle",
		"example.com/test/proto",
		"example.com/test/solver/puzzles",
		"example.com/test/solver/registry",
	}
	allPkgs := append(
		append([]string(nil), nonPuzzlePkgs...),
		"example.com/test/solver/puzzles/y2015",
		"example.com/test/solver/puzzles/y2026",
	)
	slices.Sort(nonPuzzlePkgs)
	slices.Sort(allPkgs)

	t.Run("non_solver_change_skips_puzzle_packages", func(t *testing.T) {
		workDir := setupSelectPackagesRepo(t)
		writeRepoFile(t, workDir, "controller/foo/foo.go", "package foo\n// updated\n")
		writeRepoFile(t, workDir, ".github/workflows/test.yml", "name: Test Updated\n")
		commitAll(t, workDir, "update controller and workflow")

		got := runSelectTestPackages(t, workDir, "origin/main", "triple")
		if !slices.Equal(got, nonPuzzlePkgs) {
			t.Fatalf("got %v, want %v", got, nonPuzzlePkgs)
		}
	})

	t.Run("single_year_puzzle_change_includes_only_that_year", func(t *testing.T) {
		workDir := setupSelectPackagesRepo(t)
		writeRepoFile(t, workDir, "solver/puzzles/y2026/day07.go", "package y2026\n// updated\n")
		commitAll(t, workDir, "update 2026 day07")

		want := append(append([]string(nil), nonPuzzlePkgs...), "example.com/test/solver/puzzles/y2026")
		slices.Sort(want)

		got := runSelectTestPackages(t, workDir, "origin/main", "triple")
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("multi_year_puzzle_change_includes_both_years", func(t *testing.T) {
		workDir := setupSelectPackagesRepo(t)
		writeRepoFile(t, workDir, "solver/puzzles/y2015/day01.go", "package y2015\n// updated\n")
		writeRepoFile(t, workDir, "solver/puzzles/y2026/day07.go", "package y2026\n// updated\n")
		commitAll(t, workDir, "update 2015 and 2026")

		got := runSelectTestPackages(t, workDir, "origin/main", "triple")
		if !slices.Equal(got, allPkgs) {
			t.Fatalf("got %v, want %v", got, allPkgs)
		}
	})

	sharedTriggers := []struct {
		name string
		path string
		body string
	}{
		{name: "solver_registry", path: "solver/registry/reg.go", body: "package registry\n// updated\n"},
		{name: "solver_puzzles_root", path: "solver/puzzles/all.go", body: "package puzzles\n// updated\n"},
		{name: "go_mod", path: "go.mod", body: "module example.com/test\n\ngo 1.22\n// comment\n"},
		{name: "proto", path: "proto/x.go", body: "package proto\n// updated\n"},
		{name: "internal_puzzle", path: "internal/puzzle/p.go", body: "package puzzle\n// updated\n"},
	}
	for _, tc := range sharedTriggers {
		t.Run("shared_change_runs_all_"+tc.name, func(t *testing.T) {
			workDir := setupSelectPackagesRepo(t)
			writeRepoFile(t, workDir, tc.path, tc.body)
			commitAll(t, workDir, "update "+tc.name)

			got := runSelectTestPackages(t, workDir, "origin/main", "triple")
			if !slices.Equal(got, allPkgs) {
				t.Fatalf("got %v, want %v", got, allPkgs)
			}
		})
	}

	t.Run("push_double_dot_diff_and_failsafe_base_refs", func(t *testing.T) {
		workDir := setupSelectPackagesRepo(t)
		baseSHA := strings.TrimSpace(runGit(t, workDir, "rev-parse", "HEAD"))
		writeRepoFile(t, workDir, "controller/foo/foo.go", "package foo\n// push edit\n")
		commitAll(t, workDir, "push edit")

		gotDouble := runSelectTestPackages(t, workDir, baseSHA, "double")
		if !slices.Equal(gotDouble, nonPuzzlePkgs) {
			t.Fatalf("double-dot got %v, want %v", gotDouble, nonPuzzlePkgs)
		}

		for _, badBase := range []string{"", "0000000000000000000000000000000000000000", "nonexistent-ref"} {
			gotFallback := runSelectTestPackages(t, workDir, badBase, "double")
			if !slices.Equal(gotFallback, allPkgs) {
				t.Fatalf("fallback for %q got %v, want %v", badBase, gotFallback, allPkgs)
			}
		}
	})

	t.Run("deleted_puzzle_package_is_not_emitted", func(t *testing.T) {
		workDir := setupSelectPackagesRepo(t)
		runGit(t, workDir, "rm", "solver/puzzles/y2015/day01.go")
		commitAll(t, workDir, "remove y2015")

		got := runSelectTestPackages(t, workDir, "origin/main", "triple")
		if !slices.Equal(got, nonPuzzlePkgs) {
			t.Fatalf("got %v, want %v", got, nonPuzzlePkgs)
		}
	})
}
