package types

import (
	"errors"
	"github.com/cosmos/cosmos-sdk/types"
)

// MsgSend define la estructura de una transferencia de fondos
type MsgSend struct {
	FromAddress string       `json:"from_address"`
	ToAddress   string       `json:"to_address"`
	Amount      types.Coins  `json:"amount"`
}

// NewMsgSend constructor de transacciones nativas
func NewMsgSend(from, to string, amount types.Coins) *MsgSend {
	return &MsgSend{
		FromAddress: from,
		ToAddress:   to,
		Amount:      amount,
	}
}

// ValidateBasic aplica reglas sanitarias estrictas a la transacción en la Mempool
func (msg *MsgSend) ValidateBasic() error {
	if msg.FromAddress == "" {
		return errors.New("error: la dirección del remitente no puede estar vacía")
	}
	if msg.ToAddress == "" {
		return errors.New("error: la dirección del destinatario no puede estar vacía")
	}
	if !msg.Amount.IsValid() || msg.Amount.IsZero() {
		return errors.New("error: el monto de transferencia debe ser un valor positivo válido")
	}
	return nil
}
