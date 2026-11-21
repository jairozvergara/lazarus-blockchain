package types

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestMsgChallengeInference_ValidateBasic(t *testing.T) {
	slashAmt := sdk.NewCoins(sdk.NewInt64Coin("ulaz", 50000))
	validMsg := NewMsgChallengeInference(
		"lazarus1challenger", "lazarus1val", "QmModel01",
		"0xfake_output", "canonical_input", slashAmt,
	)
	if err := validMsg.ValidateBasic(); err != nil {
		t.Fatalf("expected valid msg, got: %v", err)
	}

	invalidChallenger := NewMsgChallengeInference(
		"", "lazarus1val", "QmModel01",
		"0xfake_output", "canonical_input", slashAmt,
	)
	if err := invalidChallenger.ValidateBasic(); err == nil {
		t.Fatalf("expected error on empty challenger")
	}

	invalidVal := NewMsgChallengeInference(
		"lazarus1challenger", "", "QmModel01",
		"0xfake_output", "canonical_input", slashAmt,
	)
	if err := invalidVal.ValidateBasic(); err == nil {
		t.Fatalf("expected error on empty validator")
	}

	invalidSlash := NewMsgChallengeInference(
		"lazarus1challenger", "lazarus1val", "QmModel01",
		"0xfake_output", "canonical_input", sdk.Coins{},
	)
	if err := invalidSlash.ValidateBasic(); err == nil {
		t.Fatalf("expected error on empty slash amount")
	}
}
