package cli

import (
	"testing"
)

func TestOracleCLICommands(t *testing.T) {
	txCmd := GetTxCmd()
	if txCmd == nil || txCmd.Name() != "oracle" {
		t.Fatalf("Esperado comando tx oracle")
	}

	queryCmd := GetQueryCmd()
	if queryCmd == nil || queryCmd.Name() != "oracle" {
		t.Fatalf("Esperado comando query oracle")
	}

	feedDataCmd := NewCmdSubmitFeedData()
	if feedDataCmd.Use != "feed-data [feed_id] [value] [source]" {
		t.Fatalf("Comando feed-data incorrecto: %s", feedDataCmd.Use)
	}
}
