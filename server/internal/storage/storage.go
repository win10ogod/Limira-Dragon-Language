package storage

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Store wraps the persistence layer for the RetroTerm server.
type Store struct {
	db *gorm.DB
}

// ErrUserNotFound is returned when a lookup for a user fails.
var ErrUserNotFound = errors.New("user not found")

// Open initialises the storage backend and runs automatic migrations.
func Open(path string) (*Store, error) {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&User{}, &BootstrapNode{}, &RelayNode{}); err != nil {
		return nil, err
	}

	return &Store{db: db}, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// CreateUser registers a new user profile.
func (s *Store) CreateUser(ctx context.Context, displayName string, identityKey []byte) (User, error) {
	user := User{
		ID:          uuid.New(),
		DisplayName: displayName,
		IdentityKey: identityKey,
	}
	if err := s.db.WithContext(ctx).Create(&user).Error; err != nil {
		return User{}, err
	}
	return user, nil
}

// GetUser returns a user by identifier.
func (s *Store) GetUser(ctx context.Context, id uuid.UUID) (User, error) {
	var user User
	if err := s.db.WithContext(ctx).First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return user, nil
}

// UpsertBootstrapNodes replaces existing bootstrap node metadata with the provided set.
func (s *Store) UpsertBootstrapNodes(ctx context.Context, nodes []BootstrapNode) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, node := range nodes {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "multi_addr"}},
				DoUpdates: clause.AssignmentColumns([]string{"region", "updated_at"}),
			}).Create(&node).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// UpsertRelayNodes replaces existing relay metadata with the provided set.
func (s *Store) UpsertRelayNodes(ctx context.Context, nodes []RelayNode) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, node := range nodes {
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "multi_addr"}},
				DoUpdates: clause.AssignmentColumns([]string{"capacity", "updated_at"}),
			}).Create(&node).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ListBootstrapNodes returns all configured bootstrap nodes.
func (s *Store) ListBootstrapNodes(ctx context.Context) ([]BootstrapNode, error) {
	var nodes []BootstrapNode
	if err := s.db.WithContext(ctx).Order("id asc").Find(&nodes).Error; err != nil {
		return nil, err
	}
	return nodes, nil
}

// ListRelayNodes returns all configured relay nodes.
func (s *Store) ListRelayNodes(ctx context.Context) ([]RelayNode, error) {
	var nodes []RelayNode
	if err := s.db.WithContext(ctx).Order("id asc").Find(&nodes).Error; err != nil {
		return nil, err
	}
	return nodes, nil
}
