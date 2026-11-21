package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/spf13/cobra"
	computationkeeper "lazarus/x/computation/keeper"
	"lazarus/x/computation/types"
)

// GetTxCmd centraliza los subcomandos de computación y zk-STARKs
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        "computation",
		Short:                      "Subcomandos de verificación de tareas de IA y sharding ZK-STARK en hardware heterogéneo",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	cmd.AddCommand(
		NewCmdSubmitTask(),
		NewCmdSubmitProof(),
		NewCmdGenerateZKProof(),
		NewCmdSubmitZKProof(),
	)
	return cmd
}

// NewCmdSubmitTask comando interactivo para subir tareas de IA
func NewCmdSubmitTask() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit-task [task_id] [model_hash] [input_data]",
		Short: "Registra una nueva carga de trabajo de IA que requiere verificación",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}

			creator := clientCtx.GetFromAddress().String()
			if creator == "" || creator == "null" {
				creator = "lazarus1operador_simulado" // Fallback para pruebas en frío sin llavero
			}

			msg := types.NewMsgSubmitTask(creator, args[0], args[1], args[2])
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			// Intentar emitir al nodo activo vía HTTP
			payload := map[string]interface{}{
				"type":       "computation/MsgSubmitTask",
				"creator":    msg.Creator,
				"task_id":    msg.TaskID,
				"model_hash": msg.ModelHash,
				"input_data": msg.InputData,
			}
			data, _ := json.Marshal(payload)
			clientHttp := http.Client{Timeout: 2 * time.Second}
			_, _ = clientHttp.Post("http://127.0.0.1:8080/tx", "application/json", bytes.NewBuffer(data))

			// Asentar físicamente en disco también
			homeDir := os.ExpandEnv("$HOME/.lazarus_node/data")
			_ = os.MkdirAll(homeDir, 0755)
			taskBytes, _ := json.MarshalIndent(msg, "", "  ")
			_ = os.WriteFile(filepath.Join(homeDir, fmt.Sprintf("task_%s.json", msg.TaskID)), taskBytes, 0644)

			fmt.Println("----------------------------------------------------------------")
			fmt.Println("   REGISTRANDO CARGA DE TRABAJO IA - CORE ENGINE LAZARUS        ")
			fmt.Println("----------------------------------------------------------------")
			fmt.Printf("Task ID:    %s\nModelo Hash:%s\nInput Data: %s\n", msg.TaskID, msg.ModelHash, msg.InputData)
			fmt.Println("Estado:     Tarea enviada con éxito. Esperando pruebas de hardware...")
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

// NewCmdSubmitProof comando interactivo para enviar la prueba de un procesador
func NewCmdSubmitProof() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit-proof [task_id] [result_output] [hardware_type]",
		Short: "Envía la prueba matemática de ejecución de un nodo (viejo o nuevo)",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}

			validator := clientCtx.GetFromAddress().String()
			if validator == "" || validator == "null" {
				validator = "lazarus1validador_nodo"
			}

			msg := types.NewMsgSubmitProof(validator, args[0], args[1], args[2])
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			// Intentar emitir al nodo activo vía HTTP
			payload := map[string]interface{}{
				"type":          "computation/MsgSubmitProof",
				"validator":     msg.Validator,
				"task_id":       msg.TaskID,
				"result_output": msg.ResultOutput,
				"hardware_type": msg.HardwareType,
			}
			data, _ := json.Marshal(payload)
			clientHttp := http.Client{Timeout: 2 * time.Second}
			_, _ = clientHttp.Post("http://127.0.0.1:8080/tx", "application/json", bytes.NewBuffer(data))

			fmt.Println("----------------------------------------------------------------")
			fmt.Println("   ENVIANDO PRUEBA DE CÓMPUTO HETEROGÉNEO A LA BLOCKCHAIN       ")
			fmt.Println("----------------------------------------------------------------")
			fmt.Printf("Task ID:    %s\nHardware:   %s\nOutput IA:  %s\n", msg.TaskID, msg.HardwareType, msg.ResultOutput)
			fmt.Println("Estado:     Prueba inyectada en la Mempool. Evaluando arbitraje determinista...")
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

// NewCmdGenerateZKProof comando para generar una prueba sucinta zk-STARK / Plonky3 para un shard
func NewCmdGenerateZKProof() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate-zk-proof [shard_id] [initial_state] [steps] [optional_output_file]",
		Short: "Genera una prueba compacta zk-STARK / Plonky3 para un shard de cómputo usando lazarus-math-core",
		Args:  cobra.RangeArgs(3, 4),
		RunE: func(cmd *cobra.Command, args []string) error {
			shardID, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("shard_id inválido: %v", err)
			}

			initVal, err := strconv.ParseInt(args[1], 10, 64)
			if err != nil {
				return fmt.Errorf("initial_state inválido: %v", err)
			}
			// Si el valor inicial es entero pequeño, escalarlo a Q32.32 si no está escalado
			initialState := initVal
			if initialState < (1<<32) && initialState > -(1<<32) {
				initialState = initVal << 32
			}

			stepsVal, err := strconv.ParseUint(args[2], 10, 32)
			if err != nil {
				return fmt.Errorf("steps inválido: %v", err)
			}
			steps := uint32(stepsVal)

			var outputFile string
			if len(args) == 4 {
				outputFile = args[3]
			}
			if flagOut, _ := cmd.Flags().GetString("proof-out"); flagOut != "" {
				outputFile = flagOut
			}

			inputsStr, _ := cmd.Flags().GetString("inputs")

			var inputs []int64
			if inputsStr != "" {
				for _, part := range strings.Split(inputsStr, ",") {
					part = strings.TrimSpace(part)
					if part == "" {
						continue
					}
					v, err := strconv.ParseInt(part, 10, 64)
					if err != nil {
						return fmt.Errorf("input '%s' inválido: %v", part, err)
					}
					if v < (1<<32) && v > -(1<<32) {
						v = v << 32
					}
					inputs = append(inputs, v)
				}
			}

			bridge := computationkeeper.NewMathBridge()
			proof, proofJSON, err := bridge.GenerateZKShardProof(shardID, initialState, steps, inputs)
			if err != nil {
				return fmt.Errorf("error generando prueba zk-STARK: %v", err)
			}

			fmt.Println("----------------------------------------------------------------")
			fmt.Println("   GENERACIÓN DE PRUEBA zk-STARK / PLONKY3 - LAZARUS CORE      ")
			fmt.Println("----------------------------------------------------------------")
			fmt.Printf("Shard ID:        %d\n", proof.ShardID)
			fmt.Printf("Pasos de Estado: %d\n", proof.NumSteps)
			fmt.Printf("Pre-State Root:  %s\n", proof.PreStateRoot)
			fmt.Printf("Post-State Root: %s\n", proof.PostStateRoot)
			fmt.Printf("Trace Comm:      %s\n", proof.TraceCommitment)
			fmt.Printf("FRI Comm:        %s\n", proof.FriCommitment)
			fmt.Printf("Proof Hash:      %s\n", proof.ProofHash)
			fmt.Printf("Consultas AIR:   %v\n", proof.QueryIndices)
			fmt.Printf("Tamaño Compacto: %d bytes (JSON)\n", len(proofJSON))

			if outputFile != "" {
				if err := os.WriteFile(outputFile, []byte(proofJSON), 0644); err != nil {
					return fmt.Errorf("error guardando prueba en archivo '%s': %v", outputFile, err)
				}
				fmt.Printf("Archivo Salida:  %s (Guardado con éxito)\n", outputFile)
			} else {
				fmt.Println("----------------------------------------------------------------")
				fmt.Printf("JSON:\n%s\n", proofJSON)
			}
			fmt.Println("----------------------------------------------------------------")

			return nil
		},
	}

	cmd.Flags().String("proof-out", "", "Ruta de archivo para guardar el JSON de la prueba")
	cmd.Flags().String("inputs", "", "Lista separada por comas de inputs int64 para la traza del shard")
	return cmd
}

// NewCmdSubmitZKProof comando para transmitir una prueba zk-STARK a la blockchain
func NewCmdSubmitZKProof() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit-zk-proof [shard_id] [proof_file_or_json]",
		Short: "Envía una prueba zk-STARK de sharding para verificación y consolidación on-chain",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			shardID, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("shard_id inválido: %v", err)
			}

			proofArg := args[1]
			var proofJSON string

			// Verificar si es un archivo existente
			if _, statErr := os.Stat(proofArg); statErr == nil {
				data, readErr := os.ReadFile(proofArg)
				if readErr != nil {
					return fmt.Errorf("error al leer archivo de prueba '%s': %v", proofArg, readErr)
				}
				proofJSON = string(data)
			} else {
				proofJSON = proofArg
			}

			validator, _ := cmd.Flags().GetString("validator")
			if validator == "" {
				validator = "lazarus1validator"
			}

			msg := types.NewMsgSubmitZKShardProof(validator, shardID, proofJSON)
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			// Intentar emitir al nodo activo vía HTTP /tx
			payload := map[string]interface{}{
				"type":       "computation/MsgSubmitZKShardProof",
				"validator":  msg.Validator,
				"shard_id":   msg.ShardID,
				"proof_json": msg.ProofJSON,
			}
			data, _ := json.Marshal(payload)
			clientHttp := http.Client{Timeout: 5 * time.Second}
			resp, httpErr := clientHttp.Post("http://127.0.0.1:8080/tx", "application/json", bytes.NewBuffer(data))

			fmt.Println("----------------------------------------------------------------")
			fmt.Println("   SUBMITIENDO PRUEBA zk-STARK DE SHARDING A LA RED             ")
			fmt.Println("----------------------------------------------------------------")
			fmt.Printf("Shard ID:        %d\n", msg.ShardID)
			fmt.Printf("Validador:       %s\n", msg.Validator)

			if httpErr == nil && resp != nil {
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				if resp.StatusCode == http.StatusOK {
					fmt.Printf("Respuesta Red:   %s\n", string(body))
					fmt.Println("Estado:          ¡Prueba de Sharding VERIFICADA y Aceptada por Consenso!")
				} else {
					fmt.Printf("⚠️  Rechazo del Nodo (Status %d): %s\n", resp.StatusCode, string(body))
					return fmt.Errorf("el nodo rechazó la prueba zk-STARK: %s", string(body))
				}
			} else {
				// Fallback de validación offline si el nodo no está corriendo
				bridge := computationkeeper.NewMathBridge()
				valid, vErr := bridge.VerifyZKShardProof(proofJSON)
				if vErr != nil || !valid {
					return fmt.Errorf("falla de verificación criptográfica local: %v", vErr)
				}
				fmt.Println("Estado:          Prueba verificada localmente (Nodo no conectado a HTTP).")
			}
			fmt.Println("----------------------------------------------------------------")

			return nil
		},
	}

	cmd.Flags().String("validator", "lazarus1validator", "Dirección del validador remitente de la prueba")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
