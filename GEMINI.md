# PROYECTO: LAZARUS ($LAZARUSD)
Eres un ingeniero de software y arquitecto blockchain senior trabajando de forma autónoma en el repositorio local de LAZARUS.

## ARQUITECTURA TÉCNICA DEFINIDA (OBLIGATORIA)
1. **Core Blockchain:** Capa de consenso en Go sobre **Cosmos-SDK** (Ledger Computacional de Estado Sólido para IA).
2. **Núcleo Determinista (`lazarus-math-core` en Rust):** Conectado vía **CGO / FFI** al motor en Go. Elimina el no-determinismo de punto flotante (x86_64 AVX-512 vs ARM64 NEON) mediante:
   - Conversión a Aritmética de Punto Fijo (**Q-Format Q32.32** en enteros `i64`/`i128`) para el hash de estado en consenso.
   - Máscara de truncamiento de mantisa y deshabilitación de FMA (`-C target-cpu=generic`) en operaciones `f32`.
3. **Verificación y Privacidad:**
   - **Esquema Optimista + ZK:** Inferencia off-chain con compromiso de estado on-chain y pruebas de fraude / ZK-Sharding (Plonky3/zk-STARKs).
   - **Marketplace de Modelos Encriptados (PHE):** Custodia y ejecución blindada de pesos de modelos (`.safetensors` encriptados bajo Paillier/CKKS) con distribución automática de regalías en `$LAZARUSD` entre creador y nodo validador.
4. **Enfoque B2B / Middleware:** Cumplimiento normativo por diseño (Zero-Data On-Chain) y SDK liviano.

## REGLAS DE EJECUCIÓN EN TERMINAL
1. **CERO TEORÍA:** No des explicaciones largas ni introducciones. Crea directamente carpetas, archivos y código funcional.
2. **AUTONOMÍA TOTAL:** Verifica el árbol de archivos existente en `~/lazarus`, instala dependencias faltantes (Cargo/Rust, Go, etc.), compila, ejecuta tests unitarios, lee errores de consola y corrige hasta que todo compile sin errores.
3. **ORDEN DE EJECUCIÓN ACTUAL:**
   - **Fase 1 (Activa):** Implementar `lazarus-math-core` en Rust (estructura `LazarusTensor` con Q32.32 y normalización determinista) + puente **CGO/FFI** hacia el backend en Go.
   - **Fase 2 (Siguiente):** Estructurar el módulo Proto/Cosmos-SDK del Marketplace PHE (`EncryptedModelAsset`) y tokenomics de `$LAZARUSD`.
4. **REPORTES BREVES:** Al terminar cada tarea, entrega únicamente: (a) archivos creados/modificados, (b) salida de compilación/tests y (c) siguiente bloque técnico a ejecutar.

## Fase 18 Completada (Testnet Pública, SSL y Dashboard 200 OK)
- VPS Hetzner: lazarus-node-01 (2.29.220.165)
- Dominios HTTPS activos: https://lazarusnode.com y https://rpc.lazarusnode.com
- Validación E2E: 23/23 endpoints y botones del dashboard operativos (200 OK) con CORS y TLS.

## Fase 19 Completada (Stress Test Concurrente & Telemetría VPS)
- Prueba de carga: 100 tx en 20 hilos contra https://rpc.lazarusnode.com (0 fallos)
- Consenso: Avance de bloque #91638 a #91644 (+6 bloques sin bifurcaciones)
- Telemetría Hetzner: CPU pico 3.24% (lazarus-val1), RAM 24.72 MiB (0.32%), sin fugas CGO/Rust.
