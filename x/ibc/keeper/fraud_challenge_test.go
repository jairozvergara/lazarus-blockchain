package keeper

import (
	"testing"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/ibc/types"
)

func TestIBCFraudChallenge(t *testing.T) {
	keeper := NewKeeper("ibc")
	msgServer := NewMsgServerImpl(keeper)
	ctx := sdk.Context{}

	// Test 1: Valid proof
	msgValid := types.NewMsgIBCFraudChallenge("lazarus1challenger", "lazarus1malicious", "valid_proof", "channel-0", "1000ulaz")
	err := msgServer.IBCFraudChallenge(ctx, msgValid)
	if err != nil {
		t.Errorf("Expected nil error for valid proof, got %v", err)
	}

	// Test 2: Invalid proof (should trigger fraud error)
	msgInvalid := types.NewMsgIBCFraudChallenge("lazarus1challenger", "lazarus1malicious", "invalid_zk_proof", "channel-0", "1000ulaz")
	err = msgServer.IBCFraudChallenge(ctx, msgInvalid)
	if err == nil {
		t.Errorf("Expected error for invalid proof, got nil")
	}
	expectedErrMsg := "fraud detected: invalid zk-STARK proof for target lazarus1malicious"
	if err.Error() != expectedErrMsg {
		t.Errorf("Expected error message '%s', got '%v'", expectedErrMsg, err.Error())
	}
}
