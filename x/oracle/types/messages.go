package types

import (
	"errors"
	"fmt"
	"strconv"
)

// MsgSubmitFeedData envía una métrica u observación para un feed de oráculo
type MsgSubmitFeedData struct {
	FeedID    string `json:"feed_id"`
	Validator string `json:"validator"`
	Value     int64  `json:"value"` // Q32.32
	Source    string `json:"source"`
}

func NewMsgSubmitFeedData(feedID, validator string, value int64, source string) *MsgSubmitFeedData {
	return &MsgSubmitFeedData{
		FeedID:    feedID,
		Validator: validator,
		Value:     value,
		Source:    source,
	}
}

func (msg *MsgSubmitFeedData) ValidateBasic() error {
	if msg.FeedID == "" {
		return errors.New("el feed_id no puede estar vacío")
	}
	if msg.Validator == "" {
		return errors.New("la dirección del validador no puede estar vacía")
	}
	if msg.Source == "" {
		return errors.New("la fuente del dato no puede estar vacía")
	}
	return nil
}

// MsgRegisterFeed registra un nuevo feed de oráculo determinista
type MsgRegisterFeed struct {
	FeedID      string `json:"feed_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	DataType    string `json:"data_type"`
	Creator     string `json:"creator"`
}

func NewMsgRegisterFeed(feedID, name, description, dataType, creator string) *MsgRegisterFeed {
	return &MsgRegisterFeed{
		FeedID:      feedID,
		Name:        name,
		Description: description,
		DataType:    dataType,
		Creator:     creator,
	}
}

func (msg *MsgRegisterFeed) ValidateBasic() error {
	if msg.FeedID == "" {
		return errors.New("el feed_id es obligatorio")
	}
	if msg.Name == "" {
		return errors.New("el nombre del feed es obligatorio")
	}
	if msg.Creator == "" {
		return errors.New("el creador es obligatorio")
	}
	return nil
}

// ParseValueToQ32 interpreta una cadena de texto (entero o decimal) y la convierte a Q32.32
func ParseValueToQ32(valStr string) (int64, error) {
	// Primero intentamos parsear como float64 para convertir a Q32.32
	fl, err := strconv.ParseFloat(valStr, 64)
	if err != nil {
		return 0, fmt.Errorf("valor no numérico: %s", valStr)
	}
	return FloatToQ32(fl), nil
}
