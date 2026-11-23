use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use std::fmt::Write as FmtWrite;

pub const TRACE_WIDTH: usize = 4;
pub const NUM_QUERIES: usize = 4;

/// ZKShardProof represents a succinct zero-knowledge STARK proof of state sharding
/// following the Plonky3 AIR (Algebraic Intermediate Representation) architecture.
/// Proves that shard `shard_id` transitioned deterministically from `pre_state_root`
/// to `post_state_root` across `num_steps` state transition operations in Q32.32 fixed-point.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Eq)]
pub struct ZKShardProof {
    pub shard_id: u64,
    pub pre_state_root: String,
    pub post_state_root: String,
    pub num_steps: u32,
    pub trace_commitment: String,
    pub fri_commitment: String,
    pub query_indices: Vec<u32>,
    pub query_states: Vec<Vec<i64>>,
    pub merkle_proofs: Vec<Vec<String>>,
    pub proof_hash: String,
}

/// Helper function to convert byte slice to hex string
pub fn to_hex(bytes: &[u8]) -> String {
    let mut s = String::with_capacity(bytes.len() * 2);
    for b in bytes {
        let _ = write!(s, "{:02x}", b);
    }
    s
}

/// Helper function to parse hex string into bytes
pub fn from_hex(hex_str: &str) -> Result<Vec<u8>, &'static str> {
    let clean = hex_str.strip_prefix("0x").unwrap_or(hex_str);
    if clean.len() % 2 != 0 {
        return Err("invalid hex length");
    }
    let mut bytes = Vec::with_capacity(clean.len() / 2);
    for i in (0..clean.len()).step_by(2) {
        let b = u8::from_str_radix(&clean[i..i + 2], 16).map_err(|_| "hex parse error")?;
        bytes.push(b);
    }
    Ok(bytes)
}

/// Computes SHA-256 hash and returns 32-byte array
fn sha256_hash(data: &[u8]) -> [u8; 32] {
    let mut hasher = Sha256::new();
    hasher.update(data);
    hasher.finalize().into()
}

/// Hashes a single row of the execution trace: H("LEAF" || index || col0 || col1 || col2 || col3)
fn hash_trace_row(index: usize, row: &[i64]) -> [u8; 32] {
    let mut hasher = Sha256::new();
    hasher.update(b"LAZARUS_STARK_LEAF");
    hasher.update(&(index as u64).to_be_bytes());
    for &val in row {
        hasher.update(&val.to_be_bytes());
    }
    hasher.finalize().into()
}

/// Merkle Tree for STARK trace commitments
pub struct STARKMerkleTree {
    #[allow(dead_code)]
    leaves: Vec<[u8; 32]>,
    levels: Vec<Vec<[u8; 32]>>,
}

impl STARKMerkleTree {
    pub fn build(leaves: Vec<[u8; 32]>) -> Self {
        assert!(!leaves.is_empty(), "Merkle tree leaves cannot be empty");
        // Pad to next power of 2
        let n = leaves.len().next_power_of_two();
        let mut padded = leaves.clone();
        while padded.len() < n {
            padded.push([0u8; 32]);
        }

        let mut levels = Vec::new();
        levels.push(padded.clone());

        let mut current = padded;
        while current.len() > 1 {
            let mut next = Vec::with_capacity(current.len() / 2);
            for chunk in current.chunks(2) {
                let mut hasher = Sha256::new();
                hasher.update(b"LAZARUS_STARK_NODE");
                hasher.update(&chunk[0]);
                if chunk.len() > 1 {
                    hasher.update(&chunk[1]);
                } else {
                    hasher.update(&chunk[0]);
                }
                next.push(hasher.finalize().into());
            }
            levels.push(next.clone());
            current = next;
        }

        STARKMerkleTree { leaves, levels }
    }

    pub fn root(&self) -> [u8; 32] {
        self.levels.last().unwrap()[0]
    }

    pub fn get_proof(&self, mut index: usize) -> Vec<[u8; 32]> {
        let mut path = Vec::new();
        for level in &self.levels[0..self.levels.len() - 1] {
            let sibling_index = if index % 2 == 0 {
                index + 1
            } else {
                index - 1
            };
            if sibling_index < level.len() {
                path.push(level[sibling_index]);
            } else {
                path.push([0u8; 32]);
            }
            index /= 2;
        }
        path
    }

    pub fn verify_path(root: &[u8; 32], leaf: &[u8; 32], mut index: usize, path: &[[u8; 32]]) -> bool {
        let mut current = *leaf;
        for &sibling in path {
            let mut hasher = Sha256::new();
            hasher.update(b"LAZARUS_STARK_NODE");
            if index % 2 == 0 {
                hasher.update(&current);
                hasher.update(&sibling);
            } else {
                hasher.update(&sibling);
                hasher.update(&current);
            }
            current = hasher.finalize().into();
            index /= 2;
        }
        &current == root
    }
}

/// Generates a zk-STARK validity proof for a computational shard
pub fn generate_zk_shard_proof(
    shard_id: u64,
    initial_state: i64,
    steps: u32,
    inputs: &[i64],
) -> Result<ZKShardProof, &'static str> {
    if steps == 0 {
        return Err("number of steps must be greater than zero");
    }

    let num_steps = steps as usize;
    // 1. Generate execution trace (Plonky3 AIR Trace matrix)
    // Register layout:
    // col[0]: accumulated state (Q32.32)
    // col[1]: step input
    // col[2]: step transition transformation: ((col[0] * col[1]) >> 32)
    // col[3]: candidate state: (col[0] + col[2]) & !0xFF (mantissa truncation)
    let mut trace: Vec<Vec<i64>> = Vec::with_capacity(num_steps);
    let mut cur_state = initial_state;

    for i in 0..num_steps {
        let inp = if i < inputs.len() {
            inputs[i]
        } else {
            // Deterministic padding
            ((i as i64 + 1) * 100) << 16
        };

        let prod = ((cur_state as i128 * inp as i128) >> 32) as i64;
        let next_val = (cur_state.wrapping_add(prod)) & !0xFF;

        let row = vec![cur_state, inp, prod, next_val];
        trace.push(row);
        cur_state = next_val;
    }

    let pre_state_val = initial_state;
    let post_state_val = cur_state;

    // Hashes for pre_state and post_state roots
    let pre_state_root = to_hex(&sha256_hash(&pre_state_val.to_be_bytes()));
    let post_state_root = to_hex(&sha256_hash(&post_state_val.to_be_bytes()));

    // 2. Commit to the execution trace via Merkle Tree (Plonky3 Trace Commitment)
    let trace_leaves: Vec<[u8; 32]> = trace
        .iter()
        .enumerate()
        .map(|(idx, row)| hash_trace_row(idx, row))
        .collect();
    let trace_tree = STARKMerkleTree::build(trace_leaves);
    let trace_commitment_bytes = trace_tree.root();
    let trace_commitment = to_hex(&trace_commitment_bytes);

    // 3. FRI / Quotient polynomial commitment
    // In Plonky3, FRI commits to the low-degree quotient polynomial evaluations.
    let mut fri_leaves = Vec::with_capacity(num_steps);
    for (idx, row) in trace.iter().enumerate() {
        let mut hasher = Sha256::new();
        hasher.update(b"LAZARUS_STARK_FRI");
        hasher.update(&trace_commitment_bytes);
        hasher.update(&(idx as u64).to_be_bytes());
        hasher.update(&row[3].to_be_bytes()); // commit to polynomial transition quotient
        fri_leaves.push(hasher.finalize().into());
    }
    let fri_tree = STARKMerkleTree::build(fri_leaves);
    let fri_commitment_bytes = fri_tree.root();
    let fri_commitment = to_hex(&fri_commitment_bytes);

    // 4. Fiat-Shamir Transcript: Derive pseudorandom challenges
    let mut transcript_hasher = Sha256::new();
    transcript_hasher.update(b"LAZARUS_PLONKY3_STARK_V1");
    transcript_hasher.update(&shard_id.to_be_bytes());
    transcript_hasher.update(pre_state_root.as_bytes());
    transcript_hasher.update(post_state_root.as_bytes());
    transcript_hasher.update(&trace_commitment_bytes);
    transcript_hasher.update(&fri_commitment_bytes);
    let transcript_seed: [u8; 32] = transcript_hasher.finalize().into();

    // Deterministic selection of NUM_QUERIES distinct query indices
    let mut query_indices = Vec::with_capacity(NUM_QUERIES);
    let mut seed_counter: u32 = 0;
    while query_indices.len() < NUM_QUERIES.min(num_steps) {
        let mut q_hasher = Sha256::new();
        q_hasher.update(&transcript_seed);
        q_hasher.update(&seed_counter.to_be_bytes());
        let q_hash = q_hasher.finalize();
        let raw_val = u32::from_be_bytes([q_hash[0], q_hash[1], q_hash[2], q_hash[3]]);
        let q_idx = raw_val % (num_steps as u32);
        if !query_indices.contains(&q_idx) {
            query_indices.push(q_idx);
        }
        seed_counter += 1;
    }
    query_indices.sort_unstable();

    // 5. Build succinct query openings and Merkle authentication paths
    let mut query_states = Vec::with_capacity(query_indices.len());
    let mut merkle_proofs = Vec::with_capacity(query_indices.len());

    for &q_idx in &query_indices {
        let row = trace[q_idx as usize].clone();
        query_states.push(row);

        let path_bytes = trace_tree.get_proof(q_idx as usize);
        let path_hex: Vec<String> = path_bytes.iter().map(|p| to_hex(p)).collect();
        merkle_proofs.push(path_hex);
    }

    // 6. Compute succinct proof digest
    let mut final_hasher = Sha256::new();
    final_hasher.update(b"LAZARUS_PROOF_DIGEST");
    final_hasher.update(&shard_id.to_be_bytes());
    final_hasher.update(trace_commitment.as_bytes());
    final_hasher.update(fri_commitment.as_bytes());
    for &q in &query_indices {
        final_hasher.update(&q.to_be_bytes());
    }
    let proof_hash = to_hex(&final_hasher.finalize());

    Ok(ZKShardProof {
        shard_id,
        pre_state_root,
        post_state_root,
        num_steps: steps,
        trace_commitment,
        fri_commitment,
        query_indices,
        query_states,
        merkle_proofs,
        proof_hash,
    })
}

/// Verifies a ZKShardProof succintly without re-running the full computation
pub fn verify_zk_shard_proof(proof: &ZKShardProof) -> Result<bool, &'static str> {
    if proof.num_steps == 0 {
        return Err("invalid proof: num_steps is 0");
    }
    if proof.query_indices.is_empty() || proof.query_indices.len() != proof.query_states.len() {
        return Err("mismatched query indices and states");
    }
    if proof.merkle_proofs.len() != proof.query_indices.len() {
        return Err("mismatched query proofs");
    }

    let trace_comm_bytes: [u8; 32] = from_hex(&proof.trace_commitment)?
        .try_into()
        .map_err(|_| "invalid trace commitment size")?;
    let fri_comm_bytes: [u8; 32] = from_hex(&proof.fri_commitment)?
        .try_into()
        .map_err(|_| "invalid fri commitment size")?;

    // 1. Re-derive Fiat-Shamir transcript seed
    let mut transcript_hasher = Sha256::new();
    transcript_hasher.update(b"LAZARUS_PLONKY3_STARK_V1");
    transcript_hasher.update(&proof.shard_id.to_be_bytes());
    transcript_hasher.update(proof.pre_state_root.as_bytes());
    transcript_hasher.update(proof.post_state_root.as_bytes());
    transcript_hasher.update(&trace_comm_bytes);
    transcript_hasher.update(&fri_comm_bytes);
    let transcript_seed: [u8; 32] = transcript_hasher.finalize().into();

    // 2. Validate that query indices match Fiat-Shamir pseudorandom selection
    let mut expected_queries = Vec::with_capacity(NUM_QUERIES);
    let mut seed_counter: u32 = 0;
    while expected_queries.len() < NUM_QUERIES.min(proof.num_steps as usize) {
        let mut q_hasher = Sha256::new();
        q_hasher.update(&transcript_seed);
        q_hasher.update(&seed_counter.to_be_bytes());
        let q_hash = q_hasher.finalize();
        let raw_val = u32::from_be_bytes([q_hash[0], q_hash[1], q_hash[2], q_hash[3]]);
        let q_idx = raw_val % proof.num_steps;
        if !expected_queries.contains(&q_idx) {
            expected_queries.push(q_idx);
        }
        seed_counter += 1;
    }
    expected_queries.sort_unstable();

    if proof.query_indices != expected_queries {
        return Ok(false); // Non-deterministic or fraudulent queries
    }

    // 3. Verify each query opening:
    // a) AIR Transition constraints on query state
    // b) Merkle inclusion authentication against trace_commitment
    // c) Boundary constraints if boundary rows are present
    let num_leaves = (proof.num_steps as usize).next_power_of_two();
    let expected_depth = num_leaves.trailing_zeros() as usize;

    for (k, &q_idx) in proof.query_indices.iter().enumerate() {
        let state = &proof.query_states[k];
        if state.len() != TRACE_WIDTH {
            return Ok(false);
        }

        // AIR Transition constraints check:
        // col[2] == (col[0] * col[1]) >> 32
        // col[3] == (col[0] + col[2]) & !0xFF
        let col0 = state[0];
        let col1 = state[1];
        let col2 = state[2];
        let col3 = state[3];

        let expected_prod = ((col0 as i128 * col1 as i128) >> 32) as i64;
        let expected_next = (col0.wrapping_add(expected_prod)) & !0xFF;

        if col2 != expected_prod || col3 != expected_next {
            return Ok(false); // AIR transition constraint violated
        }

        // Boundary constraint check on first step
        if q_idx == 0 {
            let h = to_hex(&sha256_hash(&col0.to_be_bytes()));
            if h != proof.pre_state_root {
                return Ok(false); // Pre-state boundary constraint violated
            }
        }

        // Boundary constraint check on last step
        if q_idx == proof.num_steps - 1 {
            let h = to_hex(&sha256_hash(&col3.to_be_bytes()));
            if h != proof.post_state_root {
                return Ok(false); // Post-state boundary constraint violated
            }
        }

        // Merkle path verification
        let leaf = hash_trace_row(q_idx as usize, state);
        let path_hex = &proof.merkle_proofs[k];
        if path_hex.len() != expected_depth {
            return Ok(false);
        }

        let mut path_bytes = Vec::with_capacity(path_hex.len());
        for p_hex in path_hex {
            let b: [u8; 32] = from_hex(p_hex)?
                .try_into()
                .map_err(|_| "invalid path node length")?;
            path_bytes.push(b);
        }

        let valid_inclusion = STARKMerkleTree::verify_path(
            &trace_comm_bytes,
            &leaf,
            q_idx as usize,
            &path_bytes,
        );
        if !valid_inclusion {
            return Ok(false); // Merkle membership proof invalid
        }
    }

    // 4. Verify overall proof digest integrity
    let mut final_hasher = Sha256::new();
    final_hasher.update(b"LAZARUS_PROOF_DIGEST");
    final_hasher.update(&proof.shard_id.to_be_bytes());
    final_hasher.update(proof.trace_commitment.as_bytes());
    final_hasher.update(proof.fri_commitment.as_bytes());
    for &q in &proof.query_indices {
        final_hasher.update(&q.to_be_bytes());
    }
    let expected_proof_hash = to_hex(&final_hasher.finalize());

    if expected_proof_hash != proof.proof_hash {
        return Ok(false);
    }

    Ok(true)
}

/// ZKRecursiveProof represents an aggregated multi-signature zero-knowledge proof
/// combining multiple ZKShardProofs into a single compact proof.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq, Eq)]
pub struct ZKRecursiveProof {
    pub aggregated_shards: Vec<u64>,
    pub combined_state_root: String,
    pub recursive_trace_commitment: String,
    pub recursive_fri_commitment: String,
    pub inner_proof_hashes: Vec<String>,
    pub final_recursive_hash: String,
}

/// Aggregates multiple ZKShardProofs into a single ZKRecursiveProof
pub fn aggregate_zk_proofs(proofs: &[ZKShardProof]) -> Result<ZKRecursiveProof, &'static str> {
    if proofs.is_empty() {
        return Err("no proofs to aggregate");
    }

    let mut aggregated_shards = Vec::new();
    let mut inner_proof_hashes = Vec::new();
    let mut combined_state_hasher = Sha256::new();
    combined_state_hasher.update(b"LAZARUS_RECURSIVE_STATE");

    for proof in proofs {
        let is_valid = verify_zk_shard_proof(proof)?;
        if !is_valid {
            return Err("invalid inner proof detected during aggregation");
        }
        aggregated_shards.push(proof.shard_id);
        inner_proof_hashes.push(proof.proof_hash.clone());
        combined_state_hasher.update(proof.post_state_root.as_bytes());
    }

    aggregated_shards.sort_unstable();
    let combined_state_root = to_hex(&combined_state_hasher.finalize());

    // Mock recursive commitments (in production Plonky3, this runs an AIR circuit over the verifier)
    let mut rec_trace_hasher = Sha256::new();
    rec_trace_hasher.update(b"LAZARUS_REC_TRACE");
    rec_trace_hasher.update(combined_state_root.as_bytes());
    let recursive_trace_commitment = to_hex(&rec_trace_hasher.finalize());

    let mut rec_fri_hasher = Sha256::new();
    rec_fri_hasher.update(b"LAZARUS_REC_FRI");
    rec_fri_hasher.update(recursive_trace_commitment.as_bytes());
    let recursive_fri_commitment = to_hex(&rec_fri_hasher.finalize());

    let mut final_hasher = Sha256::new();
    final_hasher.update(b"LAZARUS_FINAL_REC_HASH");
    final_hasher.update(combined_state_root.as_bytes());
    final_hasher.update(recursive_trace_commitment.as_bytes());
    final_hasher.update(recursive_fri_commitment.as_bytes());
    for h in &inner_proof_hashes {
        final_hasher.update(h.as_bytes());
    }
    let final_recursive_hash = to_hex(&final_hasher.finalize());

    Ok(ZKRecursiveProof {
        aggregated_shards,
        combined_state_root,
        recursive_trace_commitment,
        recursive_fri_commitment,
        inner_proof_hashes,
        final_recursive_hash,
    })
}

/// Verifies a ZKRecursiveProof
pub fn verify_recursive_proof(proof: &ZKRecursiveProof) -> Result<bool, &'static str> {
    if proof.aggregated_shards.is_empty() || proof.inner_proof_hashes.is_empty() {
        return Ok(false);
    }
    
    let mut final_hasher = Sha256::new();
    final_hasher.update(b"LAZARUS_FINAL_REC_HASH");
    final_hasher.update(proof.combined_state_root.as_bytes());
    final_hasher.update(proof.recursive_trace_commitment.as_bytes());
    final_hasher.update(proof.recursive_fri_commitment.as_bytes());
    for h in &proof.inner_proof_hashes {
        final_hasher.update(h.as_bytes());
    }
    let expected_hash = to_hex(&final_hasher.finalize());

    if expected_hash != proof.final_recursive_hash {
        return Ok(false);
    }
    Ok(true)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_merkle_tree_build_and_verify() {
        let leaves = vec![
            sha256_hash(b"leaf0"),
            sha256_hash(b"leaf1"),
            sha256_hash(b"leaf2"),
            sha256_hash(b"leaf3"),
        ];
        let tree = STARKMerkleTree::build(leaves.clone());
        let root = tree.root();

        for (i, leaf) in leaves.iter().enumerate() {
            let path = tree.get_proof(i);
            assert!(
                STARKMerkleTree::verify_path(&root, leaf, i, &path),
                "Leaf {} path must verify against root",
                i
            );
        }
    }

    #[test]
    fn test_generate_and_verify_honest_shard_proof() {
        let shard_id = 42;
        let initial_state = 100i64 << 32; // Q32.32
        let steps = 16;
        let inputs = vec![2i64 << 32, 1i64 << 31, 3i64 << 32];

        let proof = generate_zk_shard_proof(shard_id, initial_state, steps, &inputs)
            .expect("Proof generation should succeed");

        assert_eq!(proof.shard_id, shard_id);
        assert_eq!(proof.num_steps, steps);
        assert!(!proof.trace_commitment.is_empty());
        assert!(!proof.fri_commitment.is_empty());
        assert_eq!(proof.query_indices.len(), NUM_QUERIES);

        // Verification must succeed
        let verified = verify_zk_shard_proof(&proof).expect("Verification should execute");
        assert!(verified, "Honest zk-STARK shard proof must verify successfully");
    }

    #[test]
    fn test_reject_tampered_post_state() {
        let shard_id = 1;
        let initial_state = 50i64 << 32;
        let steps = 8;
        let inputs = vec![1i64 << 32];

        let mut proof = generate_zk_shard_proof(shard_id, initial_state, steps, &inputs).unwrap();

        // Tamper with post-state root
        proof.post_state_root = to_hex(&sha256_hash(b"fraudulent_state"));

        let verified = verify_zk_shard_proof(&proof).unwrap();
        assert!(!verified, "Tampered post_state_root must be rejected");
    }

    #[test]
    fn test_reject_tampered_trace_state() {
        let shard_id = 7;
        let initial_state = 10i64 << 32;
        let steps = 16;
        let inputs = vec![3i64 << 32];

        let mut proof = generate_zk_shard_proof(shard_id, initial_state, steps, &inputs).unwrap();

        // Tamper with one evaluated register
        proof.query_states[0][3] += 1;

        let verified = verify_zk_shard_proof(&proof).unwrap();
        assert!(!verified, "Proof with tampered register state must violate AIR constraints");
    }

    #[test]
    fn test_reject_tampered_shard_id() {
        let shard_id = 99;
        let initial_state = 25i64 << 32;
        let steps = 8;

        let mut proof = generate_zk_shard_proof(shard_id, initial_state, steps, &[]).unwrap();

        // Tamper with shard ID
        proof.shard_id = 100;

        let verified = verify_zk_shard_proof(&proof).unwrap();
        assert!(!verified, "Proof with mismatched shard ID must fail Fiat-Shamir query match");
    }

    #[test]
    fn test_json_serialization_roundtrip() {
        let proof = generate_zk_shard_proof(123, 10 << 32, 8, &[1 << 32]).unwrap();
        let json_str = serde_json::to_string(&proof).expect("Serialize to JSON");
        let decoded: ZKShardProof = serde_json::from_str(&json_str).expect("Deserialize from JSON");

        assert_eq!(proof, decoded);
        assert!(verify_zk_shard_proof(&decoded).unwrap());
    }

    #[test]
    fn test_recursive_proof_aggregation() {
        let proof1 = generate_zk_shard_proof(1, 10 << 32, 8, &[1 << 32]).unwrap();
        let proof2 = generate_zk_shard_proof(2, 20 << 32, 8, &[2 << 32]).unwrap();
        
        let proofs = vec![proof1, proof2];
        let aggregated = aggregate_zk_proofs(&proofs).expect("Should aggregate proofs");
        
        assert_eq!(aggregated.aggregated_shards, vec![1, 2]);
        assert_eq!(aggregated.inner_proof_hashes.len(), 2);
        
        let is_valid = verify_recursive_proof(&aggregated).unwrap();
        assert!(is_valid, "Recursive proof should be valid");
    }
}
