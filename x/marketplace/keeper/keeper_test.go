package keeper

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/marketplace/types"
	tokenkeeper "lazarus/x/token/keeper"
)

func TestMarketplaceKeeper_RegisterAndExecute(t *testing.T) {
	t.Setenv("LAZARUS_HOME", t.TempDir())

	// Mock keepers
	tk := tokenkeeper.NewKeeper(nil, nil)
	mk := NewKeeper(nil, nil, tk)
	_ = mk.UpdateParams(types.DefaultMarketplaceParams())

	// Mock context
	var ctx sdk.Context

	// Seed balances (reset to deterministic baseline)
	_ = tk.SetBalance("creator1", sdk.NewInt64Coin("ulaz", 0))
	_ = tk.SetBalance("validator1", sdk.NewInt64Coin("ulaz", 0))
	_ = tk.SetBalance("lazarus1treasury", sdk.NewInt64Coin("ulaz", 0))
	_ = tk.SetBalance("sender1", sdk.NewInt64Coin("ulaz", 10000))

	// Register Model
	fee := sdk.NewCoins(sdk.NewInt64Coin("ulaz", 1000)) // 1000 ulaz to easily check 85%, 10%, 5%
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

	// Verify Royalties (85% creator, 10% validator, 5% treasury)
	// 1000 ulaz total
	// Creator: 850
	// Validator: 100
	// Treasury: 50
	creatorBal := tk.GetBalance("creator1", "ulaz").Amount.Int64()
	if creatorBal != 850 {
		t.Errorf("expected creator balance to be 850, got %d", creatorBal)
	}

	validatorBal := tk.GetBalance("validator1", "ulaz").Amount.Int64()
	if validatorBal != 100 {
		t.Errorf("expected validator balance to be 100, got %d", validatorBal)
	}

	treasuryBal := tk.GetBalance("lazarus1treasury", "ulaz").Amount.Int64()
	if treasuryBal != 50 {
		t.Errorf("expected treasury balance to be 50, got %d", treasuryBal)
	}

	senderBal := tk.GetBalance("sender1", "ulaz").Amount.Int64()
	if senderBal != 9000 {
		t.Errorf("expected sender balance to be 9000, got %d", senderBal)
	}

	// Test non-existent model
	msgExecuteInvalid := types.NewMsgExecuteHomomorphicInference("sender1", "invalid_hash", "enc_data", "validator1")
	err = mk.ExecuteInference(ctx, msgExecuteInvalid)
	if err == nil {
		t.Fatalf("expected error for non-existent model, got nil")
	}
}
