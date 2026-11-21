package types

import (
	"testing"
)

func TestZKShardProof_Validate(t *testing.T) {
	validProof := ZKShardProof{
		ShardID:         1,
		PreStateRoot:    "0xpre",
		PostStateRoot:   "0xpost",
		NumSteps:        8,
		TraceCommitment: "0xtrace",
		FriCommitment:   "0xfri",
		QueryIndices:    []uint32{0, 1},
		QueryStates:     [][]int64{{1, 2, 3, 4}, {5, 6, 7, 8}},
		MerkleProofs:    [][]string{{"p1"}, {"p2"}},
		ProofHash:       "0xhash",
	}

	if err := validProof.Validate(); err != nil {
		t.Fatalf("expected valid proof to pass validation, got: %v", err)
	}

	// 0 steps
	pZero := validProof
	pZero.NumSteps = 0
	if err := pZero.Validate(); err == nil {
		t.Fatalf("expected error on 0 steps")
	}

	// Empty pre-state root
	pNoPre := validProof
	pNoPre.PreStateRoot = ""
	if err := pNoPre.Validate(); err == nil {
		t.Fatalf("expected error on empty pre-state root")
	}

	// Empty post-state root
	pNoPost := validProof
	pNoPost.PostStateRoot = ""
	if err := pNoPost.Validate(); err == nil {
		t.Fatalf("expected error on empty post-state root")
	}

	// Mismatched queries
	pMismatch := validProof
	pMismatch.QueryStates = [][]int64{{1, 2, 3, 4}}
	if err := pMismatch.Validate(); err == nil {
		t.Fatalf("expected error on mismatched query dimensions")
	}
}

func TestMsgSubmitZKShardProof_ValidateBasic(t *testing.T) {
	msg := NewMsgSubmitZKShardProof("lazarus1validator", 42, `{"shard_id":42}`)
	if err := msg.ValidateBasic(); err != nil {
		t.Fatalf("expected valid msg, got: %v", err)
	}

	emptyVal := NewMsgSubmitZKShardProof("", 42, `{"shard_id":42}`)
	if err := emptyVal.ValidateBasic(); err == nil {
		t.Fatalf("expected error on empty validator")
	}

	emptyProof := NewMsgSubmitZKShardProof("lazarus1validator", 42, "")
	if err := emptyProof.ValidateBasic(); err == nil {
		t.Fatalf("expected error on empty proof_json")
	}
}
