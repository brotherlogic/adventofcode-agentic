FROM mcr.microsoft.com/devcontainers/base:noble

# Retry wrapper for transient Ubuntu mirror sync failures. /usr/local/bin precedes
# /usr/bin on PATH (and on sudo's secure_path), so it shadows the real binaries.
COPY apt-retry.sh /usr/local/bin/apt-get
COPY apt-retry.sh /usr/local/bin/apt
RUN chmod 0755 /usr/local/bin/apt-get /usr/local/bin/apt
