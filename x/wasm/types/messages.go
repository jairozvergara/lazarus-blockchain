package types

import (
	"errors"
)

type MsgStoreCode struct {
        Creator       string `json:"creator"`
        WASMByteCode  string `json:"wasm_byte_code"`
        ExpectedHash  string `json:"expected_hash"`
}

func NewMsgStoreCode(creator, byteCode, expectedHash string) *MsgStoreCode {
        return &MsgStoreCode{Creator: creator, WASMByteCode: byteCode, ExpectedHash: expectedHash}
}

func (msg *MsgStoreCode) ValidateBasic() error {
        if msg.Creator == "" || msg.WASMByteCode == "" || msg.ExpectedHash == "" {
                return errors.New("invalid request")
        }
        return nil
}

type MsgInstantiateContract struct {
	Creator string `json:"creator"`
	CodeID  uint64 `json:"code_id"`
	InitMsg string `json:"init_msg"`
}

func NewMsgInstantiateContract(creator string, codeID uint64, initMsg string) *MsgInstantiateContract {
	return &MsgInstantiateContract{Creator: creator, CodeID: codeID, InitMsg: initMsg}
}

func (msg *MsgInstantiateContract) ValidateBasic() error {
	if msg.Creator == "" || msg.CodeID == 0 {
		return errors.New("invalid request")
	}
	return nil
}

type MsgExecuteContract struct {
	Creator    string `json:"creator"`
	ContractID string `json:"contract_id"`
	ExecMsg    string `json:"exec_msg"`
}

func NewMsgExecuteContract(creator, contractID, execMsg string) *MsgExecuteContract {
	return &MsgExecuteContract{Creator: creator, ContractID: contractID, ExecMsg: execMsg}
}

func (msg *MsgExecuteContract) ValidateBasic() error {
	if msg.Creator == "" || msg.ContractID == "" {
		return errors.New("invalid request")
	}
	return nil
}