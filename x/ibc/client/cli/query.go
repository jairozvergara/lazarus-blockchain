package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/spf13/cobra"
	"lazarus/x/ibc/types"
)

func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        "ibc",
		Short:                      "Comandos de consulta de interoperabilidad IBC y federación multi-cluster",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	cmd.AddCommand(
		CmdGetChannels(),
		CmdGetPackets(),
		CmdGetPacket(),
	)

	return cmd
}

func CmdGetChannels() *cobra.Command {
	return &cobra.Command{
		Use:   "channels",
		Short: "Lista los canales IBC configurados y su estado (ICS-20 / transfer)",
		RunE: func(cmd *cobra.Command, args []string) error {
			httpClient := http.Client{Timeout: 3 * time.Second}
			resp, err := httpClient.Get("http://127.0.0.1:8080/ibc/channels")
			if err != nil {
				return fmt.Errorf("error al conectar con el nodo: %v", err)
			}
			defer resp.Body.Close()

			var channels []*types.IBCChannel
			if err := json.NewDecoder(resp.Body).Decode(&channels); err != nil {
				return fmt.Errorf("error al deserializar respuesta: %v", err)
			}

			fmt.Println("----------------------------------------------------------------")
			fmt.Println("🌐 CANALES IBC Y FEDERACIÓN MULTI-CLUSTER LAZARUS")
			fmt.Println("----------------------------------------------------------------")
			for _, ch := range channels {
				fmt.Printf("Canal:             %s (Puerto: %s)\n", ch.ChannelID, ch.PortID)
				fmt.Printf("Contraparte:       %s (Canal: %s, Puerto: %s)\n",
					ch.CounterpartyChainID, ch.CounterpartyChannelID, ch.CounterpartyPortID)
				fmt.Printf("Estado:            %s | Orden: %s | Versión: %s\n", ch.State, ch.Order, ch.Version)
				fmt.Println("----------------------------------------------------------------")
			}
			return nil
		},
	}
}

func CmdGetPackets() *cobra.Command {
	return &cobra.Command{
		Use:   "packets",
		Short: "Lista los paquetes de transferencia y estado emitidos por IBC",
		RunE: func(cmd *cobra.Command, args []string) error {
			httpClient := http.Client{Timeout: 3 * time.Second}
			resp, err := httpClient.Get("http://127.0.0.1:8080/ibc/packets")
			if err != nil {
				return fmt.Errorf("error al conectar con el nodo: %v", err)
			}
			defer resp.Body.Close()

			var packets []*types.IBCPacket
			if err := json.NewDecoder(resp.Body).Decode(&packets); err != nil {
				return fmt.Errorf("error al deserializar respuesta: %v", err)
			}

			fmt.Println("----------------------------------------------------------------")
			fmt.Println("📦 PAQUETES IBC TRANSMITIDOS / RECIBIDOS")
			fmt.Println("----------------------------------------------------------------")
			if len(packets) == 0 {
				fmt.Println("No hay paquetes registrados.")
				return nil
			}
			for _, p := range packets {
				fmt.Printf("[Seq #%d] %s -> %s | Estado: %s\n",
					p.Sequence, p.SourceChannel, p.DestinationChannel, p.Status)
				fmt.Printf("   ├── Compromiso Merkle: 0x%s\n", p.Commitment)
				fmt.Printf("   ├── Datos:             %s\n", p.Data)
				if p.Acknowledgement != "" {
					fmt.Printf("   └── ACK:               %s\n", p.Acknowledgement)
				}
			}
			fmt.Println("----------------------------------------------------------------")
			return nil
		},
	}
}

func CmdGetPacket() *cobra.Command {
	return &cobra.Command{
		Use:   "packet [channel] [sequence]",
		Short: "Consulta un paquete IBC específico y su compromiso criptográfico",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			channel := args[0]
			seq := args[1]
			httpClient := http.Client{Timeout: 3 * time.Second}
			url := fmt.Sprintf("http://127.0.0.1:8080/ibc/packet?channel=%s&sequence=%s", channel, seq)
			resp, err := httpClient.Get(url)
			if err != nil {
				return fmt.Errorf("error al conectar con el nodo: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				return fmt.Errorf("error de consulta (%d): %s", resp.StatusCode, string(body))
			}

			var pkt types.IBCPacket
			if err := json.NewDecoder(resp.Body).Decode(&pkt); err != nil {
				return fmt.Errorf("error al deserializar paquete: %v", err)
			}

			fmt.Println("----------------------------------------------------------------")
			fmt.Println("📦 DETALLE DE PAQUETE IBC")
			fmt.Println("----------------------------------------------------------------")
			fmt.Printf("Secuencia:         %d\n", pkt.Sequence)
			fmt.Printf("Ruta:              %s:%s -> %s:%s\n",
				pkt.SourcePort, pkt.SourceChannel, pkt.DestinationPort, pkt.DestinationChannel)
			fmt.Printf("Estado:            %s\n", pkt.Status)
			fmt.Printf("Compromiso Merkle: 0x%s\n", pkt.Commitment)
			fmt.Printf("Datos ICS-20:      %s\n", pkt.Data)
			fmt.Printf("Acknowledgement:   %s\n", pkt.Acknowledgement)
			fmt.Println("----------------------------------------------------------------")
			return nil
		},
	}
}
