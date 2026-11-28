package keeper

import (
	"reflect"
	"testing"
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

