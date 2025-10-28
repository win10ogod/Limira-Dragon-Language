package commands

import (
	"context"
	"encoding/base64"
	"fmt"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/chacha20poly1305"

	"retroterm/desktop/internal/config"
	"retroterm/desktop/internal/keys"
	"retroterm/desktop/internal/logging"
	"retroterm/desktop/internal/p2p"
)

func newChatCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "chat",
		Short: "Interact with RetroTerm peers over libp2p",
	}

	cmd.AddCommand(newChatListenCommand())
	cmd.AddCommand(newChatSendCommand())

	return cmd
}

func newChatListenCommand() *cobra.Command {
	var passphrase string
	var sharedKey string
	var listenAddrs []string

	cmd := &cobra.Command{
		Use:   "listen",
		Short: "Start a RetroTerm chat listener",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			logger, err := logging.NewLogger(cfg.LogLevel)
			if err != nil {
				return err
			}
			defer logger.Sync() //nolint:errcheck

			manager := keys.NewManager(cfg.DataDir)
			profile, err := manager.Load(passphrase)
			if err != nil {
				return err
			}

			sharedBytes, err := decodeSharedKey(sharedKey)
			if err != nil {
				return err
			}

			ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			handler := func(sender peer.ID, message string) {
				fmt.Fprintf(cmd.OutOrStdout(), "[%s] %s\n", sender.String(), message)
			}

			svc, err := p2p.NewChatService(ctx, profile, listenAddrs, sharedBytes, logger, handler)
			if err != nil {
				return err
			}
			defer svc.Close()

			fmt.Fprintln(cmd.OutOrStdout(), "Listening for peers… Press Ctrl+C to exit.")
			for _, addr := range svc.Addresses() {
				fmt.Fprintf(cmd.OutOrStdout(), "%s/p2p/%s\n", addr.String(), svc.ID().String())
			}

			<-ctx.Done()
			return nil
		},
	}

	cmd.Flags().StringSliceVar(&listenAddrs, "listen", []string{"/ip4/0.0.0.0/tcp/0"}, "Multiaddresses to listen on")
	cmd.Flags().StringVarP(&passphrase, "passphrase", "p", "", "Passphrase protecting the local profile (required)")
	cmd.MarkFlagRequired("passphrase") //nolint:errcheck
	cmd.Flags().StringVar(&sharedKey, "shared-key", "", "Base64-encoded 32-byte shared secret (required)")
	cmd.MarkFlagRequired("shared-key") //nolint:errcheck

	return cmd
}

func newChatSendCommand() *cobra.Command {
	var passphrase string
	var sharedKey string
	var peerAddr string
	var receiver string
	var message string

	cmd := &cobra.Command{
		Use:   "send",
		Short: "Send an encrypted message to a peer",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			logger, err := logging.NewLogger(cfg.LogLevel)
			if err != nil {
				return err
			}
			defer logger.Sync() //nolint:errcheck

			manager := keys.NewManager(cfg.DataDir)
			profile, err := manager.Load(passphrase)
			if err != nil {
				return err
			}

			sharedBytes, err := decodeSharedKey(sharedKey)
			if err != nil {
				return err
			}

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			svc, err := p2p.NewChatService(ctx, profile, nil, sharedBytes, logger, nil)
			if err != nil {
				return err
			}
			defer svc.Close()

			if err := svc.Send(ctx, peerAddr, receiver, message); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Message delivered")
			return nil
		},
	}

	cmd.Flags().StringVarP(&passphrase, "passphrase", "p", "", "Passphrase protecting the local profile (required)")
	cmd.MarkFlagRequired("passphrase") //nolint:errcheck
	cmd.Flags().StringVar(&sharedKey, "shared-key", "", "Base64-encoded 32-byte shared secret (required)")
	cmd.MarkFlagRequired("shared-key") //nolint:errcheck
	cmd.Flags().StringVar(&peerAddr, "peer", "", "Destination peer multiaddress (required)")
	cmd.MarkFlagRequired("peer") //nolint:errcheck
	cmd.Flags().StringVar(&receiver, "receiver", "", "Receiver identifier encoded into the envelope")
	cmd.Flags().StringVarP(&message, "message", "m", "", "Message payload (required)")
	cmd.MarkFlagRequired("message") //nolint:errcheck

	return cmd
}

func decodeSharedKey(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, fmt.Errorf("shared key cannot be empty")
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, fmt.Errorf("decode shared key: %w", err)
	}
	if len(decoded) != chacha20poly1305.KeySize {
		return nil, fmt.Errorf("shared key must be %d bytes", chacha20poly1305.KeySize)
	}
	return decoded, nil
}
