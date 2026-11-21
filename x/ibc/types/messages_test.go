package types

import "testing"

func TestMsgSendPacket(t *testing.T) {
	msg := MsgSendPacket{Sender: "user1", Channel: "channel-0"}
	if msg.Sender != "user1" {
		t.Fatal("Expected sender user1")
	}
}
