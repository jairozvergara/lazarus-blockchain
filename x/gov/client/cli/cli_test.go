package cli

import (
	"testing"
)

func TestGovCLICommands(t *testing.T) {
	txCmd := GetTxCmd()
	if txCmd == nil || txCmd.Name() != "gov" {
		t.Fatalf("Esperado comando tx gov")
	}

	queryCmd := GetQueryCmd()
	if queryCmd == nil || queryCmd.Name() != "gov" {
		t.Fatalf("Esperado comando query gov")
	}

	submitCmd := NewCmdSubmitProposal()
	if submitCmd.Use != "submit-proposal [proposer] [title] [content]" {
		t.Fatalf("Comando submit-proposal incorrecto: %s", submitCmd.Use)
	}

	voteCmd := NewCmdVote()
	if voteCmd.Use != "vote [voter] [proposal_id] [option]" {
		t.Fatalf("Comando vote incorrecto: %s", voteCmd.Use)
	}
}
