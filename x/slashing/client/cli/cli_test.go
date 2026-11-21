package cli

import (
	"testing"
)

func TestSlashingCLI_Commands(t *testing.T) {
	txCmd := GetTxCmd()
	if txCmd.Use != "slashing" {
		t.Fatalf("expected txCmd.Use to be 'slashing', got %s", txCmd.Use)
	}

	challengeCmd := NewCmdChallengeInference()
	if challengeCmd.Use != "challenge-inference [challenger] [validator] [model_hash] [reported_output] [actual_input] [slash_amount]" {
		t.Fatalf("unexpected challengeCmd.Use: %s", challengeCmd.Use)
	}

	// Test validation error when args are missing
	err := challengeCmd.Args(challengeCmd, []string{"user", "val", "model"})
	if err == nil {
		t.Fatalf("expected error when fewer than 6 args are passed")
	}

	// Test validation succeeds with 6 args
	err = challengeCmd.Args(challengeCmd, []string{"user", "val", "model", "out", "in", "1000ulaz"})
	if err != nil {
		t.Fatalf("expected 6 args to pass validation, got %v", err)
	}

	queryCmd := GetQueryCmd()
	if queryCmd.Use != "slashing" {
		t.Fatalf("expected queryCmd.Use to be 'slashing', got %s", queryCmd.Use)
	}

	listCmd := CmdListSlashed()
	if listCmd.Use != "list-records" {
		t.Fatalf("expected listCmd.Use to be 'list-records', got %s", listCmd.Use)
	}
}
