package cli

import (
	"testing"
)

func TestIBCCLICommands(t *testing.T) {
	txCmd := GetTxCmd()
	if txCmd == nil || txCmd.Name() != "ibc" {
		t.Fatalf("Esperado comando tx ibc")
	}

	queryCmd := GetQueryCmd()
	if queryCmd == nil || queryCmd.Name() != "ibc" {
		t.Fatalf("Esperado comando query ibc")
	}

	sendCmd := NewCmdSendPacket()
	if sendCmd.Use != "send-packet [sender] [channel] [data] [zk_proof]" {
		t.Fatalf("Comando send-packet incorrecto: %s", sendCmd.Use)
	}

	recvCmd := NewCmdRecvPacket()
	if recvCmd.Use != "recv-packet [relayer] [data]" {
		t.Fatalf("Comando recv-packet incorrecto: %s", recvCmd.Use)
	}

	transferCmd := NewCmdIBCTransfer()
	if transferCmd.Use != "transfer [sender] [receiver] [amount] [channel]" {
		t.Fatalf("Comando transfer incorrecto: %s", transferCmd.Use)
	}

	fraudCmd := NewCmdIBCFraudChallenge()
	if fraudCmd.Use != "fraud-challenge [challenger] [target_node] [zk_proof] [channel] [slash_amount]" {
		t.Fatalf("Comando fraud-challenge incorrecto: %s", fraudCmd.Use)
	}
}
