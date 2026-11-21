"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.LazarusClient = void 0;
const child_process_1 = require("child_process");
const crypto_1 = require("crypto");
const crypto_2 = require("./crypto");
class LazarusClient {
    constructor(rpcNode = "tcp://localhost:26657", fromKey = "alice", chainId = "lazarus-1") {
        this.rpcNode = rpcNode;
        this.fromKey = fromKey;
        this.chainId = chainId;
    }
    /**
     * End-to-End flow for B2B Client.
     * 1. Encrypt weights (PHE).
     * 2. Execute local inference (simulated here) & get output.
     * 3. Convert to Q32.32 and generate deterministic hash.
     * 4. Generate ZK-STARK proof.
     * 5. Submit task to Blockchain via CLI (or RPC).
     */
    submitInferenceTask(modelWeights, inputData) {
        // 1. Local PHE Encryption
        const encryptedWeights = crypto_2.CryptoPHE.encryptWeights(modelWeights);
        console.log(`Generated encrypted weights: ${encryptedWeights}`);
        // 2. Local Execution (Mock)
        const rawOutput = [0.95, 0.12, -0.44];
        const resultStr = JSON.stringify(rawOutput);
        // 3. Deterministic Commitment (Q32.32)
        const q32Vals = rawOutput.map(v => (0, crypto_2.floatToQ32_32)(v));
        const stateHash = (0, crypto_2.hashQ32_32State)(q32Vals);
        console.log(`Generated Q32.32 state commitment: ${stateHash}`);
        // 4. ZK-STARK Proof Generation
        const starkProof = crypto_2.ZkStarkProver.generateProof(inputData, resultStr);
        console.log(`Generated ZK-STARK proof: ${starkProof}`);
        // 5. Broadcast to Node (Using lazarusd CLI wrapper for robust e2e)
        const taskId = `task-${(0, crypto_1.randomUUID)().substring(0, 8)}`;
        console.log(`Submitting task ${taskId} to Lazarus network...`);
        const cmd = `lazarusd tx computation submit-task ${taskId} ${stateHash} '${inputData}'`;
        try {
            const result = (0, child_process_1.execSync)(cmd, { encoding: 'utf-8' });
            console.log("Transaction broadcasted successfully.");
            return {
                taskId,
                stateHash,
                starkProof,
                txResponse: result
            };
        }
        catch (error) {
            console.error(`Failed to submit task. Error: ${error.message}`);
            throw error;
        }
    }
    aggregateAndSubmitProofs(taskId, hardwareType, proofs, resultOutput) {
        const aggProof = crypto_2.ZkStarkProver.aggregateProofs(proofs);
        console.log(`Aggregated ZK-STARK Proof: ${aggProof}`);
        const cmd = `lazarusd tx computation submit-proof ${taskId} '${resultOutput}' ${hardwareType}`;
        try {
            const result = (0, child_process_1.execSync)(cmd, { encoding: 'utf-8' });
            console.log("Proof aggregated and submitted successfully.");
            return {
                taskId,
                aggregatedProof: aggProof,
                txResponse: result
            };
        }
        catch (error) {
            console.error(`Failed to submit proof. Error: ${error.message}`);
            throw error;
        }
    }
}
exports.LazarusClient = LazarusClient;
