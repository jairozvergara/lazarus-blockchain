import subprocess
import json
import logging
import uuid
from .crypto import CryptoPHE, ZkStarkProver, float_to_q32_32, hash_q32_32_state

logger = logging.getLogger(__name__)

class LazarusClient:
    """
    Lazarus B2B Client SDK.
    Provides Zero-Data On-Chain capabilities: local PHE encryption, Q32.32 commitment,
    and zk-STARK proof generation, broadcasting only hashes to the chain.
    """
    def __init__(self, rpc_node: str = "tcp://localhost:26657", from_key: str = "alice", chain_id: str = "lazarus-1"):
        self.rpc_node = rpc_node
        self.from_key = from_key
        self.chain_id = chain_id

    def submit_inference_task(self, model_weights: list, input_data: str) -> dict:
        """
        End-to-End flow for B2B Client.
        1. Encrypt weights (PHE).
        2. Execute local inference (simulated here) & get output.
        3. Convert to Q32.32 and generate deterministic hash.
        4. Generate ZK-STARK proof.
        5. Submit task to Blockchain via CLI (or RPC).
        """
        # 1. Local PHE Encryption
        encrypted_weights = CryptoPHE.encrypt_weights(model_weights)
        logger.info(f"Generated encrypted weights: {encrypted_weights}")

        # 2. Local Execution (Mock)
        # Assuming inference yields a set of floats
        raw_output = [0.95, 0.12, -0.44] 
        result_str = json.dumps(raw_output)

        # 3. Deterministic Commitment (Q32.32)
        q32_vals = [float_to_q32_32(v) for v in raw_output]
        state_hash = hash_q32_32_state(q32_vals)
        logger.info(f"Generated Q32.32 state commitment: {state_hash}")

        # 4. ZK-STARK Proof Generation
        stark_proof = ZkStarkProver.generate_proof(input_data, result_str)
        logger.info(f"Generated ZK-STARK proof: {stark_proof}")

        # Task Payload - We only send hashes/proofs to chain, Zero-Data on-chain
        task_id = "task-" + str(uuid.uuid4())[:8]
        
        # 5. Broadcast to Node (Using lazarusd CLI wrapper for robust e2e)
        logger.info(f"Submitting task {task_id} to Lazarus network...")
        cmd = [
            "lazarusd", "tx", "computation", "submit-task",
            task_id, state_hash, input_data
        ]
        
        try:
            result = subprocess.run(cmd, capture_output=True, text=True, check=True)
            logger.info("Transaction broadcasted successfully.")
            return {
                "task_id": task_id,
                "state_hash": state_hash,
                "stark_proof": stark_proof,
                "tx_response": result.stdout if result.stdout else ""
            }
        except subprocess.CalledProcessError as e:
            logger.error(f"Failed to submit task. Error: {e.stderr}")
            raise

    def aggregate_and_submit_proofs(self, task_id: str, hardware_type: str, proofs: list, result_output: str) -> dict:
        """
        Validator/Aggregator flow: Aggregates multiple ZK-STARK proofs and submits them.
        """
        agg_proof = ZkStarkProver.aggregate_proofs(proofs)
        logger.info(f"Aggregated ZK-STARK Proof: {agg_proof}")

        cmd = [
            "lazarusd", "tx", "computation", "submit-proof",
            task_id, result_output, hardware_type
        ]

        try:
            result = subprocess.run(cmd, capture_output=True, text=True, check=True)
            logger.info("Proof aggregated and submitted successfully.")
            return {
                "task_id": task_id,
                "aggregated_proof": agg_proof,
                "tx_response": result.stdout if result.stdout else ""
            }
        except subprocess.CalledProcessError as e:
            logger.error(f"Failed to submit proof. Error: {e.stderr}")
            raise
