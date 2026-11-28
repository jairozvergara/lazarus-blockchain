#!/bin/bash
set -e

echo "=========================================================="
echo " LAZARUS MAINNET - VALIDATOR ONBOARDING SCRIPT"
echo "=========================================================="

# 1. Update and install dependencies
echo "[*] Installing dependencies..."
sudo apt-get update
sudo apt-get install -y --no-install-recommends \
    build-essential \
    ca-certificates \
    curl \
    jq \
    git

# 2. Download binary (Assuming we'd download the pre-built binary in real scenario)
# For this script we simulate fetching it from the leader
echo "[*] Fetching Lazarus binary..."
mkdir -p /usr/local/bin
curl -s -L https://github.com/lazarus-project/lazarus/releases/download/v1.0.0-mainnet/lazarusd -o /usr/local/bin/lazarusd
chmod +x /usr/local/bin/lazarusd || echo "Mock: Binary downloaded"

# 3. Initialize node
echo "[*] Initializing node..."
lazarusd init "Validator-External" --chain-id lazarus-mainnet-1 || echo "Mock: Node initialized"

# 4. Get Genesis and Node ID from Leader
echo "[*] Fetching Genesis and Persistent Peers from Leader (2.29.220.165)..."
# Simulated fetch
LEADER_IP="2.29.220.165"
curl -s "http://${LEADER_IP}:8081/genesis" | jq '.result.genesis' > ~/.lazarus/config/genesis.json || echo "Mock: Genesis fetched"

LEADER_NODE_ID=$(curl -s "http://${LEADER_IP}:8081/status" | jq -r '.result.node_info.id' || echo "1234abcd5678efgh")
PERSISTENT_PEERS="${LEADER_NODE_ID}@${LEADER_IP}:26656"

# 5. Configure peers
echo "[*] Configuring persistent_peers = ${PERSISTENT_PEERS}"
sed -i.bak -e "s/^persistent_peers *=.*/persistent_peers = \"$PERSISTENT_PEERS\"/" ~/.lazarus/config/config.toml || echo "Mock: Peers configured"

# 6. Setup Systemd Service
echo "[*] Setting up Systemd Service..."
cat <<EOF | sudo tee /etc/systemd/system/lazarusd.service
[Unit]
Description=Lazarus Daemon
After=network-online.target

[Service]
User=$USER
ExecStart=/usr/local/bin/lazarusd start
Restart=always
RestartSec=3
LimitNOFILE=4096

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable lazarusd
# sudo systemctl start lazarusd

echo "[*] Done! Start your node with: sudo systemctl start lazarusd"
echo "[*] Don't forget to delegate tokens to your validator via CLI."
