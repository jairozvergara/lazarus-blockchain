import { execSync } from 'child_process';
import { randomUUID } from 'crypto';
import { CryptoPHE, ZkStarkProver, floatToQ32_32, hashQ32_32State } from './crypto';

export class LazarusClient {
    private rpcNode: string;
    private fromKey: string;
    private chainId: string;

    constructor(
        rpcNode: string = "tcp://localhost:26657",
        fromKey: string = "alice",
        chainId: string = "lazarus-1"
    ) {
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
    submitInferenceTask(modelWeights: number[], inputData: string): any {
        // 1. Local PHE Encryption
        const encryptedWeights = CryptoPHE.encryptWeights(modelWeights);
        console.log(`Generated encrypted weights: ${encryptedWeights}`);

        // 2. Local Execution (Mock)
        const rawOutput = [0.95, 0.12, -0.44];
        const resultStr = JSON.stringify(rawOutput);

        // 3. Deterministic Commitment (Q32.32)
        const q32Vals = rawOutput.map(v => floatToQ32_32(v));
        const stateHash = hashQ32_32State(q32Vals);
        console.log(`Generated Q32.32 state commitment: ${stateHash}`);

        // 4. ZK-STARK Proof Generation
        const starkProof = ZkStarkProver.generateProof(inputData, resultStr);
        console.log(`Generated ZK-STARK proof: ${starkProof}`);

        // 5. Broadcast to Node (Using lazarusd CLI wrapper for robust e2e)
        const taskId = `task-${randomUUID().substring(0, 8)}`;
        console.log(`Submitting task ${taskId} to Lazarus network...`);

        const cmd = `lazarusd tx computation submit-task ${taskId} ${stateHash} '${inputData}'`;

        try {
            const result = execSync(cmd, { encoding: 'utf-8' });
            console.log("Transaction broadcasted successfully.");
            return {
                taskId,
                stateHash,
                starkProof,
                txResponse: result
            };
        } catch (error: any) {
            console.error(`Failed to submit task. Error: ${error.message}`);
            throw error;
        }
    }

    aggregateAndSubmitProofs(taskId: string, hardwareType: string, proofs: string[], resultOutput: string): any {
        const aggProof = ZkStarkProver.aggregateProofs(proofs);
        console.log(`Aggregated ZK-STARK Proof: ${aggProof}`);

        const cmd = `lazarusd tx computation submit-proof ${taskId} '${resultOutput}' ${hardwareType}`;

        try {
            const result = execSync(cmd, { encoding: 'utf-8' });
            console.log("Proof aggregated and submitted successfully.");
            return {
                taskId,
                aggregatedProof: aggProof,
                txResponse: result
            };
        } catch (error: any) {
            console.error(`Failed to submit proof. Error: ${error.message}`);
            throw error;
        }
    }
}
