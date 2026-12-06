package ci_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	return root
}

func TestWorkflowFilesHygiene(t *testing.T) {
	root := repoRoot(t)
	workflowsDir := filepath.Join(root, ".github", "workflows")

	entries, err := os.ReadDir(workflowsDir)
	if err != nil {
		t.Fatalf("read workflows dir: %v", err)
	}

	rubyPath, rubyErr := exec.LookPath("ruby")
	selfHostedWord := "self-" + "hosted"

	var foundWorkflows []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".yml") && !strings.HasSuffix(name, ".yaml") {
			continue
		}
		fullPath := filepath.Join(workflowsDir, name)
		foundWorkflows = append(foundWorkflows, fullPath)

		raw, err := os.ReadFile(fullPath)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		content := string(raw)
		if strings.TrimSpace(content) == "" {
			t.Errorf("%s is empty", name)
		}
		if strings.Contains(content, "\t") {
			t.Errorf("%s contains invalid tab character", name)
		}
		for i, line := range strings.Split(content, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "runs-on:") && strings.Contains(strings.ToLower(trimmed), selfHostedWord) {
				t.Errorf("%s:%d uses forbidden %s runner: %s", name, i+1, selfHostedWord, trimmed)
			}
		}

		if rubyErr == nil {
			cmd := exec.Command(rubyPath, "-ryaml", "-e", "YAML.load_file(ARGV[0])", fullPath)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("ruby YAML parse failed for %s: %v\n%s", name, err, string(out))
			}
		}
	}

	if len(foundWorkflows) == 0 {
		t.Fatal("no workflow files found")
	}

	validatePRPath := filepath.Join(workflowsDir, "validate-pr.yml")
	validatePRRaw, err := os.ReadFile(validatePRPath)
	if err != nil {
		t.Fatalf("read validate-pr.yml: %v", err)
	}
	validatePRContent := string(validatePRRaw)
	for _, want := range []string{
		"name: Validate PR",
		"pull_request",
		"validate-pr",
		"runs-on: ubuntu-latest",
		".github/scripts/validate-pr.sh",
	} {
		if !strings.Contains(validatePRContent, want) {
			t.Errorf("validate-pr.yml missing expected substring %q", want)
		}
	}

	automergePath := filepath.Join(workflowsDir, "automerge.yml")
	automergeRaw, err := os.ReadFile(automergePath)
	if err != nil {
		t.Fatalf("read automerge.yml: %v", err)
	}
	automergeContent := string(automergeRaw)
	for _, want := range []string{
		"workflow_run:",
		`"Validate PR"`,
		"completed",
		"runs-on: ubuntu-latest",
		"github.event.workflow_run.event == 'pull_request' && github.event.workflow_run.conclusion == 'success'",
		"validate-pr",
		"test",
		"--auto --squash",
		"--squash",
	} {
		if !strings.Contains(automergeContent, want) {
			t.Errorf("automerge.yml missing expected substring %q", want)
		}
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("git %v in %s failed: %v\nstdout: %s\nstderr: %s", args, dir, err, stdout.String(), stderr.String())
	}
	return stdout.String()
}

func writeRepoFile(t *testing.T, repoDir, relPath, content string) {
	t.Helper()
	full := filepath.Join(repoDir, relPath)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(full), err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func setupTempRepo(t *testing.T, branchName string) string {
	t.Helper()
	tmp := t.TempDir()
	originDir := filepath.Join(tmp, "origin.git")
	workDir := filepath.Join(tmp, "work")

	runGit(t, tmp, "init", "--bare", "--initial-branch=main", originDir)
	runGit(t, tmp, "clone", originDir, workDir)
	runGit(t, workDir, "checkout", "-B", "main")
	runGit(t, workDir, "config", "user.name", "Test User")
	runGit(t, workDir, "config", "user.email", "test@example.com")

	selfHostedWord := "self-" + "hosted"
	baseTestYML := "name: Test\non:\n  pull_request:\n    branches: [main]\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - run: |\n          echo \"::error::" + selfHostedWord + " runners are prohibited\"\n"
	baseProse := "<article><h2>--- Day " + "1: Not Quite Lisp ---</h2></article>\n"

	writeRepoFile(t, workDir, "go.mod", "module example.com/test\n\ngo 1.22\n")
	writeRepoFile(t, workDir, ".github/workflows/test.yml", baseTestYML)
	writeRepoFile(t, workDir, "solver/puzzles/all.go", "package puzzles\n")
	writeRepoFile(t, workDir, "controller/main.go", "package main\n\nfunc main() {}\n")
	writeRepoFile(t, workDir, "controller/aoc/testdata/existing.html", baseProse)
	writeRepoFile(t, workDir, "docs/existing.txt", "--- Day "+"1: Existing Base Prose ---\n")

	runGit(t, workDir, "add", "-A")
	runGit(t, workDir, "commit", "-m", "initial commit")
	runGit(t, workDir, "push", "-u", "origin", "main")
	runGit(t, workDir, "checkout", "-b", branchName)

	return workDir
}

func commitAll(t *testing.T, workDir, msg string) {
	t.Helper()
	runGit(t, workDir, "add", "-A")
	runGit(t, workDir, "commit", "-m", msg)
}

func runValidatePR(t *testing.T, workDir string, envMap map[string]string) (string, error) {
	t.Helper()
	scriptPath := filepath.Join(repoRoot(t), ".github", "scripts", "validate-pr.sh")
	cmd := exec.Command("bash", scriptPath)
	cmd.Dir = workDir

	env := append([]string{}, os.Environ()...)
	defaults := map[string]string{
		"REPO_FULL_NAME":         "brotherlogic/adventofcode-agentic",
		"PR_HEAD_REPO_FULL_NAME": "brotherlogic/adventofcode-agentic",
		"PR_AUTHOR":              "brotherlogic-automation",
		"PR_HEAD_REF":            "solver/y2015-day02-part1",
		"PR_BASE_REF":            "main",
	}
	for k, v := range envMap {
		defaults[k] = v
	}
	for k, v := range defaults {
		env = append(env, k+"="+v)
	}
	cmd.Env = env

	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestValidatePRScript(t *testing.T) {
	t.Run("fork_and_untrusted_author_rejection", func(t *testing.T) {
		cases := []struct {
			name string
			env  map[string]string
		}{
			{
				name: "fork_repo_trusted_author",
				env: map[string]string{
					"PR_HEAD_REPO_FULL_NAME": "attacker/adventofcode-agentic",
					"PR_AUTHOR":              "brotherlogic",
					"PR_HEAD_REF":            "solver/y2015-day02-part1",
				},
			},
			{
				name: "empty_head_repo",
				env: map[string]string{
					"PR_HEAD_REPO_FULL_NAME": "",
					"PR_AUTHOR":              "brotherlogic",
					"PR_HEAD_REF":            "solver/y2015-day02-part1",
				},
			},
			{
				name: "untrusted_author_same_repo",
				env: map[string]string{
					"PR_HEAD_REPO_FULL_NAME": "brotherlogic/adventofcode-agentic",
					"PR_AUTHOR":              "external-user",
					"PR_HEAD_REF":            "solver/y2015-day02-part1",
				},
			},
			{
				name: "empty_author",
				env: map[string]string{
					"PR_HEAD_REPO_FULL_NAME": "brotherlogic/adventofcode-agentic",
					"PR_AUTHOR":              "",
					"PR_HEAD_REF":            "solver/y2015-day02-part1",
				},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				workDir := setupTempRepo(t, "solver/y2015-day02-part1")
				writeRepoFile(t, workDir, "solver/puzzles/y2015/day02.go", "package y2015\n")
				commitAll(t, workDir, "valid solver change")

				out, err := runValidatePR(t, workDir, tc.env)
				if err == nil {
					t.Fatalf("expected failure for %s, got pass:\n%s", tc.name, out)
				}
			})
		}
	})

	t.Run("fail_closed_pr_classification", func(t *testing.T) {
		t.Run("brotherlogic_solver_branch_is_solver", func(t *testing.T) {
			workDir := setupTempRepo(t, "solver/y2015-day02-part1")
			writeRepoFile(t, workDir, "solver/puzzles/y2015/day02.go", "package y2015\n")
			commitAll(t, workDir, "solver change")

			out, err := runValidatePR(t, workDir, map[string]string{
				"PR_AUTHOR":   "brotherlogic",
				"PR_HEAD_REF": "solver/y2015-day02-part1",
			})
			if err != nil {
				t.Fatalf("expected pass, got err: %v\n%s", err, out)
			}
			if !strings.Contains(out, "PR classification: solver") {
				t.Fatalf("expected solver classification in output:\n%s", out)
			}

			writeRepoFile(t, workDir, "controller/main.go", "package main\nfunc main() { println(1) }\n")
			commitAll(t, workDir, "out of bounds change")

			out, err = runValidatePR(t, workDir, map[string]string{
				"PR_AUTHOR":   "brotherlogic",
				"PR_HEAD_REF": "solver/y2015-day02-part1",
			})
			if err == nil {
				t.Fatalf("expected solver classification to reject controller edit:\n%s", out)
			}
		})

		t.Run("brotherlogic_automation_solver_branch_is_solver", func(t *testing.T) {
			workDir := setupTempRepo(t, "solver/y2015-day02-part1")
			writeRepoFile(t, workDir, "solver/puzzles/y2015/day02.go", "package y2015\n")
			commitAll(t, workDir, "solver change")

			out, err := runValidatePR(t, workDir, map[string]string{
				"PR_AUTHOR":   "brotherlogic-automation",
				"PR_HEAD_REF": "solver/y2015-day02-part1",
			})
			if err != nil {
				t.Fatalf("expected pass, got err: %v\n%s", err, out)
			}
			if !strings.Contains(out, "PR classification: solver") {
				t.Fatalf("expected solver classification in output:\n%s", out)
			}
		})

		t.Run("brotherlogic_automation_non_sub_issue_is_fail_closed_solver", func(t *testing.T) {
			workDir := setupTempRepo(t, "feature/other")
			writeRepoFile(t, workDir, "controller/main.go", "package main\nfunc main() { println(1) }\n")
			commitAll(t, workDir, "non-solver change on feature/other")

			out, err := runValidatePR(t, workDir, map[string]string{
				"PR_AUTHOR":   "brotherlogic-automation",
				"PR_HEAD_REF": "feature/other",
			})
			if err == nil {
				t.Fatalf("expected fail-closed solver classification to reject controller edit:\n%s", out)
			}

			workDir2 := setupTempRepo(t, "feature/other")
			writeRepoFile(t, workDir2, "solver/puzzles/y2015/day02.go", "package y2015\n")
			commitAll(t, workDir2, "solver change on feature/other")

			out2, err2 := runValidatePR(t, workDir2, map[string]string{
				"PR_AUTHOR":   "brotherlogic-automation",
				"PR_HEAD_REF": "feature/other",
			})
			if err2 != nil {
				t.Fatalf("expected solver-only edit on feature/other to pass, got err: %v\n%s", err2, out2)
			}
			if !strings.Contains(out2, "PR classification: solver") {
				t.Fatalf("expected solver classification in output:\n%s", out2)
			}
		})

		t.Run("brotherlogic_automation_sub_issue_is_infra", func(t *testing.T) {
			workDir := setupTempRepo(t, "feature/sub_issue_public_88")
			writeRepoFile(t, workDir, "controller/main.go", "package main\nfunc main() { println(1) }\n")
			writeRepoFile(t, workDir, ".github/workflows/extra.yml", "name: Extra\non: push\njobs:\n  build:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo ok\n")
			commitAll(t, workDir, "infra sub_issue change")

			out, err := runValidatePR(t, workDir, map[string]string{
				"PR_AUTHOR":   "brotherlogic-automation",
				"PR_HEAD_REF": "feature/sub_issue_public_88",
			})
			if err != nil {
				t.Fatalf("expected infra pass, got err: %v\n%s", err, out)
			}
			if !strings.Contains(out, "PR classification: infra") {
				t.Fatalf("expected infra classification in output:\n%s", out)
			}
		})

		t.Run("brotherlogic_infra_branch_is_infra", func(t *testing.T) {
			workDir := setupTempRepo(t, "infra/ci-cleanup")
			writeRepoFile(t, workDir, "controller/main.go", "package main\nfunc main() { println(1) }\n")
			commitAll(t, workDir, "infra change by owner")

			out, err := runValidatePR(t, workDir, map[string]string{
				"PR_AUTHOR":   "brotherlogic",
				"PR_HEAD_REF": "infra/ci-cleanup",
			})
			if err != nil {
				t.Fatalf("expected infra pass, got err: %v\n%s", err, out)
			}
			if !strings.Contains(out, "PR classification: infra") {
				t.Fatalf("expected infra classification in output:\n%s", out)
			}
		})
	})

	t.Run("solver_path_and_filetype_gate", func(t *testing.T) {
		t.Run("valid_go_and_test_go_under_solver_puzzles", func(t *testing.T) {
			workDir := setupTempRepo(t, "solver/y2015-day02-part1")
			writeRepoFile(t, workDir, "solver/puzzles/y2015/day02.go", "package y2015\n")
			writeRepoFile(t, workDir, "solver/puzzles/y2015/day02_test.go", "package y2015\n")
			writeRepoFile(t, workDir, "solver/puzzles/all.go", "package puzzles\n// updated\n")
			commitAll(t, workDir, "valid solver files")

			out, err := runValidatePR(t, workDir, nil)
			if err != nil {
				t.Fatalf("expected valid solver PR to pass, got err: %v\n%s", err, out)
			}
		})

		badCases := []struct {
			name   string
			mutate func(t *testing.T, workDir string)
		}{
			{
				name: "edit_outside_solver_puzzles",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "controller/main.go", "package main\nfunc main() { println(2) }\n")
				},
			},
			{
				name: "add_outside_alongside_valid_solver_go",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/day02.go", "package y2015\n")
					writeRepoFile(t, workDir, "README.md", "# tampered\n")
				},
			},
			{
				name: "delete_outside_solver_puzzles",
				mutate: func(t *testing.T, workDir string) {
					runGit(t, workDir, "rm", "controller/main.go")
				},
			},
			{
				name: "rename_from_outside_into_solver_puzzles",
				mutate: func(t *testing.T, workDir string) {
					runGit(t, workDir, "mv", "controller/main.go", "solver/puzzles/moved.go")
				},
			},
			{
				name: "rename_from_inside_solver_puzzles_to_outside",
				mutate: func(t *testing.T, workDir string) {
					runGit(t, workDir, "mv", "solver/puzzles/all.go", "moved.go")
				},
			},
			{
				name: "non_go_file_inside_solver_puzzles",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/notes.md", "notes\n")
				},
			},
			{
				name: "go_file_inside_solver_puzzles_testdata",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/testdata/helper.go", "package testdata\n")
				},
			},
		}

		for _, tc := range badCases {
			t.Run(tc.name, func(t *testing.T) {
				workDir := setupTempRepo(t, "solver/y2015-day02-part1")
				tc.mutate(t, workDir)
				commitAll(t, workDir, tc.name)

				out, err := runValidatePR(t, workDir, nil)
				if err == nil {
					t.Fatalf("expected solver gate to fail for %s, got pass:\n%s", tc.name, out)
				}
			})
		}
	})

	t.Run("offline_leak_and_runner_hygiene_checks", func(t *testing.T) {
		infraEnv := map[string]string{
			"PR_AUTHOR":   "brotherlogic-automation",
			"PR_HEAD_REF": "feature/sub_issue_public_88",
		}
		selfHostedWord := "self-" + "hosted"

		failCases := []struct {
			name   string
			mutate func(t *testing.T, workDir string)
		}{
			{
				name: "tracked_devcontainer_env_auth",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, ".devcontainer/.env.auth", "AOC_SESSION=dummy\n")
				},
			},
			{
				name: "raw_64_hex_session_cookie",
				mutate: func(t *testing.T, workDir string) {
					cookie := "session=" + strings.Repeat("a", 64)
					writeRepoFile(t, workDir, "controller/leak.txt", cookie+"\n")
				},
			},
			{
				name: "raw_96_hex_mixed_case_session_cookie",
				mutate: func(t *testing.T, workDir string) {
					cookie := "session=" + strings.Repeat("aB09", 24)
					writeRepoFile(t, workDir, "controller/leak.txt", cookie+"\n")
				},
			},
			{
				name: "workflow_inline_self_hosted_runner",
				mutate: func(t *testing.T, workDir string) {
					yml := "name: Bad\non: push\njobs:\n  bad:\n    runs-on: " + selfHostedWord + "\n    steps:\n      - run: echo hi\n"
					writeRepoFile(t, workDir, ".github/workflows/bad.yml", yml)
				},
			},
			{
				name: "workflow_multiline_self_hosted_runner",
				mutate: func(t *testing.T, workDir string) {
					yml := "name: Bad\non: push\njobs:\n  bad:\n    runs-on:\n      - " + selfHostedWord + "\n    steps:\n      - run: echo hi\n"
					writeRepoFile(t, workDir, ".github/workflows/bad.yaml", yml)
				},
			},
			{
				name: "solver_puzzles_input_txt",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/input.txt", "(((\n")
				},
			},
			{
				name: "solver_puzzles_input_in",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/day01.in", "(((\n")
				},
			},
			{
				name: "solver_puzzles_input_input",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/day01.input", "(((\n")
				},
			},
			{
				name: "solver_puzzles_input_dat",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/day01.dat", "(((\n")
				},
			},
			{
				name: "solver_puzzles_testdata_txt",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/testdata/sample.txt", "(((\n")
				},
			},
			{
				name: "solver_puzzles_testdata_go",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/testdata/helper.go", "package testdata\n")
				},
			},
			{
				name: "aoc_prose_day_marker",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/day02.go", "package y2015\n// --- Day "+"1: Not Quite Lisp ---\n")
				},
			},
			{
				name: "aoc_prose_part_two_marker",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "solver/puzzles/y2015/day02.go", "package y2015\n// --- Part "+"Two ---\n")
				},
			},
			{
				name: "aoc_prose_puzzle_answer_marker",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "docs/answer.txt", "Your puzzle "+"answer was 42.\n")
				},
			},
			{
				name: "aoc_prose_identify_yourself_marker",
				mutate: func(t *testing.T, workDir string) {
					writeRepoFile(t, workDir, "docs/auth.txt", "To play, please "+"identify yourself.\n")
				},
			},
		}

		for _, tc := range failCases {
			t.Run(tc.name, func(t *testing.T) {
				workDir := setupTempRepo(t, "feature/sub_issue_public_88")
				tc.mutate(t, workDir)
				commitAll(t, workDir, tc.name)

				out, err := runValidatePR(t, workDir, infraEnv)
				if err == nil {
					t.Fatalf("expected leak/hygiene check to fail for %s, got pass:\n%s", tc.name, out)
				}
			})
		}

		t.Run("allows_aoc_prose_in_controller_aoc_testdata_and_untouched_base_files", func(t *testing.T) {
			workDir := setupTempRepo(t, "feature/sub_issue_public_88")
			writeRepoFile(t, workDir, "controller/aoc/testdata/sample.html", "<article><h2>--- Day "+"2: Sample ---</h2></article>\n")
			writeRepoFile(t, workDir, "controller/main.go", "package main\nfunc main() { println(99) }\n")
			commitAll(t, workDir, "valid controller testdata and untouched base prose")

			out, err := runValidatePR(t, workDir, infraEnv)
			if err != nil {
				t.Fatalf("expected pass for controller/aoc/testdata and untouched base prose, got err: %v\n%s", err, out)
			}
		})
	})
}

func TestDocsSolverLabelAlignment(t *testing.T) {
	root := repoRoot(t)
	staleRe := regexp.MustCompile(`\bseraphine-solver?\b`)

	for _, name := range []string{"README.md", "ARCHITECTURE.md", "MILESTONES.md"} {
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(root, name))
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			content := string(raw)
			if !strings.Contains(content, "seraphine-adventofcode-agentic-solve") {
				t.Errorf("%s does not reference seraphine-adventofcode-agentic-solve", name)
			}
			if matches := staleRe.FindAllString(content, -1); len(matches) > 0 {
				t.Errorf("%s still contains stale solver label reference(s): %v", name, matches)
			}
			if name == "MILESTONES.md" {
				for _, want := range []string{"--solver-label", "postCreate.sh"} {
					if !strings.Contains(content, want) {
						t.Errorf("MILESTONES.md missing expected M5 detail %q", want)
					}
				}
			}
		})
	}
}
