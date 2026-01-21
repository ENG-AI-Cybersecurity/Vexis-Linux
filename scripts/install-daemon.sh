#!/bin/bash
# VEXIS Daemon Installation Script (Linux)
# Run with sudo

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

echo "Building vexisd..."
cd "$PROJECT_DIR"
go build -o /usr/local/bin/vexisd ./cmd/vexisd

echo "Creating systemd service..."
cat > /etc/systemd/system/vexisd.service << EOF
[Unit]
Description=VEXIS Lab Orchestration Daemon
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/vexisd
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

echo "Enabling and starting service..."
systemctl daemon-reload
systemctl enable vexisd
systemctl start vexisd

echo "Done! Service status:"
systemctl status vexisd
