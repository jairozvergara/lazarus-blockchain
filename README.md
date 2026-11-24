# LAZARUS ($LAZARUSD)

Lazarus Zero-Data On-Chain B2B SDK and Blockchain Node. A high-performance, deterministic computational blockchain engine designed for confidential AI model execution, Paillier/CKKS partially homomorphic encryption (PHE), recursive zk-STARK verification (Plonky3), deterministic fixed-point Q32.32 state consensus, CosmWasm smart contracts, and cross-chain IBC interoperability.

---

## Arquitectura del Sistema (Fases 1 a 17)

1. **Fase 1**: Núcleo determinista en Rust (`lazarus-math-core`) con tensores Q32.32 y puente CGO/FFI.
2. **Fase 2**: Módulos Proto y Cosmos-SDK del Marketplace PHE y economía de regalías en `$LAZARUSD` (70% Creador / 30% Validador).
3. **Fase 3**: Motor de Consenso Determinista y Zero-Data On-Chain para inferencia confidencial.
4. **Fase 4**: Oráculos de Datos Deterministas para IA (`x/oracle`) con feeds de pérdida y precisión.
5. **Fase 5**: Verificación y pruebas sucintas zk-STARK / Plonky3 para Sharding de Estado.
6. **Fase 6**: Interoperabilidad Cross-Chain vía IBC (`x/ibc`).
7. **Fase 7**: Gobernanza On-Chain (`x/gov`) con Canary Upgrades y votación ponderada.
8. **Fase 8**: Explorador de Bloques en Vivo y Dashboard de Métricas Testnet.
9. **Fase 9**: SDKs B2B en Python y TypeScript/JavaScript con Zero-Data On-Chain.
10. **Fase 10**: Empaquetado Multi-Stage en Docker, Benchmarking y Auditoría de Consenso.
11. **Fase 11**: Exportador nativo de métricas Prometheus (`/metrics`).
12. **Fase 12**: Módulo CosmWasm (`x/wasm`) con sandbox determinista.
13. **Fase 13**: Relayer IBC off-chain y asentamiento de liquidez.
14. **Fase 14**: Arbitraje de pruebas de fraude y Slashing penalizador de validadores deshonestos.
15. **Fase 15**: Agregación Recursiva zk-STARK (Plonky3) y Feeds IBC Q32.32.
16. **Fase 16**: Desafío Remoto ZK (Fraud Challenge Packet) vía IBC.
17. **Fase 17 (Endurecimiento de Producción y VPS)**:
    - **Seguridad HTTP & API**: Rate-limiting por IP mediante ventana deslizante thread-safe contra ataques de denegación de servicio.
    - **CORS Configurable**: Restricción de orígenes cruzados vía `LAZARUS_ALLOWED_ORIGINS` y manejo de pre-flight `OPTIONS`.
    - **Autenticación API Key**: Protección de endpoints mutables (`/tx`, `/computation/submit-task`, `/p2p/register`) mediante la cabecera `X-Lazarus-Api-Key`.
    - **Dashboard Dinámico**: Detección en tiempo real de `window.location.hostname` y protocolo HTTPS, sin IPs fijas ni endpoints hardcodeados.
    - **Reverse Proxy Nginx SSL**: Enrutamiento optimizado de 3 validadores, dashboard estático, compresión Gzip y terminación TLS 1.2/1.3.

---

## Guía Rápida Local

### Compilar y Ejecutar Tests E2E de Nodo
```bash
./test_e2e_node.sh
```

### Ejecutar Tests Unitarios de Seguridad y Consenso
```bash
go test -v ./...
```

### Levantar Clúster Multi-Validador Localmente (Shell)
```bash
./scripts/local_cluster.sh
```
- **Dashboard Web**: http://localhost:8080
- **Validador 1**: http://localhost:8081
- **Validador 2**: http://localhost:8082
- **Validador 3**: http://localhost:8083

---

## Guía de Despliegue en Producción (VPS Ubuntu 22.04 / 24.04 LTS)

Esta guía detalla el despliegue del clúster multi-validador LAZARUS con volúmenes persistentes, dashboard y proxy inverso Nginx con SSL en un servidor virtual privado (VPS).

### 1. Requisitos Previos del Sistema
- **SO Recomendado**: Ubuntu 22.04 LTS o 24.04 LTS (x86_64 o ARM64).
- **Especificaciones Mínimas**: 2 vCPUs, 4 GB de RAM, 40 GB SSD.
- **Acceso Root** o usuario con privilegios `sudo`.

Actualiza los paquetes del sistema e instala dependencias base:
```bash
sudo apt-get update && sudo apt-get upgrade -y
sudo apt-get install -y curl git jq openssl ufw ca-certificates
```

### 2. Instalación de Docker y Docker Compose
Instala Docker Engine oficial y el plugin Docker Compose:
```bash
# Agregar la llave GPG oficial de Docker
sudo install -m 0755 -d /etc/apt/keyrings
sudo curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
sudo chmod a+r /etc/apt/keyrings/docker.asc

# Agregar repositorio oficial
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

# Permitir a tu usuario ejecutar Docker sin sudo (opcional)
sudo usermod -aG docker $USER
```

### 3. Configuración del Firewall (UFW)
Abre únicamente los puertos necesarios:
```bash
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow 22/tcp      # Acceso SSH
sudo ufw allow 80/tcp      # HTTP (Nginx)
sudo ufw allow 443/tcp     # HTTPS / SSL (Nginx)
sudo ufw allow 26656/tcp   # Sockets P2P de consenso Tendermint/CometBFT
sudo ufw enable
```

### 4. Clonación del Repositorio y Configuración de Variables de Entorno
Clona el repositorio en `/opt/lazarus` o en el directorio deseado:
```bash
git clone https://github.com/your-org/lazarus.git /opt/lazarus
cd /opt/lazarus
```

Crea un archivo `.env` de producción para configurar la seguridad:
```bash
cat <<EOF > .env
# Clave secreta para autorizar transacciones mutables (X-Lazarus-Api-Key)
LAZARUS_API_KEY=$(openssl rand -hex 24)

# Orígenes CORS permitidos (reemplaza con tu dominio de producción)
LAZARUS_ALLOWED_ORIGINS=https://lazarus.yourdomain.com,http://localhost:8080

# Límite de peticiones por segundo por IP
LAZARUS_RATE_LIMIT_RPS=80
EOF
```

### 5. Configuración de Certificados SSL (HTTPS)
El clúster incluye certificados auto-firmados en `nginx/certs/` para pruebas inmediatas. Para producción con un dominio público (`lazarus.yourdomain.com`), genera certificados válidos con **Certbot / Let's Encrypt**:

```bash
# Instalar Certbot
sudo apt-get install -y certbot

# Detener temporalmente servicios en puerto 80 para emitir el certificado
sudo certbot certonly --standalone -d lazarus.yourdomain.com

# Copiar los certificados al directorio del proxy
sudo cp /etc/letsencrypt/live/lazarus.yourdomain.com/fullchain.pem /opt/lazarus/nginx/certs/fullchain.pem
sudo cp /etc/letsencrypt/live/lazarus.yourdomain.com/privkey.pem /opt/lazarus/nginx/certs/privkey.pem
sudo chmod 644 /opt/lazarus/nginx/certs/*.pem
```

### 6. Despliegue con Docker Compose
Inicia todos los contenedores en modo desacoplado (`detached`):
```bash
docker compose up -d --build
```

Verifica que los 5 contenedores estén en estado `Up`:
```bash
docker compose ps
```
Salida esperada:
```
NAME                IMAGE              STATUS              PORTS
lazarus-val1        lazarus-val1       Up                  0.0.0.0:8081->8081/tcp, 0.0.0.0:26656->26656/tcp
lazarus-val2        lazarus-val2       Up                  0.0.0.0:8082->8082/tcp
lazarus-val3        lazarus-val3       Up                  0.0.0.0:8083->8083/tcp
lazarus-dashboard   lazarus-dashboard  Up                  0.0.0.0:8080->8080/tcp
lazarus-proxy       nginx:alpine       Up                  0.0.0.0:80->80/tcp, 0.0.0.0:443->443/tcp
```

### 7. Verificación de Salud y Endpoints
Comprueba que los validadores responden a través del proxy inverso:
```bash
# Estado del Validador 1
curl -s http://localhost/val1/status | jq

# Métricas Prometheus del Validador 1
curl -s http://localhost/val1/metrics

# Probar rechazo sin API Key en endpoints mutables
curl -i -X POST http://localhost/val1/tx -H "Content-Type: application/json" -d '{"type":"unknown"}'
# -> Retorna HTTP 401 Unauthorized

# Probar autorización con API Key válida
API_KEY=$(grep LAZARUS_API_KEY .env | cut -d'=' -f2)
curl -i -X POST http://localhost/val1/tx -H "Content-Type: application/json" -H "X-Lazarus-Api-Key: $API_KEY" -d '{"type":"unknown"}'
# -> Retorna HTTP 400 Bad Request (Error de payload, no 401)
```

### 8. Acceso al Dashboard
- Abre tu navegador en `https://lazarus.yourdomain.com` (o `http://<IP-VPS>`).
- En la barra superior, introduce tu `X-Lazarus-Api-Key` configurada en el archivo `.env`. El navegador la guardará automáticamente en `localStorage` y autorizará todas las transacciones de inferencia, despliegue WASM y transferencias IBC.

### 9. Persistencia de Datos y Mantenimiento
- Los datos de consenso, estado y llaves privadas están alojados en volúmenes Docker nombrados:
  - `val1_data`
  - `val2_data`
  - `val3_data`
- Para reiniciar o actualizar el clúster sin perder estado:
  ```bash
  docker compose down
  git pull origin main
  docker compose up -d --build
  ```
- Para realizar una copia de seguridad del estado:
  ```bash
  docker run --rm -v val1_data:/data -v $(pwd):/backup debian:bookworm-slim tar czf /backup/val1_backup.tar.gz -C /data .
  ```
