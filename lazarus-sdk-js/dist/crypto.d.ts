export declare class CryptoPHE {
    /**
     * Mock implementation of Partially Homomorphic Encryption (Paillier/CKKS)
     */
    static encryptWeights(weights: number[]): string;
}
export declare class ZkStarkProver {
    /**
     * Mock ZK-STARK Prover/Aggregator
     */
    static generateProof(inputData: string, resultOutput: string): string;
    static aggregateProofs(proofs: string[]): string;
}
/**
 * Converts a floating-point number to Q32.32 fixed-point representation.
 * Ensures deterministic computation across architectures.
 */
export declare function floatToQ32_32(val: number): bigint;
/**
 * Generates a deterministic commitment (hash) from Q32.32 values.
 */
export declare function hashQ32_32State(qValues: bigint[]): string;
