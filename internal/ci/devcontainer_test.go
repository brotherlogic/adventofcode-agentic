package ci_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestPostCreateInstallsAocctl(t *testing.T) {
	scriptPath := filepath.Join(repoRoot(t), "postCreate.sh")
	raw, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatalf("read postCreate.sh: %v", err)
	}

	gopathLine := -1
	pathLine := -1
	installLine := -1

	for i, rawLine := range strings.Split(string(raw), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		switch line {
		case "export GOPATH=/go":
			if gopathLine == -1 {
				gopathLine = i
			}
		case "export PATH=$PATH:/usr/local/go/bin:$GOPATH/bin":
			if pathLine == -1 {
				pathLine = i
			}
		case "go install ./cmd/aocctl":
			if installLine == -1 {
				installLine = i
			}
		}
	}

	if gopathLine == -1 {
		t.Error("postCreate.sh missing non-comment line `export GOPATH=/go`")
	}
	if pathLine == -1 {
		t.Error("postCreate.sh missing non-comment line `export PATH=$PATH:/usr/local/go/bin:$GOPATH/bin`")
	}
	if installLine == -1 {
		t.Error("postCreate.sh missing non-comment line `go install ./cmd/aocctl`")
	}
	if installLine != -1 && gopathLine != -1 && installLine <= gopathLine {
		t.Errorf("`go install ./cmd/aocctl` (line %d) must appear after `export GOPATH=/go` (line %d)", installLine+1, gopathLine+1)
	}
	if installLine != -1 && pathLine != -1 && installLine <= pathLine {
		t.Errorf("`go install ./cmd/aocctl` (line %d) must appear after `export PATH=...` (line %d)", installLine+1, pathLine+1)
	}

	checkedSyntax := false
	for _, shell := range []string{"zsh", "bash"} {
		shellPath, lookErr := exec.LookPath(shell)
		if lookErr != nil {
			continue
		}
		checkedSyntax = true
		cmd := exec.Command(shellPath, "-n", scriptPath)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s -n postCreate.sh failed: %v\n%s", shell, err, string(out))
		}
	}
	if !checkedSyntax {
		t.Fatal("neither zsh nor bash is available to syntax-check postCreate.sh")
	}
}

func TestDevcontainerExportsAocctlAddr(t *testing.T) {
	cfgPath := filepath.Join(repoRoot(t), ".devcontainer", "devcontainer.json")
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read devcontainer.json: %v", err)
	}

	var cfg struct {
		PostCreateCommand string            `json:"postCreateCommand"`
		ContainerEnv      map[string]string `json:"containerEnv"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("unmarshal devcontainer.json: %v", err)
	}

	if cfg.PostCreateCommand != "./postCreate.sh" {
		t.Errorf("postCreateCommand = %q, want %q", cfg.PostCreateCommand, "./postCreate.sh")
	}
	if got := cfg.ContainerEnv["AOCCTL_ADDR"]; got != "192.168.68.88:30051" {
		t.Errorf("containerEnv.AOCCTL_ADDR = %q, want %q", got, "192.168.68.88:30051")
	}
}

type aptAttemptSpec struct {
	stdout   string
	stderr   string
	exitCode int
}

type aptWrapperHarness struct {
	scriptPath   string
	realBinPath  string
	countFile    string
	argsFile     string
	listsDir     string
	sentinelPath string
	cleanupLog   string
	dpkgBinPath  string
	updatePath   string
}

func newAptWrapperHarness(t *testing.T, attempts []aptAttemptSpec) *aptWrapperHarness {
	t.Helper()
	tmpDir := t.TempDir()
	specsDir := filepath.Join(tmpDir, "specs")
	listsDir := filepath.Join(tmpDir, "lists")
	if err := os.MkdirAll(specsDir, 0o755); err != nil {
		t.Fatalf("mkdir specsDir: %v", err)
	}
	if err := os.MkdirAll(listsDir, 0o755); err != nil {
		t.Fatalf("mkdir listsDir: %v", err)
	}

	sentinelPath := filepath.Join(listsDir, "stale.list")
	if err := os.WriteFile(sentinelPath, []byte("stale\n"), 0o644); err != nil {
		t.Fatalf("write sentinel: %v", err)
	}

	for i, att := range attempts {
		idx := i + 1
		if err := os.WriteFile(filepath.Join(specsDir, fmt.Sprintf("attempt_%d.stdout", idx)), []byte(att.stdout), 0o644); err != nil {
			t.Fatalf("write stdout spec %d: %v", idx, err)
		}
		if err := os.WriteFile(filepath.Join(specsDir, fmt.Sprintf("attempt_%d.stderr", idx)), []byte(att.stderr), 0o644); err != nil {
			t.Fatalf("write stderr spec %d: %v", idx, err)
		}
		if err := os.WriteFile(filepath.Join(specsDir, fmt.Sprintf("attempt_%d.rc", idx)), []byte(strconv.Itoa(att.exitCode)), 0o644); err != nil {
			t.Fatalf("write rc spec %d: %v", idx, err)
		}
	}

	countFile := filepath.Join(tmpDir, "count")
	argsFile := filepath.Join(tmpDir, "args")
	cleanupLog := filepath.Join(tmpDir, "cleanup.log")

	realBinPath := filepath.Join(tmpDir, "fake-apt")
	realBinScript := fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
count_file=%q
specs_dir=%q
args_file=%q

count=0
if [ -f "$count_file" ]; then
  count="$(cat "$count_file")"
fi
count=$((count + 1))
echo "$count" > "$count_file"
printf '%%s\n' "$*" >> "$args_file"

if [ -f "$specs_dir/attempt_${count}.stdout" ]; then
  cat "$specs_dir/attempt_${count}.stdout"
fi
if [ -f "$specs_dir/attempt_${count}.stderr" ]; then
  cat "$specs_dir/attempt_${count}.stderr" >&2
fi
rc=0
if [ -f "$specs_dir/attempt_${count}.rc" ]; then
  rc="$(cat "$specs_dir/attempt_${count}.rc")"
fi
exit "$rc"
`, countFile, specsDir, argsFile)
	if err := os.WriteFile(realBinPath, []byte(realBinScript), 0o755); err != nil {
		t.Fatalf("write fake-apt: %v", err)
	}

	dpkgBinPath := filepath.Join(tmpDir, "fake-dpkg")
	dpkgScript := fmt.Sprintf("#!/usr/bin/env bash\nset -euo pipefail\nprintf 'dpkg:%%s\\n' \"$*\" >> %q\n", cleanupLog)
	if err := os.WriteFile(dpkgBinPath, []byte(dpkgScript), 0o755); err != nil {
		t.Fatalf("write fake-dpkg: %v", err)
	}

	updatePath := filepath.Join(tmpDir, "fake-update")
	updateScript := fmt.Sprintf("#!/usr/bin/env bash\nset -euo pipefail\nprintf 'apt-get:%%s\\n' \"$*\" >> %q\n", cleanupLog)
	if err := os.WriteFile(updatePath, []byte(updateScript), 0o755); err != nil {
		t.Fatalf("write fake-update: %v", err)
	}

	return &aptWrapperHarness{
		scriptPath:   filepath.Join(repoRoot(t), ".devcontainer", "apt-retry.sh"),
		realBinPath:  realBinPath,
		countFile:    countFile,
		argsFile:     argsFile,
		listsDir:     listsDir,
		sentinelPath: sentinelPath,
		cleanupLog:   cleanupLog,
		dpkgBinPath:  dpkgBinPath,
		updatePath:   updatePath,
	}
}

func (h *aptWrapperHarness) run(args ...string) (stdout, stderr string, exitCode int, err error) {
	cmd := exec.Command(h.scriptPath, args...)
	cmd.Env = append(os.Environ(),
		"APT_RETRY_REAL_BIN="+h.realBinPath,
		"APT_RETRY_BACKOFFS=0 0 0",
		"APT_RETRY_LISTS_DIR="+h.listsDir,
		"APT_RETRY_DPKG_BIN="+h.dpkgBinPath,
		"APT_RETRY_UPDATE_BIN="+h.updatePath,
	)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	runErr := cmd.Run()
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			return outBuf.String(), errBuf.String(), exitErr.ExitCode(), nil
		}
		return outBuf.String(), errBuf.String(), -1, runErr
	}
	return outBuf.String(), errBuf.String(), 0, nil
}

func (h *aptWrapperHarness) attempts(t *testing.T) int {
	t.Helper()
	raw, err := os.ReadFile(h.countFile)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatalf("read countFile: %v", err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatalf("parse countFile %q: %v", string(raw), err)
	}
	return n
}

func (h *aptWrapperHarness) cleanupEntries(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(h.cleanupLog)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatalf("read cleanupLog: %v", err)
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func (h *aptWrapperHarness) sentinelExists() bool {
	_, err := os.Stat(h.sentinelPath)
	return err == nil
}

func TestAptRetryScriptSyntaxAndExecutable(t *testing.T) {
	scriptPath := filepath.Join(repoRoot(t), ".devcontainer", "apt-retry.sh")
	info, err := os.Stat(scriptPath)
	if err != nil {
		t.Fatalf("stat %s: %v", scriptPath, err)
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("%s is not executable (mode %v)", scriptPath, info.Mode())
	}
	cmd := exec.Command("bash", "-n", scriptPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("bash -n %s failed: %v\n%s", scriptPath, err, string(out))
	}
}

func TestAptRetryWrapper(t *testing.T) {
	const (
		sizeMismatchErr = "E: Failed to fetch http://security.ubuntu.com/ubuntu/dists/noble-security/universe/binary-amd64/Packages.gz  File has unexpected size (1637333 != 1637346). Mirror sync in progress? [IP: 91.189.91.81 80]\n"
		security404Err  = "E: Failed to fetch http://security.ubuntu.com/ubuntu/pool/main/o/openssl/libssl3t64_3.0.13-0ubuntu3.4_amd64.deb  404  Not Found [IP: 91.189.91.81 80]\n"
		multiline404Err = "Err:1 http://security.ubuntu.com/ubuntu noble-security/main amd64 pkg\n  404  Not Found [IP: 91.189.91.81 80]\n"
		mirrorSyncErr   = "E: Failed to fetch http://archive.ubuntu.com/ubuntu/Packages.gz  Mirror sync in progress?\n"
		nonTransientErr = "E: Unable to locate package missing\n"
		other404Err     = "Hit:1 http://security.ubuntu.com/ubuntu noble-security InRelease\nE: Failed to fetch https://cli.github.com/packages/gh.deb  404  Not Found\n"
	)

	tests := []struct {
		name               string
		args               []string
		attempts           []aptAttemptSpec
		wantExitCode       int
		wantAttempts       int
		wantCleanup        bool
		wantCleanupEntries []string
		wantStdoutSubstr   string
		wantStderrSubstr   string
		wantNotInStdout    string
		wantNotInStderr    string
	}{
		{
			name: "size_mismatch_then_success",
			args: []string{"install", "-y", "foo"},
			attempts: []aptAttemptSpec{
				{stderr: sizeMismatchErr, exitCode: 100},
				{stdout: "installed ok\n", exitCode: 0},
			},
			wantExitCode:       0,
			wantAttempts:       2,
			wantCleanup:        true,
			wantCleanupEntries: []string{"dpkg:--configure -a", "apt-get:update"},
			wantStdoutSubstr:   "installed ok",
			wantStderrSubstr:   "File has unexpected size",
		},
		{
			name: "security_mirror_404_then_success",
			args: []string{"install", "-y", "libssl3t64"},
			attempts: []aptAttemptSpec{
				{stderr: security404Err, exitCode: 100},
				{stdout: "done\n", exitCode: 0},
			},
			wantExitCode:       0,
			wantAttempts:       2,
			wantCleanup:        true,
			wantCleanupEntries: []string{"dpkg:--configure -a", "apt-get:update"},
		},
		{
			name: "security_mirror_multiline_404_then_success",
			args: []string{"update"},
			attempts: []aptAttemptSpec{
				{stderr: multiline404Err, exitCode: 100},
				{stdout: "Reading package lists...\n", exitCode: 0},
			},
			wantExitCode: 0,
			wantAttempts: 2,
			wantCleanup:  false,
		},
		{
			name: "exhausted_retries_4_attempts",
			args: []string{"install", "-y", "foo"},
			attempts: []aptAttemptSpec{
				{stderr: mirrorSyncErr, exitCode: 42},
				{stderr: mirrorSyncErr, exitCode: 42},
				{stderr: mirrorSyncErr, exitCode: 42},
				{stderr: mirrorSyncErr, exitCode: 42},
			},
			wantExitCode: 42,
			wantAttempts: 4,
			wantCleanup:  true,
			wantCleanupEntries: []string{
				"dpkg:--configure -a", "apt-get:update",
				"dpkg:--configure -a", "apt-get:update",
				"dpkg:--configure -a", "apt-get:update",
			},
		},
		{
			name: "non_transient_error_no_retry",
			args: []string{"install", "-y", "missing"},
			attempts: []aptAttemptSpec{
				{stderr: nonTransientErr, exitCode: 37},
			},
			wantExitCode: 37,
			wantAttempts: 1,
			wantCleanup:  false,
		},
		{
			name: "non_security_mirror_404_no_retry",
			args: []string{"install", "-y", "gh"},
			attempts: []aptAttemptSpec{
				{stderr: other404Err, exitCode: 100},
			},
			wantExitCode: 100,
			wantAttempts: 1,
			wantCleanup:  false,
		},
		{
			name: "mixed_404_and_size_mismatch_shared_limit",
			args: []string{"install", "-y", "foo"},
			attempts: []aptAttemptSpec{
				{stderr: sizeMismatchErr, exitCode: 100},
				{stderr: security404Err, exitCode: 100},
				{stderr: mirrorSyncErr, exitCode: 100},
				{stderr: security404Err, exitCode: 101},
			},
			wantExitCode: 101,
			wantAttempts: 4,
			wantCleanup:  true,
			wantCleanupEntries: []string{
				"dpkg:--configure -a", "apt-get:update",
				"dpkg:--configure -a", "apt-get:update",
				"dpkg:--configure -a", "apt-get:update",
			},
		},
		{
			name: "transient_then_non_transient_stops_immediately",
			args: []string{"install", "-y", "foo"},
			attempts: []aptAttemptSpec{
				{stderr: sizeMismatchErr, exitCode: 100},
				{stderr: nonTransientErr, exitCode: 23},
			},
			wantExitCode:       23,
			wantAttempts:       2,
			wantCleanup:        true,
			wantCleanupEntries: []string{"dpkg:--configure -a", "apt-get:update"},
		},
		{
			name: "first_try_success_no_cleanup_no_retry",
			args: []string{"install", "-y", "foo"},
			attempts: []aptAttemptSpec{
				{stdout: "out-line\n", stderr: "err-line\n", exitCode: 0},
			},
			wantExitCode:     0,
			wantAttempts:     1,
			wantCleanup:      false,
			wantStdoutSubstr: "out-line",
			wantStderrSubstr: "err-line",
			wantNotInStdout:  "err-line",
			wantNotInStderr:  "out-line",
		},
		{
			name: "update_with_flags_skips_cleanup",
			args: []string{"-qq", "-o", "Acquire::Retries=0", "update"},
			attempts: []aptAttemptSpec{
				{stderr: sizeMismatchErr, exitCode: 100},
				{stdout: "updated\n", exitCode: 0},
			},
			wantExitCode: 0,
			wantAttempts: 2,
			wantCleanup:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newAptWrapperHarness(t, tc.attempts)
			stdout, stderr, exitCode, err := h.run(tc.args...)
			if err != nil {
				t.Fatalf("run wrapper: %v", err)
			}
			if exitCode != tc.wantExitCode {
				t.Errorf("exitCode = %d, want %d (stdout=%q stderr=%q)", exitCode, tc.wantExitCode, stdout, stderr)
			}
			if gotAttempts := h.attempts(t); gotAttempts != tc.wantAttempts {
				t.Errorf("attempts = %d, want %d", gotAttempts, tc.wantAttempts)
			}
			if tc.wantCleanup && h.sentinelExists() {
				t.Errorf("expected cleanup to delete %s, but it still exists", h.sentinelPath)
			}
			if !tc.wantCleanup && !h.sentinelExists() {
				t.Errorf("expected no cleanup, but %s was removed", h.sentinelPath)
			}
			gotEntries := h.cleanupEntries(t)
			if len(gotEntries) != len(tc.wantCleanupEntries) {
				t.Errorf("cleanupEntries = %v, want %v", gotEntries, tc.wantCleanupEntries)
			} else {
				for i := range gotEntries {
					if gotEntries[i] != tc.wantCleanupEntries[i] {
						t.Errorf("cleanupEntries[%d] = %q, want %q", i, gotEntries[i], tc.wantCleanupEntries[i])
					}
				}
			}
			if tc.wantStdoutSubstr != "" && !strings.Contains(stdout, tc.wantStdoutSubstr) {
				t.Errorf("stdout %q missing %q", stdout, tc.wantStdoutSubstr)
			}
			if tc.wantStderrSubstr != "" && !strings.Contains(stderr, tc.wantStderrSubstr) {
				t.Errorf("stderr %q missing %q", stderr, tc.wantStderrSubstr)
			}
			if tc.wantNotInStdout != "" && strings.Contains(stdout, tc.wantNotInStdout) {
				t.Errorf("stdout %q unexpectedly contained %q", stdout, tc.wantNotInStdout)
			}
			if tc.wantNotInStderr != "" && strings.Contains(stderr, tc.wantNotInStderr) {
				t.Errorf("stderr %q unexpectedly contained %q", stderr, tc.wantNotInStderr)
			}
		})
	}
}

func TestAptRetryBasenameResolution(t *testing.T) {
	scriptPath := filepath.Join(repoRoot(t), ".devcontainer", "apt-retry.sh")
	for _, binName := range []string{"apt-get", "apt"} {
		t.Run(binName, func(t *testing.T) {
			realBin := filepath.Join("/usr/bin", binName)
			if _, err := os.Stat(realBin); err != nil {
				t.Skipf("%s not present: %v", realBin, err)
			}
			linkPath := filepath.Join(t.TempDir(), binName)
			if err := os.Symlink(scriptPath, linkPath); err != nil {
				t.Fatalf("symlink %s -> %s: %v", linkPath, scriptPath, err)
			}
			cmd := exec.Command(linkPath, "--version")
			var env []string
			for _, e := range os.Environ() {
				if !strings.HasPrefix(e, "APT_RETRY_REAL_BIN=") {
					env = append(env, e)
				}
			}
			cmd.Env = env
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s --version failed: %v\n%s", linkPath, err, string(out))
			}
			if !strings.Contains(string(out), "apt") {
				t.Errorf("%s --version output %q did not contain 'apt'", linkPath, string(out))
			}
		})
	}
}

func TestDevcontainerBakesAptWrapperIntoImage(t *testing.T) {
	devDir := filepath.Join(repoRoot(t), ".devcontainer")
	raw, err := os.ReadFile(filepath.Join(devDir, "devcontainer.json"))
	if err != nil {
		t.Fatalf("read devcontainer.json: %v", err)
	}

	var cfg struct {
		Image string `json:"image"`
		Build struct {
			Dockerfile string `json:"dockerfile"`
			Context    string `json:"context"`
		} `json:"build"`
		Features map[string]json.RawMessage `json:"features"`
		Mounts   []json.RawMessage          `json:"mounts"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("unmarshal devcontainer.json: %v", err)
	}

	if cfg.Image != "" {
		t.Errorf("image = %q, want unset (replaced by build)", cfg.Image)
	}
	if cfg.Build.Dockerfile != "Dockerfile" || cfg.Build.Context != "." {
		t.Errorf("build = %+v, want dockerfile=Dockerfile context=.", cfg.Build)
	}

	for name := range cfg.Features {
		if strings.Contains(name, "gemini-cli") {
			t.Errorf("devcontainer.json still lists gemini-cli feature %q", name)
		}
	}
	if strings.Contains(string(raw), "gemini-cli") {
		t.Error("devcontainer.json still mentions gemini-cli")
	}
	wantFeatures := []string{
		"ghcr.io/devcontainers/features/go:1",
		"ghcr.io/nils-geistmann/devcontainers-features/zsh:0",
		"ghcr.io/devcontainers/features/github-cli:1",
		"ghcr.io/devcontainers/features/common-utils",
		"ghcr.io/devcontainers-extra/features/protoc:1",
	}
	if len(cfg.Features) != len(wantFeatures) {
		t.Errorf("got %d features, want %d", len(cfg.Features), len(wantFeatures))
	}
	for _, f := range wantFeatures {
		if _, ok := cfg.Features[f]; !ok {
			t.Errorf("devcontainer.json missing feature %q", f)
		}
	}
	if !strings.Contains(string(raw), "target=/home/vscode/.gemini") {
		t.Error("devcontainer.json missing ~/.gemini bind mount")
	}

	dockerfile, err := os.ReadFile(filepath.Join(devDir, "Dockerfile"))
	if err != nil {
		t.Fatalf("read Dockerfile: %v", err)
	}
	df := string(dockerfile)
	if !strings.Contains(df, "FROM mcr.microsoft.com/devcontainers/base:noble") {
		t.Error("Dockerfile must be FROM mcr.microsoft.com/devcontainers/base:noble")
	}
	for _, dest := range []string{"/usr/local/bin/apt-get", "/usr/local/bin/apt"} {
		found := false
		for _, line := range strings.Split(df, "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 3 && strings.EqualFold(fields[0], "COPY") &&
				strings.HasSuffix(line, dest) && strings.Contains(line, "apt-retry.sh") {
				found = true
			}
		}
		if !found {
			t.Errorf("Dockerfile does not COPY apt-retry.sh to %s", dest)
		}
	}
	if !strings.Contains(df, "0755") {
		t.Error("Dockerfile must set mode 0755 on the wrapper")
	}
}
