package keeper

/*
#cgo CFLAGS: -I${SRCDIR}/../../../lazarus-math-core
#cgo LDFLAGS: -L${SRCDIR}/../../../lazarus-math-core/target/release -l:liblazarus_math_core.a -ldl -lpthread -lm

#include <stdlib.h>
#include <stdint.h>

typedef struct LazarusTensor LazarusTensor;

LazarusTensor* lazarus_tensor_new(const int64_t* data, uintptr_t len);
void lazarus_tensor_free(LazarusTensor* tensor);
void lazarus_tensor_normalize(LazarusTensor* tensor);
int64_t lazarus_tensor_dot(const LazarusTensor* a, const LazarusTensor* b);
int lazarus_tensor_get(const LazarusTensor* tensor, uintptr_t index, int64_t* out);
int lazarus_verify_fraud_proof(const int64_t* reported_data, uintptr_t reported_len, const int64_t* input_data, uintptr_t input_len);
int lazarus_verify_stark_discrepancy(int64_t claimed_output, const int64_t* a_data, const int64_t* b_data, uintptr_t len);
int lazarus_zk_generate_shard_proof(uint64_t shard_id, int64_t initial_state, uint32_t steps, const int64_t* inputs, uintptr_t inputs_len, char** out_proof_json);
int lazarus_zk_verify_shard_proof(const char* proof_json);
int lazarus_zk_aggregate_proofs(const char* proofs_json_array, char** out_rec_proof_json);
int lazarus_zk_verify_recursive_proof(const char* rec_proof_json);
void lazarus_zk_free_string(char* ptr);
int lazarus_calculate_royalties(int64_t total_fee, int64_t* creator_share, int64_t* validator_share, int64_t* treasury_share);
int lazarus_calculate_royalties_dynamic(int64_t total_fee, int64_t creator_pct, int64_t validator_pct, int64_t treasury_pct, int64_t* creator_share, int64_t* validator_share, int64_t* treasury_share);
*/
import "C"
import (
	"encoding/json"
	"fmt"
	"unsafe"

	"lazarus/x/computation/types"
)

// MathBridge wraps the Rust lazarus-math-core tensor engine via CGO
type MathBridge struct{}

func NewMathBridge() *MathBridge {
	return &MathBridge{}
}

// AggregateZKProofs combines multiple ZKShardProofs into a single recursive proof
func (mb *MathBridge) AggregateZKProofs(proofs []*types.ZKShardProof) (string, error) {
	if len(proofs) == 0 {
		return "", fmt.Errorf("no proofs to aggregate")
	}

	proofsJSON, err := json.Marshal(proofs)
	if err != nil {
		return "", fmt.Errorf("failed to marshal proofs to JSON: %v", err)
	}

	cProofsArray := C.CString(string(proofsJSON))
	defer C.free(unsafe.Pointer(cProofsArray))

	var cOutRecProof *C.char
	ret := C.lazarus_zk_aggregate_proofs(cProofsArray, &cOutRecProof)
	if ret != 0 || cOutRecProof == nil {
		return "", fmt.Errorf("failed to aggregate zk-STARK proofs in Rust core")
	}
	defer C.lazarus_zk_free_string(cOutRecProof)

	return C.GoString(cOutRecProof), nil
}

// VerifyRecursiveProof verifies a recursive zk-STARK proof
func (mb *MathBridge) VerifyRecursiveProof(recProofJSON string) (bool, error) {
	if recProofJSON == "" {
		return false, fmt.Errorf("recursive proof JSON cannot be empty")
	}

	cProof := C.CString(recProofJSON)
	defer C.free(unsafe.Pointer(cProof))

	res := C.lazarus_zk_verify_recursive_proof(cProof)
	if res < 0 {
		return false, fmt.Errorf("invalid or malformed recursive zk-STARK proof JSON")
	}

	return res == 1, nil
}

// ComputeDeterministicNormalization normalizes a slice of int64 (Q32.32) using the Rust deterministic engine
func (mb *MathBridge) ComputeDeterministicNormalization(data []int64) ([]int64, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty tensor data")
	}

	cData := (*C.int64_t)(unsafe.Pointer(&data[0]))
	tensor := C.lazarus_tensor_new(cData, C.uintptr_t(len(data)))
	if tensor == nil {
		return nil, fmt.Errorf("failed to allocate LazarusTensor in Rust core")
	}
	defer C.lazarus_tensor_free(tensor)

	C.lazarus_tensor_normalize(tensor)

	result := make([]int64, len(data))
	for i := 0; i < len(data); i++ {
		var val C.int64_t
		ret := C.lazarus_tensor_get(tensor, C.uintptr_t(i), &val)
		if ret != 0 {
			return nil, fmt.Errorf("failed to get tensor element at index %d", i)
		}
		result[i] = int64(val)
	}

	return result, nil
}

// ComputeDotProduct calculates dot product between two Q32.32 tensors deterministically
func (mb *MathBridge) ComputeDotProduct(a, b []int64) (int64, error) {
	if len(a) == 0 || len(b) == 0 {
		return 0, fmt.Errorf("empty tensor inputs")
	}

	cDataA := (*C.int64_t)(unsafe.Pointer(&a[0]))
	tensorA := C.lazarus_tensor_new(cDataA, C.uintptr_t(len(a)))
	if tensorA == nil {
		return 0, fmt.Errorf("failed to allocate tensor A")
	}
	defer C.lazarus_tensor_free(tensorA)

	cDataB := (*C.int64_t)(unsafe.Pointer(&b[0]))
	tensorB := C.lazarus_tensor_new(cDataB, C.uintptr_t(len(b)))
	if tensorB == nil {
		return 0, fmt.Errorf("failed to allocate tensor B")
	}
	defer C.lazarus_tensor_free(tensorB)

	dot := C.lazarus_tensor_dot(tensorA, tensorB)
	return int64(dot), nil
}

// VerifyFraudProof checks if reportedOutput matches deterministic normalization of inputData.
// Returns true if fraud is proven (discrepancy detected), false if honest.
func (mb *MathBridge) VerifyFraudProof(reportedOutput, inputData []int64) (bool, error) {
	if len(reportedOutput) == 0 || len(inputData) == 0 {
		return false, fmt.Errorf("empty input slices for fraud verification")
	}

	cReported := (*C.int64_t)(unsafe.Pointer(&reportedOutput[0]))
	cInput := (*C.int64_t)(unsafe.Pointer(&inputData[0]))

	res := C.lazarus_verify_fraud_proof(
		cReported, C.uintptr_t(len(reportedOutput)),
		cInput, C.uintptr_t(len(inputData)),
	)

	if res < 0 {
		return false, fmt.Errorf("error in C-ABI fraud proof verifier")
	}

	return res == 1, nil
}

// VerifyStarkDiscrepancy evaluates whether claimedOutput matches deterministic dot-product between a and b.
// Returns true if fraud is proven (discrepancy detected), false if honest.
func (mb *MathBridge) VerifyStarkDiscrepancy(claimedOutput int64, a, b []int64) (bool, error) {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return false, fmt.Errorf("invalid tensor slices for zk-STARK discrepancy verification")
	}

	cDataA := (*C.int64_t)(unsafe.Pointer(&a[0]))
	cDataB := (*C.int64_t)(unsafe.Pointer(&b[0]))

	res := C.lazarus_verify_stark_discrepancy(
		C.int64_t(claimedOutput),
		cDataA, cDataB, C.uintptr_t(len(a)),
	)

	if res < 0 {
		return false, fmt.Errorf("error in C-ABI zk-STARK discrepancy verifier")
	}

	return res == 1, nil
}

// GenerateZKShardProof produces a succinct zero-knowledge STARK proof of state sharding
// using the Plonky3 AIR engine in lazarus-math-core.
func (mb *MathBridge) GenerateZKShardProof(shardID uint64, initialState int64, steps uint32, inputs []int64) (*types.ZKShardProof, string, error) {
	if steps == 0 {
		return nil, "", fmt.Errorf("steps must be greater than zero")
	}

	var cInputs *C.int64_t
	var inputsLen C.uintptr_t
	if len(inputs) > 0 {
		cInputs = (*C.int64_t)(unsafe.Pointer(&inputs[0]))
		inputsLen = C.uintptr_t(len(inputs))
	}

	var cOutProof *C.char
	ret := C.lazarus_zk_generate_shard_proof(
		C.uint64_t(shardID),
		C.int64_t(initialState),
		C.uint32_t(steps),
		cInputs,
		inputsLen,
		&cOutProof,
	)

	if ret != 0 || cOutProof == nil {
		return nil, "", fmt.Errorf("failed to generate zk-STARK shard proof in Rust core")
	}
	defer C.lazarus_zk_free_string(cOutProof)

	proofJSON := C.GoString(cOutProof)
	var proof types.ZKShardProof
	if err := json.Unmarshal([]byte(proofJSON), &proof); err != nil {
		return nil, "", fmt.Errorf("failed to decode generated zk-STARK proof JSON: %w", err)
	}

	return &proof, proofJSON, nil
}

// VerifyZKShardProof verifies a succinct zero-knowledge STARK shard proof via lazarus-math-core.
// Returns true if proof is valid, false if invalid/tampered, or an error on parse failure.
func (mb *MathBridge) VerifyZKShardProof(proofJSON string) (bool, error) {
	if proofJSON == "" {
		return false, fmt.Errorf("proof JSON cannot be empty")
	}

	cProof := C.CString(proofJSON)
	defer C.free(unsafe.Pointer(cProof))

	res := C.lazarus_zk_verify_shard_proof(cProof)
	if res < 0 {
		return false, fmt.Errorf("invalid or malformed zk-STARK proof JSON")
	}

	return res == 1, nil
}


// CalculateRoyalties calculates deterministic distribution of a fee using default 85/10/5
func (mb *MathBridge) CalculateRoyalties(totalFee int64) (creator int64, validator int64, treasury int64, err error) {
	return mb.CalculateRoyaltiesDynamic(totalFee, 85, 10, 5)
}

// CalculateRoyaltiesDynamic calculates deterministic distribution of a fee using dynamic percentages
func (mb *MathBridge) CalculateRoyaltiesDynamic(totalFee, creatorPct, validatorPct, treasuryPct int64) (creator int64, validator int64, treasury int64, err error) {
	var cCreator, cValidator, cTreasury C.int64_t
	ret := C.lazarus_calculate_royalties_dynamic(
		C.int64_t(totalFee),
		C.int64_t(creatorPct),
		C.int64_t(validatorPct),
		C.int64_t(treasuryPct),
		&cCreator,
		&cValidator,
		&cTreasury,
	)
	if ret != 0 {
		return 0, 0, 0, fmt.Errorf("failed to calculate dynamic royalties deterministically (code %d)", int(ret))
	}
	return int64(cCreator), int64(cValidator), int64(cTreasury), nil
}

