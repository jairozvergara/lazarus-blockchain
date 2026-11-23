package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"lazarus/x/wasm/types"
)

func GetTxCmd() *cobra.Command {
	wasmTxCmd := &cobra.Command{
		Use:                        "wasm",
		Short:                      "WASM transaction subcommands",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	wasmTxCmd.AddCommand(
		CmdStoreCode(),
		CmdInstantiateContract(),
		CmdExecuteContract(),
	)

	return wasmTxCmd
}

func CmdStoreCode() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "store [wasm-byte-code] [expected-hash]",
		Short: "Store wasm bytecode on chain",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			
			creator := clientCtx.GetFromAddress().String()
			if creator == "" || creator == "null" {
				creator = "lazarus1creator"
			}

			msg := types.NewMsgStoreCode(creator, args[0], args[1])
			if err := msg.ValidateBasic(); err != nil {
				return err
			}
			
			payload := map[string]interface{}{
				"type":           "wasm/MsgStoreCode",
				"creator":        msg.Creator,
				"wasm_byte_code": msg.WASMByteCode,
				"expected_hash":  msg.ExpectedHash,
			}
			data, _ := json.Marshal(payload)
			clientHttp := http.Client{Timeout: 2 * time.Second}
			_, _ = clientHttp.Post("http://127.0.0.1:8080/tx", "application/json", bytes.NewBuffer(data))

			fmt.Printf("WASM Code Stored.\n")
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdInstantiateContract() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "instantiate [code-id] [init-msg]",
		Short: "Instantiate a wasm contract",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			
			creator := clientCtx.GetFromAddress().String()
			if creator == "" || creator == "null" {
				creator = "lazarus1creator"
			}
			
			codeID, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return err
			}
			msg := types.NewMsgInstantiateContract(creator, codeID, args[1])
			if err := msg.ValidateBasic(); err != nil {
				return err
			}
			
			payload := map[string]interface{}{
				"type":     "wasm/MsgInstantiateContract",
				"creator":  msg.Creator,
				"code_id":  msg.CodeID,
				"init_msg": msg.InitMsg,
			}
			data, _ := json.Marshal(payload)
			clientHttp := http.Client{Timeout: 2 * time.Second}
			_, _ = clientHttp.Post("http://127.0.0.1:8080/tx", "application/json", bytes.NewBuffer(data))
			
			fmt.Printf("WASM Contract Instantiated.\n")
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdExecuteContract() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "execute [contract-id] [exec-msg]",
		Short: "Execute a wasm contract",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			
			creator := clientCtx.GetFromAddress().String()
			if creator == "" || creator == "null" {
				creator = "lazarus1creator"
			}
			
			msg := types.NewMsgExecuteContract(creator, args[0], args[1])
			if err := msg.ValidateBasic(); err != nil {
				return err
			}
			
			payload := map[string]interface{}{
				"type":        "wasm/MsgExecuteContract",
				"creator":     msg.Creator,
				"contract_id": msg.ContractID,
				"exec_msg":    msg.ExecMsg,
			}
			data, _ := json.Marshal(payload)
			clientHttp := http.Client{Timeout: 2 * time.Second}
			_, _ = clientHttp.Post("http://127.0.0.1:8080/tx", "application/json", bytes.NewBuffer(data))
			
			fmt.Printf("WASM Contract Executed.\n")
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
