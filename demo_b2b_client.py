import sys
import logging
import json
import time

# Ensure we can import the local SDK
sys.path.append("./lazarus-sdk-python")

from lazarus_sdk import LazarusClient

logging.basicConfig(level=logging.INFO, format='%(levelname)s: %(message)s')

def run_demo():
    logging.info("Starting Lazarus B2B Zero-Data On-Chain Demo")
    
    # 1. Initialize Client (using test keyring and local node defaults)
    client = LazarusClient(from_key="alice", chain_id="lazarus-1")

    # 2. Define Model and Input Data
    # In a real scenario, this would be a loaded PyTorch/TensorFlow model
    model_weights = [0.1, 0.2, 0.3, -0.1, -0.2]
    input_data = "{\"image_id\": \"img_001\"}"

    logging.info("--- CLIENT FLOW: INFERENCE & SUBMIT TASK ---")
    # 3. Client executes PHE, Inference, Q32.32, ZK-STARK and submits ONLY hashes
    try:
        task_res = client.submit_inference_task(model_weights, input_data)
        logging.info(f"Task successfully submitted on-chain: {json.dumps(task_res, indent=2)}")
    except Exception as e:
        logging.error(f"Demo failed at submit task: {e}")
        return

    # Let the block be mined
    time.sleep(2)

    logging.info("--- VALIDATOR FLOW: AGGREGATE & SUBMIT PROOF ---")
    # 4. Mocking Validator behavior: receives proofs off-chain, aggregates, submits result
    # We pretend validators checked the ZK-STARKs and agreed on the output
    mock_proofs = [task_res["stark_proof"], "stark_proof_other_validator_123"]
    agreed_result = json.dumps([0.95, 0.12, -0.44]) # Must match the Q32.32 commitment hashes
    
    # In the demo, we use a validator key to submit the proof (e.g., 'bob' or 'alice')
    validator_client = LazarusClient(from_key="alice", chain_id="lazarus-1")
    try:
        proof_res = validator_client.aggregate_and_submit_proofs(
            task_id=task_res["task_id"],
            hardware_type="Modern-AVX512",
            proofs=mock_proofs,
            result_output=agreed_result
        )
        logging.info(f"Proof successfully aggregated and submitted: {json.dumps(proof_res, indent=2)}")
    except Exception as e:
        logging.error(f"Demo failed at submit proof: {e}")
        return

    logging.info("Demo B2B Client completed successfully. All data remained Zero-Data On-Chain.")

if __name__ == "__main__":
    run_demo()
