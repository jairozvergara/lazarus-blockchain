package keeper

import (
	"encoding/json"
	"lazarus/x/gov/types"
)

type MsgServer struct {
	keeper *Keeper
}

func NewMsgServer(k *Keeper) MsgServer {
	return MsgServer{keeper: k}
}

func (m MsgServer) SubmitParamProposal(msg types.MsgSubmitParamProposal) (*types.Proposal, error) {
	return m.keeper.SubmitParamProposal(msg)
}

func (m MsgServer) SubmitProposal(msg types.MsgSubmitProposal) error {
	// Intentar parsear el contenido como JSON de parámetros si aplica
	var paramContent struct {
		MinInferenceFee int64 `json:"min_inference_fee"`
		CreatorPct      int64 `json:"creator_pct"`
		ValidatorPct    int64 `json:"validator_pct"`
		TreasuryPct     int64 `json:"treasury_pct"`
		TargetHeight    int64 `json:"target_height"`
	}
	if err := json.Unmarshal([]byte(msg.Content), &paramContent); err == nil && paramContent.CreatorPct > 0 {
		_, err := m.keeper.SubmitParamProposal(types.MsgSubmitParamProposal{
			Proposer:        msg.Proposer,
			Title:           msg.Title,
			Description:     msg.Content,
			MinInferenceFee: paramContent.MinInferenceFee,
			CreatorPct:      paramContent.CreatorPct,
			ValidatorPct:    paramContent.ValidatorPct,
			TreasuryPct:     paramContent.TreasuryPct,
			TargetHeight:    paramContent.TargetHeight,
		})
		return err
	}

	// Por defecto, registrar como propuesta de parámetros con valores estándar si no se especificaron
	_, err := m.keeper.SubmitParamProposal(types.MsgSubmitParamProposal{
		Proposer:        msg.Proposer,
		Title:           msg.Title,
		Description:     msg.Content,
		MinInferenceFee: 500,
		CreatorPct:      80,
		ValidatorPct:    15,
		TreasuryPct:     5,
		TargetHeight:    0,
	})
	return err
}

func (m MsgServer) Vote(msg types.MsgVote) (*types.Proposal, error) {
	return m.keeper.Vote(msg)
}
