export declare class LazarusClient {
    private rpcNode;
    private fromKey;
    private chainId;
    constructor(rpcNode?: string, fromKey?: string, chainId?: string);
    /**
     * End-to-End flow for B2B Client.
     * 1. Encrypt weights (PHE).
     * 2. Execute local inference (simulated here) & get output.
     * 3. Convert to Q32.32 and generate deterministic hash.
     * 4. Generate ZK-STARK proof.
     * 5. Submit task to Blockchain via CLI (or RPC).
     */
    submitInferenceTask(modelWeights: number[], inputData: string): any;
    aggregateAndSubmitProofs(taskId: string, hardwareType: string, proofs: string[], resultOutput: string): any;
}
