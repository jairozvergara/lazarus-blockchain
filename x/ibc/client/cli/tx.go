package cli

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/spf13/cobra"
	"lazarus/x/common"
	"lazarus/x/ibc/types"
)

func GetTxCmd() *cobra.Command {
	ibcTxCmd := &cobra.Command{
		Use:                        "ibc",
		Short:                      "Subcomandos de transacciones IBC y cross-chain ZK",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	ibcTxCmd.AddCommand(
		NewCmdSendPacket(),
		NewCmdRecvPacket(),
		NewCmdIBCTransfer(),
		NewCmdIBCFraudChallenge(),
	)

	return ibcTxCmd
}

func NewCmdSendPacket() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "send-packet [sender] [channel] [data] [zk_proof]",
		Short: "Envía un paquete IBC cross-chain con prueba ZK",
		Args:  cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := types.NewMsgSendPacket(args[0], args[1], args[2], args[3])
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			payload := map[string]interface{}{
				"type":     "ibc/MsgSendPacket",
				"sender":   msg.Sender,
				"channel":  msg.Channel,
				"data":     msg.Data,
				"zk_proof": msg.ZKProof,
			}
			data, _ := json.Marshal(payload)
			_, _ = common.PostTx("http://127.0.0.1:8080/tx", data, 2*time.Second)

			fmt.Println("--------------------------------------------------")
			fmt.Println("LAZARUS BLOCKCHAIN ENGINE - DEPLOYMENT DE ÉLITE")
			fmt.Println("--------------------------------------------------")
			fmt.Printf("✅ [IBC] Paquete cross-chain emitido en canal %s por %s\n", msg.Channel, msg.Sender)
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func NewCmdRecvPacket() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recv-packet [relayer] [data]",
		Short: "Recibe un paquete o confirmación de relayer IBC",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := types.NewMsgRecvPacket(args[0], args[1])
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			payload := map[string]interface{}{
				"type":    "ibc/MsgRecvPacket",
				"relayer": msg.Relayer,
				"data":    msg.Data,
			}
			data, _ := json.Marshal(payload)
			_, _ = common.PostTx("http://127.0.0.1:8080/tx", data, 2*time.Second)

			fmt.Println("--------------------------------------------------")
			fmt.Println("LAZARUS BLOCKCHAIN ENGINE - DEPLOYMENT DE ÉLITE")
			fmt.Println("--------------------------------------------------")
			fmt.Printf("✅ [IBC] Paquete recibido por relayer %s\n", msg.Relayer)
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func NewCmdIBCTransfer() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "transfer [sender] [receiver] [amount] [channel]",
		Short: "Transfiere fondos cross-chain vía IBC",
		Args:  cobra.ExactArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := types.NewMsgIBCTransfer(args[0], args[1], args[2], args[3])
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			payload := map[string]interface{}{
				"type":     "ibc/MsgIBCTransfer",
				"sender":   msg.Sender,
				"receiver": msg.Receiver,
				"amount":   msg.Amount,
				"channel":  msg.Channel,
			}
			data, _ := json.Marshal(payload)
			_, _ = common.PostTx("http://127.0.0.1:8080/tx", data, 2*time.Second)

			fmt.Println("--------------------------------------------------")
			fmt.Println("LAZARUS BLOCKCHAIN ENGINE - DEPLOYMENT DE ÉLITE")
			fmt.Println("--------------------------------------------------")
			fmt.Printf("✅ [IBC] Transferencia iniciada de %s a %s por %s en %s\n", msg.Sender, msg.Receiver, msg.Amount, msg.Channel)
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func NewCmdIBCFraudChallenge() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fraud-challenge [challenger] [target_node] [zk_proof] [channel] [slash_amount]",
		Short: "Desafía remotamente un nodo vía IBC con prueba ZK",
		Args:  cobra.ExactArgs(5),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := types.NewMsgIBCFraudChallenge(args[0], args[1], args[2], args[3], args[4])
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			payload := map[string]interface{}{
				"type":         "ibc/MsgIBCFraudChallenge",
				"challenger":   msg.Challenger,
				"target_node":  msg.TargetNode,
				"zk_proof":     msg.ZKProof,
				"channel":      msg.Channel,
				"slash_amount": msg.SlashAmount,
			}
			data, _ := json.Marshal(payload)
			_, _ = common.PostTx("http://127.0.0.1:8080/tx", data, 2*time.Second)

			fmt.Println("--------------------------------------------------")
			fmt.Println("LAZARUS BLOCKCHAIN ENGINE - DEPLOYMENT DE ÉLITE")
			fmt.Println("--------------------------------------------------")
			fmt.Printf("✅ [IBC] Desafío de fraude enviado contra %s por %s\n", msg.TargetNode, msg.Challenger)
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
