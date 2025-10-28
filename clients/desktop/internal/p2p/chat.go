package p2p

import (
	"bufio"
	"context"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
	"go.uber.org/zap"
	"golang.org/x/crypto/chacha20poly1305"
	"google.golang.org/protobuf/proto"

	"retroterm/desktop/internal/keys"
	retroproto "retroterm/proto/retrotermproto"
)

const envelopeProtocol = "/retroterm/envelope/1.0.0"

// MessageHandler is invoked when an encrypted envelope is received.
type MessageHandler func(sender peer.ID, message string)

// ChatService encapsulates a libp2p host configured for RetroTerm envelopes.
type ChatService struct {
	host      host.Host
	logger    *zap.Logger
	aead      cipher.AEAD
	handler   MessageHandler
	publicKey []byte
}

// NewChatService creates a libp2p host using the identity contained in the profile.
func NewChatService(ctx context.Context, profile *keys.Profile, listenAddrs []string, sharedKey []byte, logger *zap.Logger, handler MessageHandler) (*ChatService, error) {
	if len(sharedKey) != chacha20poly1305.KeySize {
		return nil, fmt.Errorf("shared key must be %d bytes", chacha20poly1305.KeySize)
	}

	opts := []libp2p.Option{libp2p.Identity(profile.IdentityKey)}
	if len(listenAddrs) > 0 {
		opts = append(opts, libp2p.ListenAddrStrings(listenAddrs...))
	}

	h, err := libp2p.New(opts...)
	if err != nil {
		return nil, err
	}

	aead, err := chacha20poly1305.NewX(sharedKey)
	if err != nil {
		h.Close()
		return nil, err
	}

	svc := &ChatService{
		host:      h,
		logger:    logger,
		aead:      aead,
		handler:   handler,
		publicKey: profile.PublicSecp,
	}

	h.SetStreamHandler(envelopeProtocol, svc.handleStream)
	return svc, nil
}

// Addresses returns the multiaddresses that the host is currently listening on.
func (s *ChatService) Addresses() []multiaddr.Multiaddr {
	return s.host.Addrs()
}

// ID returns the peer identifier for the local host.
func (s *ChatService) ID() peer.ID {
	return s.host.ID()
}

// Close shuts down the underlying libp2p host.
func (s *ChatService) Close() error {
	return s.host.Close()
}

// Send encrypts the payload and delivers it to the remote peer.
func (s *ChatService) Send(ctx context.Context, peerAddr string, receiverID string, message string) error {
	addr, err := multiaddr.NewMultiaddr(peerAddr)
	if err != nil {
		return fmt.Errorf("parse peer address: %w", err)
	}

	info, err := peer.AddrInfoFromP2pAddr(addr)
	if err != nil {
		return fmt.Errorf("parse peer info: %w", err)
	}

	if err := s.host.Connect(ctx, *info); err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	stream, err := s.host.NewStream(ctx, info.ID, envelopeProtocol)
	if err != nil {
		return fmt.Errorf("open stream: %w", err)
	}
	defer stream.Close()

	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return fmt.Errorf("nonce: %w", err)
	}

	sealed := s.aead.Seal(nil, nonce, []byte(message), nil)
	ciphertext := sealed[:len(sealed)-chacha20poly1305.Overhead]
	mac := sealed[len(sealed)-chacha20poly1305.Overhead:]

	receiverBytes := []byte(receiverID)
	if receiverID == "" {
		receiverBytes = []byte(info.ID.String())
	}

	envelope := &retroproto.Envelope{
		SenderPk:   s.publicKey,
		ReceiverId: receiverBytes,
		Counter:    uint64(time.Now().UnixNano()),
		Nonce:      nonce,
		Ciphertext: ciphertext,
		Mac:        mac,
		Ver:        1,
	}

	if err := writeEnvelope(stream, envelope); err != nil {
		return fmt.Errorf("write envelope: %w", err)
	}

	s.logger.Info("message sent", zap.String("peer", info.ID.String()), zap.Int("bytes", len(message)))
	return nil
}

func (s *ChatService) handleStream(stream network.Stream) {
	defer stream.Close()

	reader := bufio.NewReader(stream)
	envelope, err := readEnvelope(reader)
	if err != nil {
		if !errors.Is(err, io.EOF) {
			s.logger.Warn("failed to read envelope", zap.Error(err))
		}
		return
	}

	sealed := append([]byte{}, envelope.GetCiphertext()...)
	sealed = append(sealed, envelope.GetMac()...)

	plaintext, err := s.aead.Open(nil, envelope.GetNonce(), sealed, nil)
	if err != nil {
		s.logger.Warn("failed to decrypt envelope", zap.Error(err))
		return
	}

	sender, err := peer.IDFromPublicKey(stream.Conn().RemotePublicKey())
	if err != nil {
		s.logger.Warn("failed to resolve sender", zap.Error(err))
		return
	}

	if s.handler != nil {
		s.handler(sender, string(plaintext))
	}
}

func writeEnvelope(w io.Writer, env *retroproto.Envelope) error {
	payload, err := proto.Marshal(env)
	if err != nil {
		return err
	}

	if len(payload) > math.MaxUint32 {
		return fmt.Errorf("payload too large: %d", len(payload))
	}

	if err := binary.Write(w, binary.BigEndian, uint32(len(payload))); err != nil {
		return err
	}

	_, err = w.Write(payload)
	return err
}

func readEnvelope(r *bufio.Reader) (*retroproto.Envelope, error) {
	lengthBytes := make([]byte, 4)
	if _, err := io.ReadFull(r, lengthBytes); err != nil {
		return nil, err
	}

	length := binary.BigEndian.Uint32(lengthBytes)
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}

	var env retroproto.Envelope
	if err := proto.Unmarshal(payload, &env); err != nil {
		return nil, err
	}

	return &env, nil
}
