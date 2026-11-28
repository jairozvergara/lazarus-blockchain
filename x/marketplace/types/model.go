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

// MarketplaceParams encapsula los parámetros gobernables del marketplace
type MarketplaceParams struct {
	MinInferenceFee int64 `json:"min_inference_fee"` // en ulaz (ej: 500)
	CreatorPct      int64 `json:"creator_pct"`       // ej: 85
	ValidatorPct    int64 `json:"validator_pct"`     // ej: 10
	TreasuryPct     int64 `json:"treasury_pct"`      // ej: 5
}

func DefaultMarketplaceParams() MarketplaceParams {
	return MarketplaceParams{
		MinInferenceFee: 500,
		CreatorPct:      85,
		ValidatorPct:    10,
		TreasuryPct:     5,
	}
}

func (p MarketplaceParams) ValidateBasic() error {
	if p.MinInferenceFee < 0 {
		return errors.New("la tarifa mínima de inferencia no puede ser negativa")
	}
	if p.CreatorPct < 0 || p.ValidatorPct < 0 || p.TreasuryPct < 0 {
		return errors.New("los porcentajes de regalías no pueden ser negativos")
	}
	if p.CreatorPct+p.ValidatorPct+p.TreasuryPct != 100 {
		return errors.New("la suma de los porcentajes de regalías debe ser exactamente 100")
	}
	return nil
}
