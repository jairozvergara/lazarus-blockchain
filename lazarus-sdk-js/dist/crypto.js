"use strict";
var __createBinding = (this && this.__createBinding) || (Object.create ? (function(o, m, k, k2) {
    if (k2 === undefined) k2 = k;
    var desc = Object.getOwnPropertyDescriptor(m, k);
    if (!desc || ("get" in desc ? !m.__esModule : desc.writable || desc.configurable)) {
      desc = { enumerable: true, get: function() { return m[k]; } };
    }
    Object.defineProperty(o, k2, desc);
}) : (function(o, m, k, k2) {
    if (k2 === undefined) k2 = k;
    o[k2] = m[k];
}));
var __setModuleDefault = (this && this.__setModuleDefault) || (Object.create ? (function(o, v) {
    Object.defineProperty(o, "default", { enumerable: true, value: v });
}) : function(o, v) {
    o["default"] = v;
});
var __importStar = (this && this.__importStar) || (function () {
    var ownKeys = function(o) {
        ownKeys = Object.getOwnPropertyNames || function (o) {
            var ar = [];
            for (var k in o) if (Object.prototype.hasOwnProperty.call(o, k)) ar[ar.length] = k;
            return ar;
        };
        return ownKeys(o);
    };
    return function (mod) {
        if (mod && mod.__esModule) return mod;
        var result = {};
        if (mod != null) for (var k = ownKeys(mod), i = 0; i < k.length; i++) if (k[i] !== "default") __createBinding(result, mod, k[i]);
        __setModuleDefault(result, mod);
        return result;
    };
})();
Object.defineProperty(exports, "__esModule", { value: true });
exports.ZkStarkProver = exports.CryptoPHE = void 0;
exports.floatToQ32_32 = floatToQ32_32;
exports.hashQ32_32State = hashQ32_32State;
const crypto = __importStar(require("crypto"));
class CryptoPHE {
    /**
     * Mock implementation of Partially Homomorphic Encryption (Paillier/CKKS)
     */
    static encryptWeights(weights) {
        const data = JSON.stringify(weights);
        const hash = crypto.createHash('sha256').update(data).digest('hex');
        return `phe_enc_${hash}`;
    }
}
exports.CryptoPHE = CryptoPHE;
class ZkStarkProver {
    /**
     * Mock ZK-STARK Prover/Aggregator
     */
    static generateProof(inputData, resultOutput) {
        const payload = `${inputData}:${resultOutput}`;
        const hash = crypto.createHash('sha256').update(payload).digest('hex');
        return `stark_proof_${hash}`;
    }
    static aggregateProofs(proofs) {
        const payload = proofs.join('');
        const hash = crypto.createHash('sha256').update(payload).digest('hex');
        return `stark_agg_${hash}`;
    }
}
exports.ZkStarkProver = ZkStarkProver;
/**
 * Converts a floating-point number to Q32.32 fixed-point representation.
 * Ensures deterministic computation across architectures.
 */
function floatToQ32_32(val) {
    return BigInt(Math.floor(val * Math.pow(2, 32)));
}
/**
 * Generates a deterministic commitment (hash) from Q32.32 values.
 */
function hashQ32_32State(qValues) {
    const hash = crypto.createHash('sha256');
    for (const q of qValues) {
        // Mock pack as little-endian 64-bit signed integer
        const buffer = Buffer.alloc(8);
        buffer.writeBigInt64LE(q);
        hash.update(buffer);
    }
    return `q32_32_commit_${hash.digest('hex')}`;
}
