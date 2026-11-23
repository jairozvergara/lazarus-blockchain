package keeper

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/marketplace/types"
	tokenkeeper "lazarus/x/token/keeper"
)

func TestMarketplaceKeeper_RegisterAndExecute(t *testing.T) {
	// Mock keepers
	tk := tokenkeeper.NewKeeper(nil, nil)
	mk := NewKeeper(nil, nil, tk)

	// Mock context
	var ctx sdk.Context

	// Seed sender balance
	_ = tk.SetBalance("sender1", sdk.NewInt64Coin("ulaz", 10000))

	// Register Model
	fee := sdk.NewCoins(sdk.NewInt64Coin("ulaz", 100))
	msgRegister := types.NewMsgRegisterEncryptedModel("creator1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "Paillier", fee)
	
	err := mk.RegisterModel(ctx, msgRegister)
	if err != nil {
		t.Fatalf("failed to register model: %v", err)
	}

	// Verify it exists
	_, exists := mk.GetModel("ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba")
	if !exists {
		t.Fatalf("model not found after registration")
	}

	// Execute Inference
	msgExecute := types.NewMsgExecuteHomomorphicInference("sender1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "enc_data", "validator1")
	
	err = mk.ExecuteInference(ctx, msgExecute)
	if err != nil {
		t.Fatalf("failed to execute inference: %v", err)
	}

	// Test non-existent model
	msgExecuteInvalid := types.NewMsgExecuteHomomorphicInference("sender1", "invalid_hash", "enc_data", "validator1")
	err = mk.ExecuteInference(ctx, msgExecuteInvalid)
	if err == nil {
		t.Fatalf("expected error for non-existent model, got nil")
	}
}
