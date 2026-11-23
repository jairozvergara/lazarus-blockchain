package keeper

import (
	"fmt"
	"lazarus/x/gov/types"
)

type MsgServer struct {
	keeper *Keeper
}

func NewMsgServer(k *Keeper) MsgServer {
	return MsgServer{keeper: k}
}

func (m MsgServer) SubmitProposal(msg types.MsgSubmitProposal) error {
	fmt.Printf("Proposal %s submitted by %s\n", msg.Title, msg.Proposer)
	// We could trigger it directly for demo purposes
	m.keeper.ExecuteProposal(msg.Title, 80, 20, 5) // Encola para el bloque 5 como ejemplo
	return nil
}

func (m MsgServer) Vote(msg types.MsgVote) error {
	fmt.Printf("Vote %s cast by %s on %s\n", msg.Option, msg.Voter, msg.ProposalID)
	return nil
}
