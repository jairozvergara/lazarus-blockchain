package types

import "testing"

func TestMsgSubmitProposal(t *testing.T) {
	msg := MsgSubmitProposal{Proposer: "user1", Title: "Title", Content: "Content"}
	if msg.Proposer != "user1" {
		t.Fatal("Expected proposer user1")
	}
}

func TestMsgVote(t *testing.T) {
	msg := MsgVote{Voter: "user1", ProposalID: "1", Option: "Yes"}
	if msg.Option != "Yes" {
		t.Fatal("Expected option Yes")
	}
}
