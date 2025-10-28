package keys

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	libp2pcrypto "github.com/libp2p/go-libp2p/core/crypto"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/scrypt"
)

// Profile holds decrypted key material for runtime usage.
type Profile struct {
	ID           uuid.UUID
	CreatedAt    time.Time
	IdentityKey  libp2pcrypto.PrivKey
	BackupKey    *rsa.PrivateKey
	PublicSecp   []byte
	PublicBackup []byte
}

// Manager is responsible for generating and loading key material.
type Manager struct {
	baseDir string
}

// NewManager constructs a manager rooted at the provided data directory.
func NewManager(baseDir string) *Manager {
	return &Manager{baseDir: baseDir}
}

// Generate creates a new identity profile encrypted with the supplied passphrase.
func (m *Manager) Generate(passphrase string) (*Profile, error) {
	if passphrase == "" {
		return nil, errors.New("passphrase is required")
	}

	identity, _, err := libp2pcrypto.GenerateSecp256k1Key(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate secp256k1 key: %w", err)
	}

	rsaKey, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		return nil, fmt.Errorf("generate rsa key: %w", err)
	}

	profile := &Profile{
		ID:           uuid.New(),
		CreatedAt:    time.Now().UTC(),
		IdentityKey:  identity,
		BackupKey:    rsaKey,
		PublicSecp:   must(libp2pcrypto.MarshalPublicKey(identity.GetPublic())),
		PublicBackup: x509.MarshalPKCS1PublicKey(&rsaKey.PublicKey),
	}

	if err := m.persist(profile, passphrase); err != nil {
		return nil, err
	}

	return profile, nil
}

// Load decrypts the on-disk profile using the provided passphrase.
func (m *Manager) Load(passphrase string) (*Profile, error) {
	payload, err := os.ReadFile(m.profilePath())
	if err != nil {
		return nil, err
	}

	var stored storedProfile
	if err := json.Unmarshal(payload, &stored); err != nil {
		return nil, fmt.Errorf("decode profile: %w", err)
	}

	key, err := deriveKey(passphrase, stored.Salt)
	if err != nil {
		return nil, err
	}

	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, fmt.Errorf("init cipher: %w", err)
	}

	ciphertext := append([]byte{}, stored.Ciphertext...)
	ciphertext = append(ciphertext, stored.MAC...)

	plaintext, err := aead.Open(nil, stored.Nonce, ciphertext, nil)
	if err != nil {
		return nil, errors.New("invalid passphrase")
	}

	var secret secretMaterial
	if err := json.Unmarshal(plaintext, &secret); err != nil {
		return nil, fmt.Errorf("decode secret: %w", err)
	}

	identityKey, err := libp2pcrypto.UnmarshalPrivateKey(secret.IdentityKey)
	if err != nil {
		return nil, fmt.Errorf("decode identity key: %w", err)
	}

	rsaKey, err := x509.ParsePKCS1PrivateKey(secret.BackupKey)
	if err != nil {
		return nil, fmt.Errorf("decode backup key: %w", err)
	}

	id, err := uuid.Parse(stored.ID)
	if err != nil {
		return nil, fmt.Errorf("parse profile id: %w", err)
	}

	return &Profile{
		ID:           id,
		CreatedAt:    stored.CreatedAt,
		IdentityKey:  identityKey,
		BackupKey:    rsaKey,
		PublicSecp:   stored.PublicSecp,
		PublicBackup: stored.PublicBackup,
	}, nil
}

// Export writes the encrypted profile to the requested location.
func (m *Manager) Export(destPath string) error {
	data, err := os.ReadFile(m.profilePath())
	if err != nil {
		return err
	}
	return os.WriteFile(destPath, data, 0o600)
}

// ExportString returns a base64 encoded snapshot of the encrypted profile useful for offline backups.
func (m *Manager) ExportString() (string, error) {
	data, err := os.ReadFile(m.profilePath())
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

func (m *Manager) profilePath() string {
	return filepath.Join(m.baseDir, "profile.json")
}

func (m *Manager) persist(profile *Profile, passphrase string) error {
	secret := secretMaterial{}

	identityBytes, err := libp2pcrypto.MarshalPrivateKey(profile.IdentityKey)
	if err != nil {
		return fmt.Errorf("marshal identity: %w", err)
	}
	secret.IdentityKey = identityBytes
	secret.BackupKey = x509.MarshalPKCS1PrivateKey(profile.BackupKey)

	secretBytes, err := json.Marshal(secret)
	if err != nil {
		return fmt.Errorf("encode secret: %w", err)
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return fmt.Errorf("generate salt: %w", err)
	}

	key, err := deriveKey(passphrase, salt)
	if err != nil {
		return err
	}

	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return fmt.Errorf("init cipher: %w", err)
	}

	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	if _, err := rand.Read(nonce); err != nil {
		return fmt.Errorf("generate nonce: %w", err)
	}

	sealed := aead.Seal(nil, nonce, secretBytes, nil)
	ciphertext := sealed[:len(sealed)-aead.Overhead()]
	mac := sealed[len(sealed)-aead.Overhead():]

	stored := storedProfile{
		ID:           profile.ID.String(),
		CreatedAt:    profile.CreatedAt,
		PublicSecp:   profile.PublicSecp,
		PublicBackup: profile.PublicBackup,
		Salt:         salt,
		Nonce:        nonce,
		Ciphertext:   ciphertext,
		MAC:          mac,
	}

	payload, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return fmt.Errorf("encode profile: %w", err)
	}

	if err := os.WriteFile(m.profilePath(), payload, 0o600); err != nil {
		return fmt.Errorf("write profile: %w", err)
	}

	return nil
}

func deriveKey(passphrase string, salt []byte) ([]byte, error) {
	if passphrase == "" {
		return nil, errors.New("passphrase is required")
	}
	return scrypt.Key([]byte(passphrase), salt, 1<<15, 8, 1, chacha20poly1305.KeySize)
}

type storedProfile struct {
	ID           string    `json:"id"`
	CreatedAt    time.Time `json:"createdAt"`
	PublicSecp   []byte    `json:"publicSecp"`
	PublicBackup []byte    `json:"publicBackup"`
	Salt         []byte    `json:"salt"`
	Nonce        []byte    `json:"nonce"`
	Ciphertext   []byte    `json:"ciphertext"`
	MAC          []byte    `json:"mac"`
}

type secretMaterial struct {
	IdentityKey []byte `json:"identityKey"`
	BackupKey   []byte `json:"backupKey"`
}

func must(data []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return data
}
