#!/usr/bin/env bash
# ==============================================================================
# LAZARUS BLOCKCHAIN ENGINE - 24/7 SLA MONITOR & AUTO-RECOVERY WATCHDOG (FASE 20)
# ==============================================================================
# Monitorea continuamente cada 60s:
# 1. 200 OK y latencia (ms) de https://lazarusnode.com y https://rpc.lazarusnode.com
# 2. Incremento real de altura de bloque en el consenso determinista
# 3. Latencia y disponibilidad del endpoint de oráculos /api/val1/tx
# 4. Auto-recuperación de contenedores Docker del clúster si alguno cae
# ==============================================================================

set -u

# Configuración de producción
INTERVAL_SEC="${INTERVAL_SEC:-60}"
DOCKER_COMPOSE_DIR="${DOCKER_COMPOSE_DIR:-/opt/lazarus-blockchain}"
STATE_FILE="${STATE_FILE:-/tmp/lazarus_watchdog_state}"
LOG_FILE="${LOG_FILE:-/var/log/lazarus_watchdog.log}"
API_KEY="${LAZARUS_API_KEY:-LazarusProd_2026_ClaveSegura}"

DASHBOARD_URL="https://lazarusnode.com"
RPC_URL="https://rpc.lazarusnode.com"
ORACLE_URL="https://lazarusnode.com/api/val1/tx"

# Umbrales SLA de latencia en milisegundos
DASHBOARD_MAX_LATENCY_MS=1500
RPC_MAX_LATENCY_MS=500
ORACLE_MAX_LATENCY_MS=800

CONTAINERS=("lazarus-val1" "lazarus-val2" "lazarus-val3" "lazarus-dashboard" "lazarus-proxy")

RUN_ONCE=false
if [[ "${1:-}" == "--once" || "${1:-}" == "-1" ]]; then
    RUN_ONCE=true
fi

# Función de log formateado a consola y archivo
log_msg() {
    local level="$1"
    local message="$2"
    local ts
    ts=$(date -u +"%Y-%m-%d %H:%M:%S UTC")
    local line="[$ts] [$level] $message"
    echo "$line"
    if [[ -w "$(dirname "$LOG_FILE")" ]] || [[ -w "$LOG_FILE" ]]; then
        echo "$line" >> "$LOG_FILE" 2>/dev/null || true
    fi
}

# Medición de latencia y código HTTP
check_http_endpoint() {
    local url="$1"
    local name="$2"
    local max_ms="$3"
    local headers=("${@:4}")

    local curl_cmd=(curl -k -s -o /dev/null -w "%{http_code} %{time_total}" --connect-timeout 5 --max-time 10)
    for h in "${headers[@]}"; do
        curl_cmd+=(-H "$h")
    done
    curl_cmd+=("$url")

    local res
    res=$("${curl_cmd[@]}" 2>/dev/null || echo "000 0.000")
    local code
    code=$(echo "$res" | awk '{print $1}')
    local time_sec
    time_sec=$(echo "$res" | awk '{print $2}')
    local time_ms
    time_ms=$(awk -v t="$time_sec" 'BEGIN {printf "%.2f", t * 1000}')

    if [[ "$code" == "200" ]]; then
        local is_slow
        is_slow=$(awk -v ms="$time_ms" -v max="$max_ms" 'BEGIN {print (ms > max) ? 1 : 0}')
        if [[ "$is_slow" -eq 1 ]]; then
            log_msg "WARN" "SLA Degradado: $name ($url) respondio HTTP 200 pero latencia=${time_ms}ms supera umbral (${max_ms}ms)"
        else
            log_msg "INFO" "SLA Cumplido: $name ($url) -> HTTP 200 OK | Latencia: ${time_ms}ms"
        fi
        return 0
    else
        log_msg "CRIT" "Alerta SLA: $name ($url) respondio HTTP $code (esperado 200) | Latencia: ${time_ms}ms"
        return 1
    fi
}

# Verificación de avance de consenso
check_consensus_height() {
    local status_url="${RPC_URL}/status"
    local resp
    resp=$(curl -k -s --connect-timeout 5 --max-time 10 "$status_url" 2>/dev/null || echo "{}")
    
    local curr_height
    curr_height=$(echo "$resp" | grep -o '"height":[0-9]*' | cut -d: -f2 || echo "")

    if [[ -z "$curr_height" || "$curr_height" -eq 0 ]]; then
        log_msg "CRIT" "Consenso: Imposible obtener altura de bloque desde $status_url (Respuesta: $resp)"
        return 1
    fi

    local prev_height=0
    if [[ -f "$STATE_FILE" ]]; then
        prev_height=$(cat "$STATE_FILE" 2>/dev/null || echo "0")
    fi

    if [[ "$prev_height" -gt 0 ]]; then
        local delta=$((curr_height - prev_height))
        if [[ $delta -gt 0 ]]; then
            log_msg "INFO" "Consenso SLA: Altura de bloque = $curr_height (+${delta} bloques procesados) -> MOTOR ACTIVO"
        elif [[ $delta -eq 0 ]]; then
            log_msg "WARN" "Consenso SLA: Altura de bloque estancada en $curr_height (sin incremento en este ciclo)"
        else
            log_msg "CRIT" "Consenso SLA: Disminucion anomala de altura de bloque ($prev_height -> $curr_height)"
        fi
    else
        log_msg "INFO" "Consenso SLA: Altura de bloque inicial = $curr_height (Registro de estado establecido)"
    fi

    echo "$curr_height" > "$STATE_FILE"
    return 0
}

# Auto-recuperación de contenedores Docker
check_and_recover_containers() {
    local all_healthy=true
    local healthy_count=0
    local total_count=${#CONTAINERS[@]}

    for container in "${CONTAINERS[@]}"; do
        local running
        running=$(docker inspect -f '{{.State.Running}}' "$container" 2>/dev/null || echo "false")
        
        if [[ "$running" == "true" ]]; then
            ((healthy_count++))
        else
            all_healthy=false
            log_msg "CRIT" "Auto-Recuperacion: Contenedor '$container' DETENIDO o INACCESIBLE. Iniciando reinicio de emergencia..."
            
            # Intento 1: docker restart
            docker restart "$container" >/dev/null 2>&1 || true
            sleep 2

            # Verificacion post-reinicio
            running=$(docker inspect -f '{{.State.Running}}' "$container" 2>/dev/null || echo "false")
            if [[ "$running" != "true" && -d "$DOCKER_COMPOSE_DIR" ]]; then
                log_msg "WARN" "Reinicio simple fallido para '$container'. Ejecutando 'docker compose up -d'..."
                (cd "$DOCKER_COMPOSE_DIR" && docker compose up -d "$container" >/dev/null 2>&1 || true)
                sleep 3
                running=$(docker inspect -f '{{.State.Running}}' "$container" 2>/dev/null || echo "false")
            fi

            if [[ "$running" == "true" ]]; then
                log_msg "INFO" "Auto-Recuperacion: Contenedor '$container' recuperado exitosamente y en ejecucion."
                ((healthy_count++))
            else
                log_msg "CRIT" "Auto-Recuperacion FALLIDA: No fue posible levantar el contenedor '$container'."
            fi
        fi
    done

    if [[ "$all_healthy" == "true" ]]; then
        log_msg "INFO" "Cluster Docker SLA: Todos los contenedores operativos ($healthy_count/$total_count): ${CONTAINERS[*]}"
    else
        log_msg "WARN" "Cluster Docker SLA: Estado parcial de contenedores ($healthy_count/$total_count)."
    fi
}

# Ciclo único de verificación
run_monitoring_cycle() {
    log_msg "INFO" "=== INICIO DE CHEQUEO SLA 24/7 & WATCHDOG LAZARUS ==="

    # 1. Dashboard Web HTTPS
    check_http_endpoint "$DASHBOARD_URL" "Dashboard Web" "$DASHBOARD_MAX_LATENCY_MS"

    # 2. RPC Consenso HTTPS
    check_http_endpoint "$RPC_URL" "RPC Consenso" "$RPC_MAX_LATENCY_MS"

    # 3. Incremento real de altura de bloque
    check_consensus_height

    # 4. Latencia endpoint de oráculos /api/val1/tx
    check_http_endpoint "$ORACLE_URL" "Oraculo /api/val1/tx" "$ORACLE_MAX_LATENCY_MS" "X-Lazarus-Api-Key: $API_KEY"

    # 5. Verificación de contenedores y auto-recuperación
    check_and_recover_containers

    log_msg "INFO" "=== FIN DE CHEQUEO SLA (Proximo escaneo en ${INTERVAL_SEC}s) ==="
}

# Manejo de señales de terminación
cleanup() {
    log_msg "INFO" "Recibida senal de terminacion. Deteniendo lazarus-watchdog..."
    exit 0
}
trap cleanup SIGINT SIGTERM

# Modo de ejecucion
if [[ "$RUN_ONCE" == "true" ]]; then
    run_monitoring_cycle
    exit 0
fi

log_msg "INFO" "Iniciando servicio de monitoreo continuo LAZARUS SLA Watchdog (Intervalo: ${INTERVAL_SEC}s)"
while true; do
    run_monitoring_cycle
    sleep "$INTERVAL_SEC"
done
