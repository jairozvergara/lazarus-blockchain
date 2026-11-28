package keeper

import (
	"reflect"
	"testing"
	"lazarus/x/computation/types"
)

func TestMathBridge_ComputeDeterministicNormalization(t *testing.T) {
	bridge := NewMathBridge()

	// Error handling for empty data
	_, err := bridge.ComputeDeterministicNormalization(nil)
	if err == nil {
		t.Fatalf("expected error on nil slice, got nil")
	}

	_, err = bridge.ComputeDeterministicNormalization([]int64{})
	if err == nil {
		t.Fatalf("expected error on empty slice, got nil")
	}

	// Normalization calculation
	data := []int64{1 << 32, 2 << 32, 3 << 32}
	res1, err := bridge.ComputeDeterministicNormalization(data)
	if err != nil {
		t.Fatalf("ComputeDeterministicNormalization failed: %v", err)
	}
	if len(res1) != len(data) {
		t.Fatalf("expected length %d, got %d", len(data), len(res1))
	}

	// Determinism check: multiple runs must yield identical results byte-for-byte
	res2, err := bridge.ComputeDeterministicNormalization(data)
	if err != nil {
		t.Fatalf("ComputeDeterministicNormalization failed on 2nd run: %v", err)
	}

	if !reflect.DeepEqual(res1, res2) {
		t.Fatalf("normalization is not deterministic: %v vs %v", res1, res2)
	}

	// Verify mantissa truncation mask (& !0xFF)
	for idx, val := range res1 {
		if val&0xFF != 0 {
			t.Errorf("value at index %d (%d) does not satisfy mantissa truncation mask (!0xFF)", idx, val)
		}
	}
}

func TestMathBridge_ComputeDotProduct(t *testing.T) {
	bridge := NewMathBridge()

	// Error handling
	_, err := bridge.ComputeDotProduct(nil, []int64{1 << 32})
	if err == nil {
		t.Fatalf("expected error on nil input A")
	}
	_, err = bridge.ComputeDotProduct([]int64{1 << 32}, nil)
	if err == nil {
		t.Fatalf("expected error on nil input B")
	}

	// Dot product verification: (1 << 32) * (2 << 32) in Q32.32
	// Expected = (2 << 32) & !0xFF
	a := []int64{1 << 32}
	b := []int64{2 << 32}
	dot, err := bridge.ComputeDotProduct(a, b)
	if err != nil {
		t.Fatalf("ComputeDotProduct failed: %v", err)
	}

	expected := (int64(2) << 32) & ^int64(0xFF)
	if dot != expected {
		t.Fatalf("expected dot product %d, got %d", expected, dot)
	}
}

func TestMathBridge_VerifyFraudProof(t *testing.T) {
	bridge := NewMathBridge()

	input := []int64{1 << 32, 2 << 32, 3 << 32}
	expected, err := bridge.ComputeDeterministicNormalization(input)
	if err != nil {
		t.Fatalf("ComputeDeterministicNormalization failed: %v", err)
	}

	// 1. Honest validator: reported == expected -> isFraud must be false
	isFraud, err := bridge.VerifyFraudProof(expected, input)
	if err != nil {
		t.Fatalf("VerifyFraudProof failed: %v", err)
	}
	if isFraud {
		t.Fatalf("expected isFraud=false for honest execution, got true")
	}

	// 2. Fraudulent validator: reported differs -> isFraud must be true
	tampered := make([]int64, len(expected))
	copy(tampered, expected)
	tampered[0] += 0x100 // alter value

	isFraud, err = bridge.VerifyFraudProof(tampered, input)
	if err != nil {
		t.Fatalf("VerifyFraudProof failed: %v", err)
	}
	if !isFraud {
		t.Fatalf("expected isFraud=true for tampered execution, got false")
	}
}

func TestMathBridge_VerifyStarkDiscrepancy(t *testing.T) {
	bridge := NewMathBridge()

	a := []int64{1 << 32}
	b := []int64{2 << 32}
	honestDot, err := bridge.ComputeDotProduct(a, b)
	if err != nil {
		t.Fatalf("ComputeDotProduct failed: %v", err)
	}

	// Honest
	isFraud, err := bridge.VerifyStarkDiscrepancy(honestDot, a, b)
	if err != nil {
		t.Fatalf("VerifyStarkDiscrepancy failed: %v", err)
	}
	if isFraud {
		t.Fatalf("expected isFraud=false for honest dot product")
	}

	// Fraudulent
	isFraud, err = bridge.VerifyStarkDiscrepancy(honestDot+500, a, b)
	if err != nil {
		t.Fatalf("VerifyStarkDiscrepancy failed: %v", err)
	}
	if !isFraud {
		t.Fatalf("expected isFraud=true for discrepant dot product")
	}
}

func TestMathBridge_CalculateRoyaltiesDynamic(t *testing.T) {
	bridge := NewMathBridge()

	// Default 85/10/5
	c, v, tr, err := bridge.CalculateRoyalties(1000)
	if err != nil {
		t.Fatalf("CalculateRoyalties failed: %v", err)
	}
	if c != 850 || v != 100 || tr != 50 {
		t.Fatalf("expected 850/100/50, got %d/%d/%d", c, v, tr)
	}

	// Dynamic 75/20/5
	c, v, tr, err = bridge.CalculateRoyaltiesDynamic(1000, 75, 20, 5)
	if err != nil {
		t.Fatalf("CalculateRoyaltiesDynamic failed: %v", err)
	}
	if c != 750 || v != 200 || tr != 50 {
		t.Fatalf("expected 750/200/50, got %d/%d/%d", c, v, tr)
	}
}

func TestMathBridge_ZKProofsAndAggregation(t *testing.T) {
	bridge := NewMathBridge()

	// 1. Generate Proof 1
	inputs1 := []int64{1 << 32, 2 << 32}
	proof1, proof1JSON, err := bridge.GenerateZKShardProof(1, 100<<32, 8, inputs1)
	if err != nil || proof1 == nil {
		t.Fatalf("GenerateZKShardProof 1 failed: %v", err)
	}

	valid1, err := bridge.VerifyZKShardProof(proof1JSON)
	if err != nil || !valid1 {
		t.Fatalf("VerifyZKShardProof 1 failed: %v", err)
	}

	// 2. Generate Proof 2
	inputs2 := []int64{3 << 32, 4 << 32}
	proof2, proof2JSON, err := bridge.GenerateZKShardProof(2, 200<<32, 8, inputs2)
	if err != nil || proof2 == nil {
		t.Fatalf("GenerateZKShardProof 2 failed: %v", err)
	}

	valid2, err := bridge.VerifyZKShardProof(proof2JSON)
	if err != nil || !valid2 {
		t.Fatalf("VerifyZKShardProof 2 failed: %v", err)
	}

	// 3. Aggregate Proofs
	proofs := []*types.ZKShardProof{proof1, proof2}
	recProofJSON, err := bridge.AggregateZKProofs(proofs)
	if err != nil || recProofJSON == "" {
		t.Fatalf("AggregateZKProofs failed: %v", err)
	}

	// 4. Verify Recursive Proof
	validRec, err := bridge.VerifyRecursiveProof(recProofJSON)
	if err != nil || !validRec {
		t.Fatalf("VerifyRecursiveProof failed: %v", err)
	}
}


