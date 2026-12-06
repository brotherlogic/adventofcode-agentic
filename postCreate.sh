#!/bin/zsh

export GOPATH=/go
export PATH=$PATH:/usr/local/go/bin:$GOPATH/bin

sudo apt update
sudo apt install -y protobuf-compiler xdg-utils tmux emacs
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install ./cmd/aocctl

# Account for Ghostty
tic -x ghostty.terminfo

# Install Antigravity CLI
curl -fsSL https://antigravity.google/cli/install.sh | bash

# Set git identity
git config --global user.email "brotherlogicautomation@gmail.com"
git config --global user.name "Brotherlogic Automation"

TMUX_BLOCK=$(cat << 'EOF'
if [ -z "$TMUX" ] && [ -n "$PS1" ]; then
  cd /workspaces/adventofcode-agentic
  /workspaces/adventofcode-agentic/start-tmux.sh && tmux attach-session -t adventofcode-agentic
fi
EOF
)

grep -q "tmux attach-session" ~/.zshrc || echo "$TMUX_BLOCK" >> ~/.zshrc
grep -q "tmux attach-session" ~/.bashrc || echo "$TMUX_BLOCK" >> ~/.bashrc

# Ensure the session is created
/workspaces/adventofcode-agentic/start-tmux.sh
