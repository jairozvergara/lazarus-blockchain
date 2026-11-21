package keeper

import (
	"testing"
)

func TestWASMVM_ExecuteBytecode(t *testing.T) {
	vm := NewWASMVM(100000)
	bytecode := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}
	input := "test_inference_data"

	res, err := vm.ExecuteBytecode(bytecode, input)
	if err != nil {
		t.Fatalf("ExecuteBytecode failed: %v", err)
	}

	if len(res) == 0 {
		t.Fatalf("expected non-empty result")
	}

	// Determinism: same input & bytecode must yield exact same hash
	vm2 := NewWASMVM(100000)
	res2, err := vm2.ExecuteBytecode(bytecode, input)
	if err != nil {
		t.Fatalf("second execution failed: %v", err)
	}
	if res != res2 {
		t.Fatalf("WASM execution non-deterministic: %s != %s", res, res2)
	}

	// Test out of gas
	lowGasVM := NewWASMVM(4000)
	_, err = lowGasVM.ExecuteBytecode(bytecode, input)
	if err == nil {
		t.Fatalf("expected out of gas error, got nil")
	}
}
