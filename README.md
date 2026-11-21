# LAZARUS B2B Client SDK

Welcome to the Lazarus Zero-Data On-Chain B2B SDK. Our architecture ensures computational integrity while keeping your raw AI models and data completely private (off-chain).

## Executive Summary

The Lazarus B2B SDK (available in Python and TypeScript) provides a "Plug-and-Play" interface for enterprise clients. With less than 5 lines of code, clients can:
1. **Encrypt Local Models:** Use Partially Homomorphic Encryption (PHE) on your local weights.
2. **Execute Locally (Zero-Data On-Chain):** Run the inference natively on your secure hardware.
3. **Generate Deterministic Proofs:** Automatic conversion to Q32.32 fixed-point representation for consensus-identical hashes.
4. **ZK-STARK Generation:** Prove the execution trace without revealing the data.
5. **Broadcast:** Submit only the cryptographic commitments and zero-knowledge proofs to the Lazarus blockchain.

## Quick Start (Python)

### 1. Installation

```bash
pip install -e ./lazarus-sdk-python
```

### 2. Implementation (Under 5 lines)

```python
from lazarus_sdk import LazarusClient

# 1. Initialize client
client = LazarusClient(rpc_node="tcp://localhost:26657", from_key="alice")

# 2. Define Model and Input (local assets)
model_weights = [0.1, 0.2, 0.3, -0.1, -0.2]
input_data = '{"image_id": "img_001"}'

# 3. Submit Task (Handles PHE, Inference, Q32.32, ZK-STARKs and broadcasting)
response = client.submit_inference_task(model_weights, input_data)

print(f"Task broadcasted: {response['task_id']} with state hash {response['state_hash']}")
```

## Quick Start (TypeScript / JavaScript)

### 1. Installation

```bash
cd lazarus-sdk-js
npm install
npm run build
```

### 2. Implementation

```typescript
import { LazarusClient } from 'lazarus-sdk-js';

const client = new LazarusClient("tcp://localhost:26657", "alice");

const modelWeights = [0.1, 0.2, 0.3, -0.1, -0.2];
const inputData = '{"image_id": "img_001"}';

const response = client.submitInferenceTask(modelWeights, inputData);
console.log(`Task broadcasted: ${response.taskId} with state hash ${response.stateHash}`);
```

## Tokenomics ($LAZARUSD)

When you submit inference tasks, royalties and computational fees are processed in `$LAZARUSD`. The marketplace module guarantees secure settlement, routing the fees automatically to the node validators who aggregate and verify the ZK-STARK proofs.
