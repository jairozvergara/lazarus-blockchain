package types

import (
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// MsgChallengeInference desafía una inferencia ejecutada por un validador argumentando fraude o discrepancia determinista
type MsgChallengeInference struct {
	Challenger     string    `json:"challenger"`
	Validator      string    `json:"validator"`
	ModelHash      string    `json:"model_hash"`
	ReportedOutput string    `json:"reported_output"` // Compromiso o resultado publicado por el validador
	ActualInput    string    `json:"actual_input"`    // Entrada canónica para recomputar determinísticamente
	SlashAmount    sdk.Coins `json:"slash_amount"`    // Monto de stake confiscado al validador si se prueba fraude
}

func NewMsgChallengeInference(
	challenger, validator, modelHash, reportedOutput, actualInput string,
	slashAmount sdk.Coins,
) *MsgChallengeInference {
	return &MsgChallengeInference{
		Challenger:     challenger,
		Validator:      validator,
		ModelHash:      modelHash,
		ReportedOutput: reportedOutput,
		ActualInput:    actualInput,
		SlashAmount:    slashAmount,
	}
}

func (msg *MsgChallengeInference) ValidateBasic() error {
	if msg.Challenger == "" {
		return errors.New("error: la dirección del desafiante no puede estar vacía")
	}
	if msg.Validator == "" {
		return errors.New("error: la dirección del validador acusado no puede estar vacía")
	}
	if msg.ModelHash == "" {
		return errors.New("error: el hash del modelo es obligatorio")
	}
	if msg.ReportedOutput == "" {
		return errors.New("error: el resultado reportado no puede estar vacío")
	}
	if msg.ActualInput == "" {
		return errors.New("error: los datos de entrada canónicos no pueden estar vacíos")
	}
	if !msg.SlashAmount.IsValid() || msg.SlashAmount.Empty() || msg.SlashAmount.IsAnyNegative() {
		return errors.New("error: el monto de slashing debe ser válido y positivo")
	}
	return nil
}

// ChallengeResult detalla la resolución criptográfica del reto de fraude
type ChallengeResult struct {
	FraudProven   bool      `json:"fraud_proven"`
	Validator     string    `json:"validator"`
	Challenger    string    `json:"challenger"`
	SlashedAmount sdk.Coins `json:"slashed_amount"`
	RewardAmount  sdk.Coins `json:"reward_amount"`
	Status        string    `json:"status"`
	Reason        string    `json:"reason"`
}
