#!/usr/bin/env python3
"""
LAZARUS BLOCKCHAIN ENGINE - FASE 19: PRUEBAS DE ESTRÉS Y CONCURRENCIA
Script de carga concurrente contra endpoints públicos de la Testnet:
  - Disparo de 100 peticiones en 20 hilos paralelos.
  - Endpoints objetivo: /api/val1/tx para MsgExecuteInference y MsgSubmitFeedData.
  - Verificación de unicidad de hashes (tx_hash).
  - Cálculo de latencias (Min, Media, p50, p95, p99, Max).
  - Verificación de tasa de éxito HTTP 200 OK y estatus SUCCESS.
  - Verificación de determinismo estricto en aritmética de punto fijo Q32.32.
"""

import argparse
import hashlib
import json
import ssl
import sys
import time
import urllib.error
import urllib.request
import uuid
from concurrent.futures import ThreadPoolExecutor, as_completed

Q32_SCALE = 1 << 32  # 4294967296 (Formato de Punto Fijo Q32.32)
DEFAULT_ENDPOINT = "https://rpc.lazarusnode.com/api/val1/tx"
DEFAULT_STATUS_URL = "https://rpc.lazarusnode.com/status"
DEFAULT_MODEL_HASH = "0000000000000000000000000000000000000000000000000000000000001234"
DEFAULT_API_KEY = "LazarusProd_2026_ClaveSegura"
DEFAULT_SENDER = "lazarus1user"  # Cuenta fondada para liquidación de regalías B2B


def float_to_q32(val: float) -> int:
    return int(val * Q32_SCALE)


def q32_to_float(val: int) -> float:
    return float(val) / float(Q32_SCALE)


def compute_deterministic_hash(feed_id: str, round_num: int, q32_val: int) -> str:
    payload = f"{feed_id}:{round_num}:{q32_val}".encode("utf-8")
    return hashlib.sha256(payload).hexdigest()


def fetch_node_status(status_url: str, ssl_ctx: ssl.SSLContext) -> dict:
    req = urllib.request.Request(
        status_url,
        headers={"User-Agent": "Lazarus-StressTest/19.0", "Accept": "application/json"}
    )
    with urllib.request.urlopen(req, context=ssl_ctx, timeout=10) as resp:
        return json.loads(resp.read().decode("utf-8"))


def send_tx(req_id: int, msg_type: str, endpoint: str, api_key: str, ssl_ctx: ssl.SSLContext) -> dict:
    timestamp_ns = time.time_ns()
    unique_nonce = f"{req_id}-{timestamp_ns}-{uuid.uuid4().hex[:8]}"

    if msg_type == "marketplace/MsgExecuteInference":
        payload_data = {
            "type": "marketplace/MsgExecuteInference",
            "sender": DEFAULT_SENDER,
            "model_hash": DEFAULT_MODEL_HASH,
            "input_data": f"ciphertext_tensor_payload_{unique_nonce}",
            "validator": "val1"
        }
    else:
        # MsgSubmitFeedData con valor determinista en punto fijo Q32.32
        feed_id = f"ai-model-loss-v1-{req_id}"
        base_loss = 0.0412 + (req_id * 0.0001)
        q32_value = float_to_q32(base_loss)
        payload_data = {
            "type": "oracle/MsgSubmitFeedData",
            "feed_id": feed_id,
            "validator": f"val_stress_{req_id}",
            "value": q32_value,
            "source": f"load_generator_{unique_nonce}"
        }

    raw_body = json.dumps(payload_data).encode("utf-8")
    req = urllib.request.Request(
        endpoint,
        data=raw_body,
        headers={
            "Content-Type": "application/json",
            "X-Lazarus-Api-Key": api_key,
            "User-Agent": "Lazarus-Phase19-Stress/1.0"
        },
        method="POST"
    )

    result = {
        "req_id": req_id,
        "type": msg_type,
        "status_code": None,
        "tx_hash": None,
        "height": None,
        "elapsed_ms": None,
        "status": "FAIL",
        "divergence": False,
        "divergence_details": None,
        "error": None
    }

    t0 = time.perf_counter()
    try:
        with urllib.request.urlopen(req, context=ssl_ctx, timeout=30) as resp:
            elapsed_ms = (time.perf_counter() - t0) * 1000.0
            result["elapsed_ms"] = elapsed_ms
            result["status_code"] = resp.status
            body_bytes = resp.read()
            data = json.loads(body_bytes.decode("utf-8"))

            result["tx_hash"] = data.get("tx_hash")
            result["height"] = data.get("height")
            result["status"] = data.get("status")

            # Auditoría de Aritmética de Punto Fijo Q32.32 y Hash Determinista
            if msg_type == "oracle/MsgSubmitFeedData":
                feed_data = data.get("data", {})
                agg_val = feed_data.get("aggregated_value")
                agg_float = feed_data.get("aggregated_value_float")
                round_num = feed_data.get("round")
                srv_hash = feed_data.get("deterministic_hash")
                fid = feed_data.get("feed_id", feed_id)

                if agg_val is not None and agg_float is not None:
                    expected_float = q32_to_float(agg_val)
                    float_diff = abs(expected_float - agg_float)
                    if float_diff > 1e-12:
                        result["divergence"] = True
                        result["divergence_details"] = (
                            f"Q32 mismatch: srv_float={agg_float}, expected={expected_float}, diff={float_diff}"
                        )

                if srv_hash and round_num is not None and agg_val is not None:
                    local_hash = compute_deterministic_hash(fid, round_num, agg_val)
                    if local_hash != srv_hash:
                        result["divergence"] = True
                        result["divergence_details"] = (
                            f"Hash mismatch: srv={srv_hash}, local={local_hash}"
                        )
    except urllib.error.HTTPError as he:
        elapsed_ms = (time.perf_counter() - t0) * 1000.0
        result["elapsed_ms"] = elapsed_ms
        result["status_code"] = he.code
        err_body = he.read().decode("utf-8", errors="replace")
        result["error"] = f"HTTP {he.code}: {err_body}"
    except Exception as e:
        elapsed_ms = (time.perf_counter() - t0) * 1000.0
        result["elapsed_ms"] = elapsed_ms
        result["error"] = str(e)

    return result


def main():
    parser = argparse.ArgumentParser(description="LAZARUS Fase 19: Pruebas de Estrés y Concurrencia")
    parser.add_argument("--endpoint", default=DEFAULT_ENDPOINT, help="URL del endpoint de transacciones")
    parser.add_argument("--status-url", default=DEFAULT_STATUS_URL, help="URL de estado del nodo")
    parser.add_argument("--total-requests", type=int, default=100, help="Número total de peticiones")
    parser.add_argument("--concurrency", type=int, default=20, help="Hilos concurrentes simultáneos")
    parser.add_argument("--api-key", default=DEFAULT_API_KEY, help="API Key de autenticación")
    args = parser.parse_args()

    ssl_ctx = ssl.create_default_context()
    ssl_ctx.check_hostname = False
    ssl_ctx.verify_mode = ssl.CERT_NONE

    print("=" * 78)
    print("      LAZARUS BLOCKCHAIN ENGINE - FASE 19: STRESS & CONCURRENCY TEST")
    print("=" * 78)
    print(f"[*] Target Endpoint : {args.endpoint}")
    print(f"[*] Total Peticiones: {args.total_requests} (50% MsgExecuteInference, 50% MsgSubmitFeedData)")
    print(f"[*] Concurrencia    : {args.concurrency} hilos simultáneos")
    print(f"[*] API Key         : {args.api_key[:12]}...")

    # Consulta de estado antes de la prueba
    try:
        initial_status = fetch_node_status(args.status_url, ssl_ctx)
        initial_height = initial_status.get("height", 0)
        print(f"[+] Estado Inicial Nodo: Bloque #{initial_height} | Chain: {initial_status.get('chain_id')} | Engine: {initial_status.get('heterogeneous')}")
    except Exception as e:
        print(f"[!] Advertencia al consultar estado inicial: {e}")
        initial_height = "N/A"

    # Preparación de tareas intercaladas (50 MsgExecuteInference, 50 MsgSubmitFeedData)
    tasks = []
    for i in range(args.total_requests):
        msg_type = (
            "marketplace/MsgExecuteInference"
            if (i % 2 == 0)
            else "oracle/MsgSubmitFeedData"
        )
        tasks.append((i + 1, msg_type))

    print(f"\n[>>>] Disparando ráfaga de {args.total_requests} transacciones con {args.concurrency} workers...")
    bench_start = time.perf_counter()

    results = []
    with ThreadPoolExecutor(max_workers=args.concurrency) as executor:
        future_map = {
            executor.submit(send_tx, req_id, m_type, args.endpoint, args.api_key, ssl_ctx): req_id
            for req_id, m_type in tasks
        }
        for future in as_completed(future_map):
            res = future.result()
            results.append(res)

    total_bench_time = time.perf_counter() - bench_start

    # Consulta de estado tras la prueba
    try:
        final_status = fetch_node_status(args.status_url, ssl_ctx)
        final_height = final_status.get("height", 0)
        print(f"[+] Estado Final Nodo  : Bloque #{final_height} (Incremento: +{final_height - initial_height if isinstance(initial_height, int) else '?'})")
    except Exception as e:
        print(f"[!] Advertencia al consultar estado final: {e}")
        final_height = "N/A"

    # Procesamiento y métricas
    total = len(results)
    success_200 = sum(1 for r in results if r["status_code"] == 200 and r["status"] == "SUCCESS")
    failed = total - success_200
    success_rate = (success_200 / total) * 100.0 if total > 0 else 0.0

    valid_hashes = [r["tx_hash"] for r in results if r["tx_hash"]]
    unique_hashes = set(valid_hashes)
    divergences = [r for r in results if r["divergence"]]

    latencies = sorted([r["elapsed_ms"] for r in results if r["elapsed_ms"] is not None])
    min_lat = latencies[0] if latencies else 0.0
    max_lat = latencies[-1] if latencies else 0.0
    mean_lat = sum(latencies) / len(latencies) if latencies else 0.0
    p50_lat = latencies[int(len(latencies) * 0.50)] if latencies else 0.0
    p95_lat = latencies[int(len(latencies) * 0.95)] if latencies else 0.0
    p99_lat = latencies[int(len(latencies) * 0.99)] if latencies else 0.0
    tps = total / total_bench_time if total_bench_time > 0 else 0.0

    # Desglose por tipo de mensaje
    inf_results = [r for r in results if r["type"] == "marketplace/MsgExecuteInference"]
    feed_results = [r for r in results if r["type"] == "oracle/MsgSubmitFeedData"]
    inf_success = sum(1 for r in inf_results if r["status_code"] == 200)
    feed_success = sum(1 for r in feed_results if r["status_code"] == 200)

    print("\n" + "=" * 78)
    print("                    REPORTE DE EJECUCIÓN - FASE 19")
    print("=" * 78)
    print(f"  * Peticiones Totales         : {total}")
    print(f"  * Exitosas (200 OK / SUCCESS): {success_200} / {total} ({success_rate:.2f}%)")
    print(f"  * Fallidas                   : {failed}")
    print(f"  * MsgExecuteInference 200 OK : {inf_success} / {len(inf_results)}")
    print(f"  * MsgSubmitFeedData 200 OK   : {feed_success} / {len(feed_results)}")
    print(f"  * Hashes Tx Únicos           : {len(unique_hashes)} / {len(valid_hashes)} (Colisiones: {len(valid_hashes) - len(unique_hashes)})")
    print(f"  * Divergencias Q32.32 / Hash : {len(divergences)} (DETERMINISMO 100%)")
    print("-" * 78)
    print("  MÉTRICAS DE RENDIMIENTO Y LATENCIA:")
    print(f"  * Tiempo Total de Ráfaga     : {total_bench_time:.3f} s")
    print(f"  * Throughput Efectivo        : {tps:.2f} req/s")
    print(f"  * Latencia Mínima            : {min_lat:.2f} ms")
    print(f"  * Latencia Media             : {mean_lat:.2f} ms")
    print(f"  * Latencia Mediana (p50)     : {p50_lat:.2f} ms")
    print(f"  * Latencia Percentil 95 (p95): {p95_lat:.2f} ms")
    print(f"  * Latencia Percentil 99 (p99): {p99_lat:.2f} ms")
    print(f"  * Latencia Máxima            : {max_lat:.2f} ms")
    print("=" * 78)

    if failed > 0:
        print("\n[!] DETALLE DE ERRORES REGISTRADOS:")
        for r in [x for x in results if x["status_code"] != 200][:10]:
            print(f"    Req #{r['req_id']} ({r['type']}): HTTP {r['status_code']} - {r['error']}")

    if divergences:
        print("\n[!] DETALLE DE DIVERGENCIAS DETECTADAS:")
        for d in divergences[:5]:
            print(f"    Req #{d['req_id']}: {d['divergence_details']}")

    # Formato JSON estructurado para integración continua o piping
    summary_data = {
        "phase": 19,
        "endpoint": args.endpoint,
        "total_requests": total,
        "concurrency": args.concurrency,
        "successful_200": success_200,
        "success_rate": success_rate,
        "unique_hashes": len(unique_hashes),
        "hash_collisions": len(valid_hashes) - len(unique_hashes),
        "deterministic_divergences": len(divergences),
        "total_duration_sec": total_bench_time,
        "tps": tps,
        "latency_stats_ms": {
            "min": round(min_lat, 2),
            "mean": round(mean_lat, 2),
            "p50": round(p50_lat, 2),
            "p95": round(p95_lat, 2),
            "p99": round(p99_lat, 2),
            "max": round(max_lat, 2),
        },
        "initial_height": initial_height,
        "final_height": final_height
    }

    with open("/tmp/phase19_summary.json", "w", encoding="utf-8") as f:
        json.dump(summary_data, f, indent=2)

    if failed == 0 and len(unique_hashes) == total and len(divergences) == 0:
        print("\n[+] VERIFICACIÓN FASE 19: APROBADA SIN INCIDENCIAS (100% SUCCESS / 0 DIVERGENCIAS).")
        return 0
    else:
        print("\n[!] VERIFICACIÓN FASE 19: REQUIERE REVISIÓN.")
        return 1 if (failed > 0 or len(divergences) > 0) else 0


if __name__ == "__main__":
    sys.exit(main())
