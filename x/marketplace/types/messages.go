package types

import (
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// MsgRegisterEncryptedModel registra un nuevo modelo PHE en el marketplace.
type MsgRegisterEncryptedModel struct {
	Creator      string    `json:"creator"`
	ModelHash    string    `json:"model_hash"`
	CryptoScheme string    `json:"crypto_scheme"`
	Fee          sdk.Coins `json:"fee"`
}

func NewMsgRegisterEncryptedModel(creator, modelHash, cryptoScheme string, fee sdk.Coins) *MsgRegisterEncryptedModel {
	return &MsgRegisterEncryptedModel{
		Creator:      creator,
		ModelHash:    modelHash,
		CryptoScheme: cryptoScheme,
		Fee:          fee,
	}
}

func (msg *MsgRegisterEncryptedModel) ValidateBasic() error {
        if msg.Creator == "" {
                return errors.New("error: el creador no puede estar vacío")
        }
        if len(msg.ModelHash) != 64 {
                return errors.New("supply chain guard: el hash del modelo debe ser SHA-256 de 64 caracteres")
        }
        if msg.CryptoScheme == "" {
                return errors.New("error: el esquema criptográfico es obligatorio")
        }
        if !msg.Fee.IsValid() || msg.Fee.Empty() || msg.Fee.IsAnyNegative() {
                return errors.New("error: la tarifa debe ser válida y positiva")
        }
        return nil
}

// MsgExecuteHomomorphicInference solicita ejecutar una inferencia sobre un modelo PHE.
type MsgExecuteHomomorphicInference struct {
	Sender    string `json:"sender"`
	ModelHash string `json:"model_hash"`
	InputData string `json:"input_data"`
	Validator string `json:"validator"` // Nodo validador que ejecuta la tarea
}

func NewMsgExecuteHomomorphicInference(sender, modelHash, inputData, validator string) *MsgExecuteHomomorphicInference {
	return &MsgExecuteHomomorphicInference{
		Sender:    sender,
		ModelHash: modelHash,
		InputData: inputData,
		Validator: validator,
	}
}

func (msg *MsgExecuteHomomorphicInference) ValidateBasic() error {
	if msg.Sender == "" {
		return errors.New("error: el remitente no puede estar vacío")
	}
	if msg.ModelHash == "" {
		return errors.New("error: el hash del modelo es obligatorio")
	}
	if msg.InputData == "" {
		return errors.New("error: los datos de entrada son obligatorios")
	}
	if msg.Validator == "" {
		return errors.New("error: el validador no puede estar vacío")
	}
	return nil
}
