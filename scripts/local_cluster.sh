#!/bin/bash
set -e

echo "=================================================================="
echo "   LAZARUS BLOCKCHAIN ENGINE - LOCAL 3-NODE CLUSTER TESTNET       "
echo "=================================================================="

WORKSPACE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$WORKSPACE_DIR"

BIN="./build/lazarusd"

# Compile binary
echo "🔨 Compilando $BIN..."
go build -o "$BIN" ./cmd/lazarusd

# Cleanup previous data
echo "🧹 Limpiando cluster anterior..."
killall -9 lazarusd 2>/dev/null || true
rm -rf "$HOME/.lazarus_cluster"

# Initialize nodes
for i in 1 2 3; do
    NODE_HOME="$HOME/.lazarus_cluster/node$i"
    echo "🔑 Inicializando validador $i en $NODE_HOME..."
    $BIN init val$i --chain-id lazarus-testnet --home "$NODE_HOME"
done

# Start nodes
echo "🚀 Arrancando nodos..."
$BIN start --home "$HOME/.lazarus_cluster/node1" --api-port ":8081" > "$HOME/.lazarus_cluster/node1.log" 2>&1 &
PID1=$!
$BIN start --home "$HOME/.lazarus_cluster/node2" --api-port ":8082" > "$HOME/.lazarus_cluster/node2.log" 2>&1 &
PID2=$!
$BIN start --home "$HOME/.lazarus_cluster/node3" --api-port ":8083" > "$HOME/.lazarus_cluster/node3.log" 2>&1 &
PID3=$!

echo "✅ Nodos 1, 2, 3 arrancados (PIDs: $PID1, $PID2, $PID3) en puertos 8081, 8082, 8083."
echo "Para detener el clúster ejecuta: killall -9 lazarusd"
