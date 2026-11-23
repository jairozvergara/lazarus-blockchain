package types

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestMsgRegisterEncryptedModel_ValidateBasic(t *testing.T) {
	fee := sdk.NewCoins(sdk.NewInt64Coin("ulaz", 100))
	validMsg := NewMsgRegisterEncryptedModel("creator1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "Paillier", fee)
	if err := validMsg.ValidateBasic(); err != nil {
		t.Fatalf("expected valid msg, got: %v", err)
	}

	invalidMsg1 := NewMsgRegisterEncryptedModel("", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "Paillier", fee)
	if err := invalidMsg1.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty creator")
	}

	invalidMsg2 := NewMsgRegisterEncryptedModel("creator1", "", "Paillier", fee)
	if err := invalidMsg2.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty model hash")
	}

	invalidMsg3 := NewMsgRegisterEncryptedModel("creator1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "", fee)
	if err := invalidMsg3.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty crypto scheme")
	}

	invalidMsg4 := NewMsgRegisterEncryptedModel("creator1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "Paillier", sdk.Coins{})
	if err := invalidMsg4.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty fee")
	}
}

func TestMsgExecuteHomomorphicInference_ValidateBasic(t *testing.T) {
	validMsg := NewMsgExecuteHomomorphicInference("sender1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "input", "validator1")
	if err := validMsg.ValidateBasic(); err != nil {
		t.Fatalf("expected valid msg, got: %v", err)
	}

	invalidMsg1 := NewMsgExecuteHomomorphicInference("", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "input", "validator1")
	if err := invalidMsg1.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty sender")
	}

	invalidMsg2 := NewMsgExecuteHomomorphicInference("sender1", "", "input", "validator1")
	if err := invalidMsg2.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty model hash")
	}

	invalidMsg3 := NewMsgExecuteHomomorphicInference("sender1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "", "validator1")
	if err := invalidMsg3.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty input data")
	}

	invalidMsg4 := NewMsgExecuteHomomorphicInference("sender1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "input", "")
	if err := invalidMsg4.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty validator")
	}
}
