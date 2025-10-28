package api

import (
	"errors"

	"github.com/google/uuid"

	"retroterm/server/internal/storage"
)

// RegisterUserRequest captures the payload necessary to register a new user.
type RegisterUserRequest struct {
	DisplayName string `json:"displayName"`
	IdentityKey []byte `json:"identityKey"`
}

// Validate ensures the request body is well formed.
func (r RegisterUserRequest) Validate() error {
	if len(r.DisplayName) < 3 {
		return errors.New("displayName must be at least 3 characters")
	}
	if len(r.IdentityKey) == 0 {
		return errors.New("identityKey is required")
	}
	return nil
}

// UserResponse represents the JSON payload returned by the API.
type UserResponse struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"displayName"`
	IdentityKey []byte    `json:"identityKey"`
}

// UserResponseFromModel maps a storage.User to an API response.
func UserResponseFromModel(user storage.User) UserResponse {
	return UserResponse{
		ID:          user.ID,
		DisplayName: user.DisplayName,
		IdentityKey: user.IdentityKey,
	}
}

// BootstrapNodeResponse is the JSON representation for bootstrap nodes.
type BootstrapNodeResponse struct {
	MultiAddr string `json:"multiAddr"`
	Region    string `json:"region"`
}

// BootstrapNodesResponseFromModel maps storage models to API responses.
func BootstrapNodesResponseFromModel(nodes []storage.BootstrapNode) []BootstrapNodeResponse {
	resp := make([]BootstrapNodeResponse, 0, len(nodes))
	for _, node := range nodes {
		resp = append(resp, BootstrapNodeResponse{
			MultiAddr: node.MultiAddr,
			Region:    node.Region,
		})
	}
	return resp
}

// RelayNodeResponse is the JSON representation for relay nodes.
type RelayNodeResponse struct {
	MultiAddr string `json:"multiAddr"`
	Capacity  int    `json:"capacity"`
}

// RelayNodesResponseFromModel maps storage models to API responses.
func RelayNodesResponseFromModel(nodes []storage.RelayNode) []RelayNodeResponse {
	resp := make([]RelayNodeResponse, 0, len(nodes))
	for _, node := range nodes {
		resp = append(resp, RelayNodeResponse{
			MultiAddr: node.MultiAddr,
			Capacity:  node.Capacity,
		})
	}
	return resp
}
