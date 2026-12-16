package ci_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseWorkflowContracts(t *testing.T) {
	root := repoRoot(t)
	workflowsDir := filepath.Join(root, ".github", "workflows")

	tagRaw, err := os.ReadFile(filepath.Join(workflowsDir, "tag.yml"))
	if err != nil {
		t.Fatalf("read tag.yml: %v", err)
	}
	tagContent := string(tagRaw)

	for _, forbidden := range []string{
		"PERSONAL_TOKEN",
		"anothrNick/github-tag-action",
	} {
		if strings.Contains(tagContent, forbidden) {
			t.Errorf("tag.yml must not contain %q", forbidden)
		}
	}

	for _, want := range []string{
		"workflow_dispatch:",
		"contents: write",
		"packages: write",
		"group: tag-main",
		"cancel-in-progress: false",
		"token: ${{ secrets.GITHUB_TOKEN }}",
		"new_tag: ${{ steps.tag.outputs.new_tag }}",
		"needs: tag",
		"if: needs.tag.outputs.new_tag != ''",
		"uses: ./.github/workflows/upload.yml",
		"tag: ${{ needs.tag.outputs.new_tag }}",
		"secrets: inherit",
	} {
		if !strings.Contains(tagContent, want) {
			t.Errorf("tag.yml missing expected substring %q", want)
		}
	}

	uploadRaw, err := os.ReadFile(filepath.Join(workflowsDir, "upload.yml"))
	if err != nil {
		t.Fatalf("read upload.yml: %v", err)
	}
	uploadContent := string(uploadRaw)

	for _, want := range []string{
		"push:",
		"tags:",
		"'v*'",
		"workflow_call:",
		"workflow_dispatch:",
		"inputs:",
		"tag:",
		"required: true",
		"type: string",
		"contents: read",
		"packages: write",
		"RELEASE_TAG: ${{ inputs.tag || github.ref_name }}",
		"ref: ${{ inputs.tag || github.ref }}",
		"latest=false",
		"type=semver,pattern={{version}},value=${{ env.RELEASE_TAG }}",
		"BUILD_VERSION=${{ env.RELEASE_TAG }}",
		"platforms: linux/arm64,linux/amd64",
	} {
		if !strings.Contains(uploadContent, want) {
			t.Errorf("upload.yml missing expected substring %q", want)
		}
	}
}

func extractTagRunScript(t *testing.T, ymlContent string) string {
	t.Helper()
	lines := strings.Split(strings.ReplaceAll(ymlContent, "\r\n", "\n"), "\n")

	idIdx := -1
	idIndent := 0
	for i, line := range lines {
		if strings.TrimSpace(line) == "id: tag" {
			idIdx = i
			idIndent = len(line) - len(strings.TrimLeft(line, " "))
			break
		}
	}
	if idIdx == -1 {
		t.Fatal("could not find 'id: tag' step in tag.yml")
	}

	runIdx := -1
	runIndent := 0
	for i := idIdx + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			continue
		}
		indent := len(lines[i]) - len(strings.TrimLeft(lines[i], " "))
		if indent < idIndent || strings.HasPrefix(trimmed, "- ") {
			break
		}
		if trimmed == "run: |" {
			runIdx = i
			runIndent = indent
			break
		}
	}
	if runIdx == -1 {
		t.Fatal("could not find 'run: |' block in 'id: tag' step of tag.yml")
	}

	var block []string
	for i := runIdx + 1; i < len(lines); i++ {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			block = append(block, "")
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if indent <= runIndent {
			break
		}
		block = append(block, line)
	}

	for len(block) > 0 && strings.TrimSpace(block[len(block)-1]) == "" {
		block = block[:len(block)-1]
	}
	if len(block) == 0 {
		t.Fatal("extracted empty 'run: |' script from 'id: tag' step")
	}

	minIndent := -1
	for _, line := range block {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if minIndent == -1 || indent < minIndent {
			minIndent = indent
		}
	}

	for i, line := range block {
		if strings.TrimSpace(line) == "" {
			block[i] = ""
		} else {
			block[i] = line[minIndent:]
		}
	}

	return strings.Join(block, "\n") + "\n"
}

func setupTagTestRepo(t *testing.T, existingTags []string, tagOnHead []string, configureGitUser bool) (string, string) {
	t.Helper()
	tmp := t.TempDir()
	originDir := filepath.Join(tmp, "origin.git")
	workDir := filepath.Join(tmp, "work")

	runGit(t, tmp, "init", "--bare", "--initial-branch=main", originDir)
	runGit(t, tmp, "clone", originDir, workDir)
	runGit(t, workDir, "checkout", "-B", "main")

	commitCmd := func(msg string) {
		if configureGitUser {
			runGit(t, workDir, "commit", "-m", msg)
		} else {
			runGit(t, workDir, "-c", "user.name=Test User", "-c", "user.email=test@example.com", "commit", "-m", msg)
		}
	}

	if configureGitUser {
		runGit(t, workDir, "config", "user.name", "Test User")
		runGit(t, workDir, "config", "user.email", "test@example.com")
	}

	writeRepoFile(t, workDir, "README.md", "initial\n")
	runGit(t, workDir, "add", "-A")
	commitCmd("initial commit")

	for _, tag := range existingTags {
		runGit(t, workDir, "tag", tag)
	}

	writeRepoFile(t, workDir, "README.md", "second\n")
	runGit(t, workDir, "add", "-A")
	commitCmd("second commit")

	for _, tag := range tagOnHead {
		runGit(t, workDir, "tag", tag)
	}

	runGit(t, workDir, "push", "-u", "origin", "main")
	if len(existingTags) > 0 || len(tagOnHead) > 0 {
		runGit(t, workDir, "push", "origin", "--tags")
	}

	return workDir, originDir
}

func runTagScript(t *testing.T, workDir, script string) (string, string) {
	t.Helper()
	return runTagScriptWithEnv(t, workDir, script, nil)
}

func runTagScriptWithEnv(t *testing.T, workDir, script string, extraEnv []string) (string, string) {
	t.Helper()
	outFile := filepath.Join(t.TempDir(), "github_output")
	if err := os.WriteFile(outFile, nil, 0o644); err != nil {
		t.Fatalf("create GITHUB_OUTPUT file: %v", err)
	}

	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = workDir
	cmd.Env = append(append(os.Environ(), "GITHUB_OUTPUT="+outFile), extraEnv...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("tag script failed: %v\noutput:\n%s", err, string(out))
	}

	rawOut, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("read GITHUB_OUTPUT: %v", err)
	}

	var found bool
	var newTag string
	for _, line := range strings.Split(string(rawOut), "\n") {
		if strings.HasPrefix(line, "new_tag=") {
			found = true
			newTag = strings.TrimPrefix(line, "new_tag=")
		}
	}
	if !found {
		t.Fatalf("GITHUB_OUTPUT missing 'new_tag=' entry; contents:\n%s", string(rawOut))
	}
	return string(out), newTag
}

func TestTagWorkflowShellScript(t *testing.T) {
	tagRaw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "tag.yml"))
	if err != nil {
		t.Fatalf("read tag.yml: %v", err)
	}
	script := extractTagRunScript(t, string(tagRaw))

	t.Run("initial_tag_when_no_tags_exist", func(t *testing.T) {
		workDir, originDir := setupTagTestRepo(t, nil, nil, false)
		_, newTag := runTagScript(t, workDir, script)
		if newTag != "v0.1.0" {
			t.Fatalf("got new_tag=%q, want v0.1.0", newTag)
		}

		headSHA := strings.TrimSpace(runGit(t, workDir, "rev-parse", "HEAD"))
		originTagSHA := strings.TrimSpace(runGit(t, originDir, "rev-parse", "refs/tags/v0.1.0"))
		if originTagSHA != headSHA {
			t.Fatalf("origin refs/tags/v0.1.0 = %s, want %s", originTagSHA, headSHA)
		}

		objType := strings.TrimSpace(runGit(t, workDir, "cat-file", "-t", "v0.1.0"))
		if objType != "commit" {
			t.Fatalf("git cat-file -t v0.1.0 = %q, want commit (lightweight tag)", objType)
		}
	})

	t.Run("minor_bump_uses_version_sort", func(t *testing.T) {
		workDir, originDir := setupTagTestRepo(
			t,
			[]string{"v0.1.0", "v0.2.0", "v0.10.0", "v0.99.0", "v0.100.0", "v0.231.0"},
			nil,
			true,
		)
		_, newTag := runTagScript(t, workDir, script)
		if newTag != "v0.232.0" {
			t.Fatalf("got new_tag=%q, want v0.232.0", newTag)
		}

		headSHA := strings.TrimSpace(runGit(t, workDir, "rev-parse", "HEAD"))
		originTagSHA := strings.TrimSpace(runGit(t, originDir, "rev-parse", "refs/tags/v0.232.0"))
		if originTagSHA != headSHA {
			t.Fatalf("origin refs/tags/v0.232.0 = %s, want %s", originTagSHA, headSHA)
		}
	})

	t.Run("octal_safe_minor_bump", func(t *testing.T) {
		workDir, _ := setupTagTestRepo(t, []string{"v0.2.0", "v0.8.0", "v0.9.0"}, nil, true)
		_, newTag := runTagScript(t, workDir, script)
		if newTag != "v0.10.0" {
			t.Fatalf("got new_tag=%q, want v0.10.0", newTag)
		}
	})

	t.Run("ignores_non_semver_tags_and_resets_patch", func(t *testing.T) {
		workDir, _ := setupTagTestRepo(t, []string{"v1.2.3", "v1.2.4-rc1", "v-notes", "release-99"}, nil, true)
		_, newTag := runTagScript(t, workDir, script)
		if newTag != "v1.3.0" {
			t.Fatalf("got new_tag=%q, want v1.3.0", newTag)
		}
	})

	t.Run("skips_when_head_already_tagged", func(t *testing.T) {
		workDir, originDir := setupTagTestRepo(t, nil, []string{"v0.231.0"}, true)
		_, newTag := runTagScript(t, workDir, script)
		if newTag != "" {
			t.Fatalf("got new_tag=%q, want empty string", newTag)
		}

		originTags := strings.TrimSpace(runGit(t, originDir, "tag", "--list"))
		if originTags != "v0.231.0" {
			t.Fatalf("origin tags = %q, want only v0.231.0", originTags)
		}
	})

	t.Run("skips_cleanly_when_head_has_multiple_v_tags", func(t *testing.T) {
		workDir, originDir := setupTagTestRepo(t, nil, []string{"v0.230.0", "v0.231.0"}, true)
		_, newTag := runTagScript(t, workDir, script)
		if newTag != "" {
			t.Fatalf("got new_tag=%q, want empty string", newTag)
		}

		originTags := strings.Fields(runGit(t, originDir, "tag", "--list"))
		if len(originTags) != 2 {
			t.Fatalf("origin tags = %v, want 2 tags", originTags)
		}
	})

	t.Run("reuses_existing_tag_on_rerun", func(t *testing.T) {
		workDir, originDir := setupTagTestRepo(t, nil, []string{"v0.230.0", "v0.231.0"}, true)
		_, newTag := runTagScriptWithEnv(t, workDir, script, []string{"EVENT_NAME=push", "RUN_ATTEMPT=2"})
		if newTag != "v0.231.0" {
			t.Fatalf("got new_tag=%q, want v0.231.0", newTag)
		}

		originTags := strings.Fields(runGit(t, originDir, "tag", "--list"))
		if len(originTags) != 2 {
			t.Fatalf("origin tags = %v, want 2 tags (no new tag created)", originTags)
		}
	})

	t.Run("reuses_existing_tag_on_workflow_dispatch", func(t *testing.T) {
		workDir, originDir := setupTagTestRepo(t, nil, []string{"v0.231.0"}, true)
		_, newTag := runTagScriptWithEnv(t, workDir, script, []string{"EVENT_NAME=workflow_dispatch", "RUN_ATTEMPT=1"})
		if newTag != "v0.231.0" {
			t.Fatalf("got new_tag=%q, want v0.231.0", newTag)
		}

		originTags := strings.Fields(runGit(t, originDir, "tag", "--list"))
		if len(originTags) != 1 {
			t.Fatalf("origin tags = %v, want 1 tag (no new tag created)", originTags)
		}
	})
}
