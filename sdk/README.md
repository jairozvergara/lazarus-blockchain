# LAZARUS ($LAZARUSD) - SDK Cliente B2B & Circuito Homomórfico

Bienvenido a la documentación oficial del **SDK Cliente B2B de LAZARUS**. Este kit de desarrollo permite a empresas, desarrolladores e integradores externos consumir modelos de Inteligencia Artificial alojados en la red LAZARUS bajo el paradigma estricto de **Zero-Data On-Chain** (Privacidad Absoluta de Datos).

---

## 🏛️ Arquitectura Zero-Data On-Chain

A diferencia de las blockchains convencionales donde las entradas y cómputos se exponen públicamente en el libro mayor, LAZARUS garantiza que:
1. **Los datos nunca salen en plano de la máquina local**: Todo tensor o entrada se encripta homomórficamente (PHE - Partially Homomorphic Encryption sobre esquema Paillier determinista) antes de abandonar el perímetro seguro de la empresa.
2. **Aritmética Determinista de Punto Fijo (Q32.32)**: Las entradas se codifican en formato $Q32.32$ para eliminar discrepancias entre procesadores x86_64 (AVX-512) y ARM64 (NEON).
3. **Consenso Basado en Compromisos y ZK-STARKs**: Solo los compromisos hash deterministas y pruebas criptográficas se registran en los bloques de consenso.
4. **Tokenomics Atómica Determinista**: Cada ejecución remunera automáticamente con liquidación atómica en `$LAZARUSD`:
   - **85%** al Creador del modelo.
   - **10%** al Nodo Validador de cómputo.
   - **5%** a la Tesorería de la Red.

```
+-----------------------------------------------------------------------------------+
|                            MÁQUINA LOCAL DEL CLIENTE B2B                          |
|                                                                                   |
|  [Datos Confidenciales] -> [Codificación Q32.32] -> [Cifrado Homomórfico (PHE)]   |
|                                                              |                    |
|                                                              v                    |
|                                                  [Criptotexto C_in + Hashes]      |
+--------------------------------------------------------------+--------------------+
                                                               |
                                            HTTPS / TLS        | POST /tx
                                            (rpc.lazarusnode.com)
                                                               v
+-----------------------------------------------------------------------------------+
|                        CLÚSTER DE PRODUCCIÓN LAZARUS (HETZNER)                    |
|                                                                                   |
|  - Valida Transacción MsgExecuteInference                                         |
|  - Ejecuta Evaluación Homomórfica Remota: C_out = M(C_in) mod n^2                 |
|  - Distribuye Regalías: 85% Creador | 10% Validador | 5% Tesorería                |
|  - Registra Compromiso en Bloque de Consenso Cosmos-SDK                           |
+--------------------------------------------------------------+--------------------+
                                                               |
                                            HTTPS / TLS        | Retorno C_out
                                                               v
+-----------------------------------------------------------------------------------+
|                            MÁQUINA LOCAL DEL CLIENTE B2B                          |
|                                                                                   |
|       [C_out] -> [Descifrado con Clave Privada PHE SK] -> [Predicción Final]      |
|                         (El nodo nunca vio los datos)                             |
+-----------------------------------------------------------------------------------+
```

---

## 📦 Instalación y Requisitos

- Python 3.9+
- Bibliotecas estándar (`hashlib`, `secrets`, `json`, `math`, `struct`)
- Opcional: biblioteca `requests` (el SDK incluye fallback nativo a `urllib`)

```bash
cd ~/lazarus/sdk/python
pip install requests  # Opcional
```

---

## 🚀 Guía de Inicio Rápido (Quickstart)

### 1. Inferencia Homomórfica Completa en 5 Líneas

```python
from lazarus_client import LazarusClient

# Inicializar cliente conectado a la red de producción
client = LazarusClient()

# Vector confidencial de entrada (ejemplo: análisis de riesgo crediticio o biometría)
tensor_input = [0.45, -0.12, 1.30, -0.80]

# 1. Cifrado homomórfico local (Zero-Data: los datos en plano no salen del host)
encrypted_payload = client.encrypt_tensor(tensor_input)

# 2. Despacho y pago de la inferencia contra https://rpc.lazarusnode.com
# El SDK auto-solicita fondos al Faucet público si el saldo es 0
model_hash = "0000000000000000000000000000000000000000000000000000000000001234"
tx_receipt = client.execute_inference_transaction(model_hash, encrypted_payload)

# 3. Evaluación homomórfica del modelo sobre criptotextos
weights = [1.2, 0.5, -2.0, 1.0]
eval_res = client.evaluate_homomorphic_model(encrypted_payload, weights)

# 4. Descifrado local y privado con la llave privada del cliente
prediction = client.decrypt_inference_result(eval_res)
print(f"Predicción verificada: {prediction:.4f}")
```

---

## 🔧 Componentes y API de Referencia

### `LazarusAccount`
Administra identidades criptográficas empresariales y billeteras.

- `LazarusAccount.generate(alias="b2b_client")`: Crea un nuevo par de llaves Ed25519/SHA256, mnemónico de 12 palabras y dirección `lazarus1...`.
- `account.save_keystore(filepath)`: Guarda la clave privada en un almacén seguro con permisos `0600`.
- `LazarusAccount.load_keystore(filepath)`: Carga una cuenta existente desde disco.

### `PaillierKeypair`
Generación y almacenamiento de llaves para el cifrado homomórfico.

- `PaillierKeypair.generate(key_bits=512)`: Genera primos probabilísticos y pares de llaves $(PK, SK)$ optimizados para inferencias tensoriales.
- `keypair.save(filepath)` / `PaillierKeypair.load(filepath)`: Persistencia segura en JSON.

### `LazarusClient`
Punto central de interacción con la red blockchain de LAZARUS.

| Método | Descripción |
|---|---|
| `get_balance(address=None)` | Consulta el balance en `ulaz` (1 $LAZARUSD = 1,000,000 ulaz). |
| `request_faucet_funds(address=None)` | Solicita fondos al Faucet público (`https://lazarusnode.com/api/faucet`). |
| `ensure_funded(min_amount_ulaz=100)` | Auto-fondea la cuenta si el saldo es menor al mínimo requerido. |
| `list_models()` | Consulta el catálogo de modelos PHE registrados en el Marketplace. |
| `encrypt_tensor(tensor_values, scale=1000)` | Cifra tensores en la máquina local generando compromisos Q32.32 y ZK-STARK. |
| `execute_inference_transaction(model_hash, payload)` | Transmite `MsgExecuteInference` firmada a la capa de consenso. |
| `evaluate_homomorphic_model(payload, weights)` | Ejecuta evaluación tensorial sobre criptotextos en $\mathbb{Z}_{n^2}$. |
| `decrypt_inference_result(eval_result)` | Descifra la inferencia localmente con la clave privada PHE. |
| `verify_settlement(model_hash)` | Audita y certifica la liquidación atómica de regalías on-chain. |

---

## 🚰 Faucet Público y Control de Tasa (Rate Limiting)

El Faucet oficial de LAZARUS está integrado de forma transparente:
- **Endpoint**: `https://lazarusnode.com/api/faucet`
- **Tasa Máxima**: 1 solicitud cada 24 horas por IP / Dirección.
- **Cuota de Acreditación**: 1,000 ulaz por recarga.
- **Respuesta de Rate Limit**: HTTP 429 Too Many Requests (`{"error": "rate limit exceeded, try again in 24h"}`).

---

## 🌐 Endpoints de Red en Producción

- **RPC / Transacciones de Consenso**: `https://rpc.lazarusnode.com/tx`
- **Explorador de Transacciones**: `https://rpc.lazarusnode.com/explorer/txs`
- **Marketplace de Modelos**: `https://rpc.lazarusnode.com/marketplace/models`
- **Dashboard y Faucet Público**: `https://lazarusnode.com` y `https://lazarusnode.com/api/faucet`

---

## 🛡️ Seguridad y Buenas Prácticas
1. **Nunca almacenes claves privadas (`privkey`) en repositorios públicos ni logs.**
2. **Utiliza variables de entorno (`LAZARUS_API_KEY`) para la autenticación en pasarelas.**
3. **El archivo generado por `save_keystore` y `keypair.save` debe permanecer únicamente en la máquina local.**
