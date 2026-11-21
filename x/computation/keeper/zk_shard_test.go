package keeper

import (
	"encoding/json"
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/computation/types"
)

func TestMathBridge_GenerateAndVerifyZKShardProof(t *testing.T) {
	bridge := NewMathBridge()

	shardID := uint64(55)
	initialState := int64(100) << 32
	steps := uint32(16)
	inputs := []int64{2 << 32, 3 << 32}

	proof, proofJSON, err := bridge.GenerateZKShardProof(shardID, initialState, steps, inputs)
	if err != nil {
		t.Fatalf("GenerateZKShardProof failed: %v", err)
	}

	if proof.ShardID != shardID {
		t.Fatalf("expected shard ID %d, got %d", shardID, proof.ShardID)
	}
	if proof.NumSteps != steps {
		t.Fatalf("expected num steps %d, got %d", steps, proof.NumSteps)
	}
	if proof.PreStateRoot == "" || proof.PostStateRoot == "" {
		t.Fatalf("pre/post state roots should not be empty")
	}
	if proof.TraceCommitment == "" || proof.FriCommitment == "" {
		t.Fatalf("commitments should not be empty")
	}
	if len(proof.QueryIndices) == 0 {
		t.Fatalf("query indices should not be empty")
	}

	// 1. Verify honest proof
	valid, err := bridge.VerifyZKShardProof(proofJSON)
	if err != nil {
		t.Fatalf("VerifyZKShardProof failed: %v", err)
	}
	if !valid {
		t.Fatalf("expected honest zk-STARK proof to be valid")
	}

	// 2. Reject tampered post-state root
	tamperedPost := strings.Replace(
		proofJSON,
		`"post_state_root":"`+proof.PostStateRoot+`"`,
		`"post_state_root":"0000000000000000000000000000000000000000000000000000000000000000"`,
		1,
	)
	valid, err = bridge.VerifyZKShardProof(tamperedPost)
	if err != nil {
		t.Fatalf("verification should execute even if tampered, got err: %v", err)
	}
	if valid {
		t.Fatalf("tampered post_state_root must be rejected")
	}

	// 3. Reject tampered shard ID
	tamperedShard := strings.Replace(
		proofJSON,
		`"shard_id":55`,
		`"shard_id":999`,
		1,
	)
	valid, err = bridge.VerifyZKShardProof(tamperedShard)
	if err != nil {
		t.Fatalf("verification should execute, got err: %v", err)
	}
	if valid {
		t.Fatalf("tampered shard_id must be rejected")
	}
}

func TestKeeper_ProcessZKShardProof(t *testing.T) {
	k := NewKeeper(nil, nil)
	ctx := sdk.Context{}.WithBlockHeight(10)

	bridge := NewMathBridge()
	shardID := uint64(77)
	proof, proofJSON, err := bridge.GenerateZKShardProof(shardID, 50<<32, 8, []int64{1 << 32})
	if err != nil {
		t.Fatalf("failed to generate zk proof: %v", err)
	}

	// 1. Process honest proof
	msg := types.NewMsgSubmitZKShardProof("lazarus1validator_test", shardID, proofJSON)
	record, err := k.ProcessZKShardProof(ctx, msg)
	if err != nil {
		t.Fatalf("expected honest zk proof to process successfully, got: %v", err)
	}

	if record.ShardID != shardID {
		t.Fatalf("expected shard ID %d, got %d", shardID, record.ShardID)
	}
	if !record.Verified {
		t.Fatalf("expected record to be marked as verified")
	}
	if record.BlockHeight != 10 {
		t.Fatalf("expected block height 10, got %d", record.BlockHeight)
	}

	// Query proof from keeper
	stored, exists := k.GetZKShardProof(shardID)
	if !exists {
		t.Fatalf("expected shard proof %d to exist in keeper", shardID)
	}
	if stored.ProofHash != proof.ProofHash {
		t.Fatalf("expected proof hash %s, got %s", proof.ProofHash, stored.ProofHash)
	}

	all := k.ListZKShardProofs()
	if len(all) == 0 {
		t.Fatalf("expected list of shard proofs to not be empty")
	}

	// 2. Reject tampered proof
	var pCopy types.ZKShardProof
	_ = json.Unmarshal([]byte(proofJSON), &pCopy)
	pCopy.PostStateRoot = "0000000000000000000000000000000000000000000000000000000000000000"
	tamperedJSON, _ := json.Marshal(pCopy)

	badMsg := types.NewMsgSubmitZKShardProof("lazarus1validator_test", shardID, string(tamperedJSON))
	_, err = k.ProcessZKShardProof(ctx, badMsg)
	if err == nil {
		t.Fatalf("expected keeper to reject tampered proof with error")
	}
}
