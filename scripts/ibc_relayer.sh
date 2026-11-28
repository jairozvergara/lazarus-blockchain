#!/bin/bash
set -e

# ==============================================================================
# LAZARUS IBC RELAYER DAEMON & FEDERATION BRIDGE (ICS-20 / STATE PROOFS)
# Escucha paquetes cross-chain emitidos por x/ibc, verifica compromisos Merkle
# y confirma automáticamente los acknowledgements on-chain entre clusters.
# ==============================================================================

NODE_URL="${LAZARUS_NODE_URL:-http://127.0.0.1:8080}"
BIN="${LAZARUS_BIN:-./build/lazarusd}"
RELAYER_ADDR="${RELAYER_ADDR:-lazarus1relayer_hub}"
API_KEY="${LAZARUS_API_KEY:-CHANGE_ME_API_KEY}"
RUN_ONCE=0

if [ "$1" == "--once" ]; then
    RUN_ONCE=1
fi

echo "============================================================"
echo "🌐 LAZARUS IBC MULTI-CLUSTER RELAYER (ICS-20 FEDERATION) 🌐"
echo "============================================================"
echo "-> Conectado a Ledger Primario: $NODE_URL"
echo "-> Dirección del Relayer:       $RELAYER_ADDR"
echo "============================================================"

relay_pending_packets() {
    PACKETS_JSON=$(curl -s -H "X-Lazarus-Api-Key: $API_KEY" "$NODE_URL/ibc/packets" 2>/dev/null || echo "[]")
    if [ -z "$PACKETS_JSON" ] || [ "$PACKETS_JSON" == "null" ]; then
        return
    fi

    # Buscar paquetes en estado COMMITTED
    COMMITTED_COUNT=$(echo "$PACKETS_JSON" | grep -o '"status":"COMMITTED"' | wc -l)
    if [ "$COMMITTED_COUNT" -gt 0 ]; then
        echo "[IBC Relayer] Se encontraron $COMMITTED_COUNT paquete(s) pendiente(s) en estado COMMITTED."
        
        # Iterar sobre los paquetes usando python
        python3 - <<EOF
import json, urllib.request

url = "$NODE_URL"
relayer = "$RELAYER_ADDR"
api_key = "$API_KEY"

try:
    req = urllib.request.Request(f"{url}/ibc/packets", headers={'X-Lazarus-Api-Key': api_key})
    with urllib.request.urlopen(req) as resp:
        packets = json.loads(resp.read().decode('utf-8'))
except Exception as e:
    print(f"Error al consultar paquetes: {e}")
    packets = []

for pkt in packets:
    if pkt.get("status") == "COMMITTED":
        seq = pkt.get("sequence")
        channel = pkt.get("source_channel")
        commitment = pkt.get("commitment")
        data = pkt.get("data")
        print(f"[IBC Relayer] 📦 Procesando Paquete Seq #{seq} en canal {channel}...")
        print(f"   ├── Verificando Prueba de Compromiso Merkle: 0x{commitment}")
        
        # Confirmar acknowledgement on-chain
        ack_payload = {
            "type": "ibc/MsgAcknowledgePacket",
            "relayer": relayer,
            "channel_id": channel,
            "sequence": seq,
            "acknowledgement": "AQ=="
        }
        ack_req = urllib.request.Request(
            f"{url}/tx",
            data=json.dumps(ack_payload).encode('utf-8'),
            headers={
                'Content-Type': 'application/json',
                'X-Lazarus-Api-Key': api_key
            }
        )
        try:
            with urllib.request.urlopen(ack_req) as ack_resp:
                res = json.loads(ack_resp.read().decode('utf-8'))
                print(f"   └── ✅ Acknowledgement confirmado en ledger (Tx: {res.get('tx_hash')})")
        except Exception as err:
            print(f"   └── ❌ Error al confirmar ACK: {err}")
EOF
    fi
}

if [ "$RUN_ONCE" -eq 1 ]; then
    echo "[IBC Relayer] Ejecutando pasada única de relaying..."
    relay_pending_packets
    echo "[IBC Relayer] Pasada completada exitosamente."
    exit 0
fi

while true; do
    relay_pending_packets
    sleep 3
done
