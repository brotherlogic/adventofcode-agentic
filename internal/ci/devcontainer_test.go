package ci_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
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
