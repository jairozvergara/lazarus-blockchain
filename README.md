# LAZARUS ($LAZARUSD)

Lazarus Zero-Data On-Chain B2B SDK and Blockchain Node. Our architecture ensures computational integrity while keeping your raw AI models and data completely private (off-chain).

## Arquitectura Completa de las 10 Fases

1. **Fase 1**: Implementación de `lazarus-math-core` (Rust) y puente CGO.
2. **Fase 2**: Módulos Proto/Cosmos-SDK de Marketplace PHE y Tokenomics.
3. **Fase 3**: Motor de Consenso Determinista y Zero-Data On-Chain.
4. **Fase 4**: Oráculos de Datos Deterministas IA.
5. **Fase 5**: ZK-STARK Proofs y Sharding.
6. **Fase 6**: Interoperabilidad IBC.
7. **Fase 7**: Gobernanza On-Chain (x/gov).
8. **Fase 8**: Explorador de Bloques y Dashboard Testnet.
9. **Fase 9**: SDKs B2B en Python y TypeScript/JavaScript.
10. **Fase 10**: Empaquetado para producción (Docker Multi-Stage), Auditoría y Benchmarking (TPS, Latencia, ZK).

## Quick Start (Guía Rápida)

### Compilar y Ejecutar Tests E2E Local
```bash
./test_e2e_node.sh
```

### Ejecutar Benchmarks
```bash
./scripts/benchmark_tps.sh
```

### Levantar Clúster de Validadores Local (Docker)
```bash
docker-compose up -d --build
```
Una vez levantado, el dashboard estará disponible en: http://localhost:8080
