package types

import (
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// EncryptedModelAsset define un modelo de IA encriptado (.safetensors) bajo un esquema PHE (Paillier/CKKS).
type EncryptedModelAsset struct {
	ModelHash   string    `json:"model_hash"`   // Identificador único del modelo
	Creator     string    `json:"creator"`      // Dirección del creador
	CryptoScheme string   `json:"crypto_scheme"` // Esquema criptográfico utilizado (ej: "Paillier", "CKKS")
	Fee         sdk.Coins `json:"fee"`          // Tarifa en $LAZARUSD por uso del modelo
}

func NewEncryptedModelAsset(modelHash, creator, cryptoScheme string, fee sdk.Coins) *EncryptedModelAsset {
	return &EncryptedModelAsset{
		ModelHash:    modelHash,
		Creator:      creator,
		CryptoScheme: cryptoScheme,
		Fee:          fee,
	}
}

// ValidateBasic verifica la consistencia del asset.
func (asset *EncryptedModelAsset) ValidateBasic() error {
	if asset.ModelHash == "" {
		return errors.New("el hash del modelo no puede estar vacío")
	}
	if asset.Creator == "" {
		return errors.New("el creador del modelo no puede estar vacío")
	}
	if asset.CryptoScheme == "" {
		return errors.New("el esquema criptográfico no puede estar vacío")
	}
	if !asset.Fee.IsValid() || asset.Fee.Empty() || asset.Fee.IsAnyNegative() {
		return errors.New("la tarifa del modelo debe ser válida y no negativa")
	}
	return nil
}
