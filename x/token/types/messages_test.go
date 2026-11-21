package types

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestMsgSend_ValidateBasic(t *testing.T) {
	coins := sdk.NewCoins(sdk.NewInt64Coin("ulaz", 1000000))
	validMsg := NewMsgSend("lazarus1from", "lazarus1to", coins)
	if err := validMsg.ValidateBasic(); err != nil {
		t.Fatalf("expected valid msg, got: %v", err)
	}

	invalidFrom := NewMsgSend("", "lazarus1to", coins)
	if err := invalidFrom.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty from address")
	}

	invalidTo := NewMsgSend("lazarus1from", "", coins)
	if err := invalidTo.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty to address")
	}

	invalidCoins := NewMsgSend("lazarus1from", "lazarus1to", sdk.Coins{})
	if err := invalidCoins.ValidateBasic(); err == nil {
		t.Fatalf("expected error for empty/zero coins")
	}
}
