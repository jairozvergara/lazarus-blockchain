package types

type MsgSubmitProposal struct {
	Proposer string `json:"proposer"`
	Title    string `json:"title"`
	Content  string `json:"content"`
}

type MsgVote struct {
	Voter      string `json:"voter"`
	ProposalID string `json:"proposal_id"`
	Option     string `json:"option"`
}
