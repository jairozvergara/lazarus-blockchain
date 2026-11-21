package types

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestMsgRegisterEncryptedModel_ValidateBasic(t *testing.T) {
	fee := sdk.NewCoins(sdk.NewInt64Coin("ulaz", 100))
	validMsg := NewMsgRegisterEncryptedModel("creator1", "hash1", "Paillier", fee)
	if err := validMsg.ValidateBasic(); err != nil {
		t.Fatalf("expected valid msg, got: %v", err)
	}

	invalidMsg1 := NewMsgRegisterEncryptedModel("", "hash1", "Paillier", fee)
	if err := invalidMsg1.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty creator")
	}

	invalidMsg2 := NewMsgRegisterEncryptedModel("creator1", "", "Paillier", fee)
	if err := invalidMsg2.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty model hash")
	}

	invalidMsg3 := NewMsgRegisterEncryptedModel("creator1", "hash1", "", fee)
	if err := invalidMsg3.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty crypto scheme")
	}

	invalidMsg4 := NewMsgRegisterEncryptedModel("creator1", "hash1", "Paillier", sdk.Coins{})
	if err := invalidMsg4.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty fee")
	}
}

func TestMsgExecuteHomomorphicInference_ValidateBasic(t *testing.T) {
	validMsg := NewMsgExecuteHomomorphicInference("sender1", "hash1", "input", "validator1")
	if err := validMsg.ValidateBasic(); err != nil {
		t.Fatalf("expected valid msg, got: %v", err)
	}

	invalidMsg1 := NewMsgExecuteHomomorphicInference("", "hash1", "input", "validator1")
	if err := invalidMsg1.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty sender")
	}

	invalidMsg2 := NewMsgExecuteHomomorphicInference("sender1", "", "input", "validator1")
	if err := invalidMsg2.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty model hash")
	}

	invalidMsg3 := NewMsgExecuteHomomorphicInference("sender1", "hash1", "", "validator1")
	if err := invalidMsg3.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty input data")
	}

	invalidMsg4 := NewMsgExecuteHomomorphicInference("sender1", "hash1", "input", "")
	if err := invalidMsg4.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty validator")
	}
}
