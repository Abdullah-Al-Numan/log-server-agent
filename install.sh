#!/usr/bin/env bash
set -e

echo "Installing RapidLogX License Agent..."

# Download agent binary
curl -L -o license-agent \
  https://github.com/Abdullah-Al-Numan/log-server-agent/releases/latest/download/license-agent

sudo mv license-agent /usr/local/bin/
sudo chmod +x /usr/local/bin/license-agent

# Create systemd service
sudo bash -c 'cat >/etc/systemd/system/license-agent.service' <<EOF
[Unit]
Description=RapidLogX License Agent
After=network.target

[Service]
ExecStart=/usr/local/bin/license-agent
Restart=always
Environment=AGENT_PORT=3001
Environment=AGENT_KEY=license@123
User=root

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable --now license-agent.service

echo "Installation complete!"
echo "Agent running at http://127.0.0.1:3001"
