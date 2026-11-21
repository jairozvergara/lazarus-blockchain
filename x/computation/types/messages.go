package types

import (
	"errors"
)

// MsgSubmitTask define la carga de trabajo de IA que requiere verificación
type MsgSubmitTask struct {
	Creator   string `json:"creator"`
	TaskID    string `json:"task_id"`
	ModelHash string `json:"model_hash"` // IPFS o Hash del modelo de IA (viejo o nuevo)
	InputData string `json:"input_data"` // Datos de entrada para la inferencia
}

func NewMsgSubmitTask(creator, taskID, modelHash, inputData string) *MsgSubmitTask {
	return &MsgSubmitTask{
		Creator:   creator,
		TaskID:    taskID,
		ModelHash: modelHash,
		InputData: inputData,
	}
}

func (msg *MsgSubmitTask) ValidateBasic() error {
	if msg.Creator == "" {
		return errors.New("error: el creador de la tarea no puede estar vacío")
	}
	if msg.TaskID == "" {
		return errors.New("error: el TaskID debe ser un identificador único válido")
	}
	if msg.ModelHash == "" {
		return errors.New("error: el hash del modelo de IA es obligatorio para el determinismo")
	}
	return nil
}

// MsgSubmitProof define el resultado matemático enviado por el hardware verificador
type MsgSubmitProof struct {
	Validator    string `json:"validator"`
	TaskID       string `json:"task_id"`
	ResultOutput string `json:"result_output"` // El output de la IA que debe coincidir con los demás
	HardwareType string `json:"hardware_type"` // Identificador (ej: "Legacy-x86", "Modern-AVX512")
}

func NewMsgSubmitProof(validator, taskID, resultOutput, hardwareType string) *MsgSubmitProof {
	return &MsgSubmitProof{
		Validator:    validator,
		TaskID:       taskID,
		ResultOutput: resultOutput,
		HardwareType: hardwareType,
	}
}

func (msg *MsgSubmitProof) ValidateBasic() error {
	if msg.Validator == "" {
		return errors.New("error: la dirección del validador procesador no puede estar vacía")
	}
	if msg.TaskID == "" {
		return errors.New("error: el TaskID asociado a la prueba no existe o está vacío")
	}
	if msg.ResultOutput == "" {
		return errors.New("error: el resultado del cómputo de IA no puede ser nulo")
	}
	return nil
}
