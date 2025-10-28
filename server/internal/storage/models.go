package storage

import (
	"time"

	"github.com/google/uuid"
)

// User represents an end-user registered with the signalling server.
type User struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	DisplayName string    `gorm:"size:128;not null"`
	IdentityKey []byte    `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// BootstrapNode stores metadata about public bootstrap peers.
type BootstrapNode struct {
	ID        uint   `gorm:"primaryKey"`
	MultiAddr string `gorm:"uniqueIndex;not null"`
	Region    string `gorm:"size:64"`
	UpdatedAt time.Time
	CreatedAt time.Time
}

// RelayNode stores metadata about relay peers exposed by the service.
type RelayNode struct {
	ID        uint   `gorm:"primaryKey"`
	MultiAddr string `gorm:"uniqueIndex;not null"`
	Capacity  int    `gorm:"default:0"`
	UpdatedAt time.Time
	CreatedAt time.Time
}
