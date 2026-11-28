package types

import (
	"errors"
	"time"
)

type ProposalStatus string

const (
	ProposalStatusVotingPeriod ProposalStatus = "PROPOSAL_STATUS_VOTING_PERIOD"
	ProposalStatusPassed       ProposalStatus = "PROPOSAL_STATUS_PASSED"
	ProposalStatusExecuted     ProposalStatus = "PROPOSAL_STATUS_EXECUTED"
	ProposalStatusRejected     ProposalStatus = "PROPOSAL_STATUS_REJECTED"
)

type MsgSubmitProposal struct {
	Proposer string `json:"proposer"`
	Title    string `json:"title"`
	Content  string `json:"content"`
}

func (msg MsgSubmitProposal) ValidateBasic() error {
	if msg.Proposer == "" {
		return errors.New("el proponente no puede estar vacío")
	}
	if msg.Title == "" {
		return errors.New("el título no puede estar vacío")
	}
	return nil
}

type MsgSubmitParamProposal struct {
	Proposer        string `json:"proposer"`
	Title           string `json:"title"`
	Description     string `json:"description"`
	MinInferenceFee int64  `json:"min_inference_fee"`
	CreatorPct      int64  `json:"creator_pct"`
	ValidatorPct    int64  `json:"validator_pct"`
	TreasuryPct     int64  `json:"treasury_pct"`
	TargetHeight    int64  `json:"target_height"`
}

func (msg MsgSubmitParamProposal) ValidateBasic() error {
	if msg.Proposer == "" {
		return errors.New("el proponente no puede estar vacío")
	}
	if msg.Title == "" {
		return errors.New("el título no puede estar vacío")
	}
	if msg.MinInferenceFee < 0 {
		return errors.New("la tarifa mínima no puede ser negativa")
	}
	if msg.CreatorPct < 0 || msg.ValidatorPct < 0 || msg.TreasuryPct < 0 {
		return errors.New("los porcentajes de regalías no pueden ser negativos")
	}
	if msg.CreatorPct+msg.ValidatorPct+msg.TreasuryPct != 100 {
		return errors.New("la suma de los porcentajes de distribución de regalías debe ser exactamente 100")
	}
	return nil
}

type MsgVote struct {
	Voter      string `json:"voter"`
	ProposalID string `json:"proposal_id"`
	Option     string `json:"option"`
}

func (msg MsgVote) ValidateBasic() error {
	if msg.Voter == "" {
		return errors.New("la dirección del votante no puede estar vacía")
	}
	if msg.ProposalID == "" {
		return errors.New("el ID de la propuesta no puede estar vacío")
	}
	if msg.Option == "" {
		return errors.New("la opción de voto no puede estar vacía")
	}
	return nil
}

type Proposal struct {
	ID              string            `json:"id"`
	Title           string            `json:"title"`
	Description     string            `json:"description"`
	Proposer        string            `json:"proposer"`
	Type            string            `json:"type"` // "marketplace_params"
	MinInferenceFee int64             `json:"min_inference_fee"`
	CreatorPct      int64             `json:"creator_pct"`
	ValidatorPct    int64             `json:"validator_pct"`
	TreasuryPct     int64             `json:"treasury_pct"`
	TargetHeight    int64             `json:"target_height"`
	Status          ProposalStatus    `json:"status"`
	Votes           map[string]string `json:"votes"`
	YesVotes        int               `json:"yes_votes"`
	NoVotes         int               `json:"no_votes"`
	SubmittedAt     time.Time         `json:"submitted_at"`
	ExecutedAt      *time.Time        `json:"executed_at,omitempty"`
}
