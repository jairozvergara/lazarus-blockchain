#!/bin/bash
set -e

echo "=================================================================="
echo "   LAZARUS BLOCKCHAIN ENGINE - CLÚSTER MULTI-VALIDADOR P2P        "
echo "=================================================================="

WORKSPACE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$WORKSPACE_DIR"

BIN="./build/lazarusd"
PROXY_BIN="./build/lazarus-proxy"
CLUSTER_DIR="$HOME/.lazarus_cluster"

echo "🧹 [1/6] Deteniendo instancias previas y liberando puertos..."
killall -9 lazarusd lazarus-proxy 2>/dev/null || true
fuser -k 8080/tcp 8081/tcp 8082/tcp 8083/tcp 2>/dev/null || true
sleep 1

rm -rf "$CLUSTER_DIR"
mkdir -p "$CLUSTER_DIR"

echo "🔨 [2/6] Compilando binarios de consenso ($BIN) y reverse proxy ($PROXY_BIN)..."
go build -o "$BIN" ./cmd/lazarusd
go build -o "$PROXY_BIN" ./cmd/lazarus-proxy

echo "🔑 [3/6] Inicializando nodos validadores (val1, val2, val3)..."
for i in 1 2 3; do
    NODE_HOME="$CLUSTER_DIR/node$i"
    $BIN init "val$i" --chain-id "lazarus-testnet" --home "$NODE_HOME" >/dev/null 2>&1
    
    # Pre-configuración de topología P2P persistente
    mkdir -p "$NODE_HOME/config"
    cat <<EOF > "$NODE_HOME/config/peers.json"
[
  {"url": "127.0.0.1:8081", "moniker": "val1", "is_active": true, "last_seen": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"},
  {"url": "127.0.0.1:8082", "moniker": "val2", "is_active": true, "last_seen": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"},
  {"url": "127.0.0.1:8083", "moniker": "val3", "is_active": true, "last_seen": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"}
]
EOF
done

echo "🔑 [3.5/6] Exportando clave de API para validadores..."
export LAZARUS_API_KEY="lazarus-dev-key-2026"

echo "🚀 [4/6] Levantando validadores con nohup y persistencia en segundo plano..."
nohup $BIN start --home "$CLUSTER_DIR/node1" --api-port ":8081" > "$CLUSTER_DIR/node1.log" 2>&1 &
PID1=$!

nohup $BIN start --home "$CLUSTER_DIR/node2" --api-port ":8082" > "$CLUSTER_DIR/node2.log" 2>&1 &
PID2=$!

nohup $BIN start --home "$CLUSTER_DIR/node3" --api-port ":8083" > "$CLUSTER_DIR/node3.log" 2>&1 &
PID3=$!

echo "💻 [5/6] Levantando Reverse Proxy & Dashboard en 0.0.0.0:8080..."
nohup "$PROXY_BIN" -addr "0.0.0.0:8080" -dir "$WORKSPACE_DIR/dashboard" -val1 "http://127.0.0.1:8081" -val2 "http://127.0.0.1:8082" -val3 "http://127.0.0.1:8083" > "$CLUSTER_DIR/dashboard.log" 2>&1 &
DASH_PID=$!

echo "⏳ [6/6] Verificando salud de la red y proxy inverso REST/RPC..."
READY_COUNT=0
for i in {1..30}; do
    S1=$(curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:8081/status || true)
    S2=$(curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:8082/status || true)
    S3=$(curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:8083/status || true)
    SD=$(curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:8080/ || true)
    SP1=$(curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:8080/api/val1/status || true)

    if [ "$S1" = "200" ] && [ "$S2" = "200" ] && [ "$S3" = "200" ] && [ "$SD" = "200" ] && [ "$SP1" = "200" ]; then
        READY_COUNT=1
        break
    fi
    sleep 0.5
done

if [ $READY_COUNT -ne 1 ]; then
    echo "❌ Advertencia: Uno o más nodos o el proxy inverso demoraron en responder."
    echo "Logs Val1:"; tail -n 10 "$CLUSTER_DIR/node1.log" 2>/dev/null || true
    echo "Logs Val2:"; tail -n 10 "$CLUSTER_DIR/node2.log" 2>/dev/null || true
    echo "Logs Val3:"; tail -n 10 "$CLUSTER_DIR/node3.log" 2>/dev/null || true
    echo "Logs Proxy:"; tail -n 10 "$CLUSTER_DIR/dashboard.log" 2>/dev/null || true
    exit 1
fi

echo "🌱 [7/7] Inyectando datos semilla (Modelo B2B, Oráculo IA y Código WASM)..."
curl -s -X POST http://127.0.0.1:8081/tx -H "Content-Type: application/json" -H "X-Lazarus-Api-Key: $LAZARUS_API_KEY" -d '{"type":"marketplace/MsgRegisterEncryptedModel","creator":"lazarus1creator","model_hash":"0000000000000000000000000000000000000000000000000000000000001234","crypto_scheme":"ckks","fee":"100ulaz"}' >/dev/null
curl -s -X POST http://127.0.0.1:8081/tx -H "Content-Type: application/json" -H "X-Lazarus-Api-Key: $LAZARUS_API_KEY" -d '{"type":"oracle/MsgRegisterFeed","feed_id":"AI_MODEL_WEIGHT","name":"Pesos IA","description":"Pesos modelo oraculo","data_type":"float","creator":"lazarus1creator"}' >/dev/null
curl -s -X POST http://127.0.0.1:8081/tx -H "Content-Type: application/json" -H "X-Lazarus-Api-Key: $LAZARUS_API_KEY" -d '{"type":"wasm/MsgStoreCode","creator":"lazarus1creator","wasm_byte_code":"0061736d01000000","expected_hash":"ff9229035ce59a5abdf3a007623149fed9c01cfd30ab7b1a0a55d277da9c1888"}' >/dev/null
curl -s -X POST http://127.0.0.1:8081/tx -H "Content-Type: application/json" -H "X-Lazarus-Api-Key: $LAZARUS_API_KEY" -d '{"type":"wasm/MsgInstantiateContract","creator":"lazarus1creator","code_id":1,"init_msg":"{\"status\": \"initialized\"}"}' >/dev/null

echo ""
echo "=================================================================="
echo "🎉 CLÚSTER LAZARUS OPERACIONAL Y EN CONEXIÓN P2P"
echo "-> Validador 1 (Líder): http://127.0.0.1:8081 (PID: $PID1)"
echo "-> Validador 2:         http://127.0.0.1:8082 (PID: $PID2)"
echo "-> Validador 3:         http://127.0.0.1:8083 (PID: $PID3)"
echo "-> Reverse Proxy & Dash: http://127.0.0.1:8080 (PID: $DASH_PID)"
echo "   ├── Proxy Val1:      http://127.0.0.1:8080/api/val1/status"
echo "   ├── Proxy Val2:      http://127.0.0.1:8080/api/val2/status"
echo "   └── Proxy Val3:      http://127.0.0.1:8080/api/val3/status"
echo "=================================================================="
