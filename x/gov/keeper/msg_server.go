package keeper

import (
	"fmt"
	"lazarus/x/gov/types"
)

type MsgServer struct {
	keeper Keeper
}

func NewMsgServer(k Keeper) MsgServer {
	return MsgServer{keeper: k}
}

func (m MsgServer) SubmitProposal(msg types.MsgSubmitProposal) error {
	fmt.Printf("Proposal %s submitted by %s\n", msg.Title, msg.Proposer)
	return nil
}

func (m MsgServer) Vote(msg types.MsgVote) error {
	fmt.Printf("Vote %s cast by %s on %s\n", msg.Option, msg.Voter, msg.ProposalID)
	// Trigger auto execution threshold checks in a real scenario
	return nil
}
