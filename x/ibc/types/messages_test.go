package types

import (
	"testing"
)

func TestMsgIBCTransfer(t *testing.T) {
	msg := NewMsgIBCTransfer("user1", "user2", "100ulaz", "channel-0")
	if err := msg.ValidateBasic(); err != nil {
		t.Errorf("Valid msg failed: %v", err)
	}
}

func TestMsgIBCModelSettlement(t *testing.T) {
	msg := NewMsgIBCModelSettlement("user1", "hash123", "channel-1")
	if err := msg.ValidateBasic(); err != nil {
		t.Errorf("Valid msg failed: %v", err)
	}
}