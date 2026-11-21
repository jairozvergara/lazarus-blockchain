package types

import (
	"testing"
)

func TestMsgSubmitTask_ValidateBasic(t *testing.T) {
	validMsg := NewMsgSubmitTask("lazarus1creator", "task-001", "hash123", "data")
	if err := validMsg.ValidateBasic(); err != nil {
		t.Fatalf("expected valid msg, got: %v", err)
	}

	invalidMsg := NewMsgSubmitTask("", "task-001", "hash123", "data")
	if err := invalidMsg.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty creator")
	}

	invalidMsg2 := NewMsgSubmitTask("creator", "", "hash123", "data")
	if err := invalidMsg2.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty task id")
	}

	invalidMsg3 := NewMsgSubmitTask("creator", "task-001", "", "data")
	if err := invalidMsg3.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty model hash")
	}
}

func TestMsgSubmitProof_ValidateBasic(t *testing.T) {
	validProof := NewMsgSubmitProof("lazarus1val", "task-001", "res_output", "Modern-AVX512")
	if err := validProof.ValidateBasic(); err != nil {
		t.Fatalf("expected valid proof, got: %v", err)
	}

	invalidProof := NewMsgSubmitProof("", "task-001", "res_output", "Modern-AVX512")
	if err := invalidProof.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty validator")
	}

	invalidProof2 := NewMsgSubmitProof("val", "", "res_output", "Modern-AVX512")
	if err := invalidProof2.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty task id")
	}

	invalidProof3 := NewMsgSubmitProof("val", "task-001", "", "Modern-AVX512")
	if err := invalidProof3.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty result output")
	}
}
