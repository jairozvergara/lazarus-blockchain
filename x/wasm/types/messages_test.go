package types

import (
	"testing"
)

func TestMsgStoreCode(t *testing.T) {
        msg := NewMsgStoreCode("user1", "0x00asm", "dummyhash")
        if err := msg.ValidateBasic(); err != nil {
                t.Errorf("Valid msg failed: %v", err)
        }
        msg = NewMsgStoreCode("", "0x00asm", "dummyhash")
        if err := msg.ValidateBasic(); err == nil {
                t.Errorf("Invalid msg passed")
        }
}

func TestMsgInstantiateContract(t *testing.T) {
	msg := NewMsgInstantiateContract("user1", 1, "{}")
	if err := msg.ValidateBasic(); err != nil {
		t.Errorf("Valid msg failed: %v", err)
	}
}

func TestMsgExecuteContract(t *testing.T) {
	msg := NewMsgExecuteContract("user1", "contract1", "{}")
	if err := msg.ValidateBasic(); err != nil {
		t.Errorf("Valid msg failed: %v", err)
	}
}