package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"retroterm/server/internal/storage"
)

// Server exposes HTTP handlers for the RetroTerm REST API.
type Server struct {
	store  *storage.Store
	logger *zap.Logger
}

// New constructs a new API server instance bound to the provided store and logger.
func New(store *storage.Store, logger *zap.Logger) *Server {
	return &Server{store: store, logger: logger}
}

// Register registers routes on the supplied Gin engine.
func (s *Server) Register(r *gin.Engine) {
	v1 := r.Group("/api/v1")
	{
		v1.POST("/users", s.handleCreateUser)
		v1.GET("/users/:id", s.handleGetUser)
		v1.GET("/bootstrap-nodes", s.handleListBootstrap)
		v1.GET("/relay-nodes", s.handleListRelays)
	}
}

func (s *Server) handleCreateUser(c *gin.Context) {
	var req RegisterUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		s.logger.Warn("invalid registration payload", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := s.store.CreateUser(c.Request.Context(), req.DisplayName, req.IdentityKey)
	if err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, UserResponseFromModel(user))
}

func (s *Server) handleGetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	user, err := s.store.GetUser(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		s.logger.Error("failed to fetch user", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
		return
	}

	c.JSON(http.StatusOK, UserResponseFromModel(user))
}

func (s *Server) handleListBootstrap(c *gin.Context) {
	nodes, err := s.store.ListBootstrapNodes(c.Request.Context())
	if err != nil {
		s.logger.Error("failed to list bootstrap nodes", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list nodes"})
		return
	}
	c.JSON(http.StatusOK, BootstrapNodesResponseFromModel(nodes))
}

func (s *Server) handleListRelays(c *gin.Context) {
	nodes, err := s.store.ListRelayNodes(c.Request.Context())
	if err != nil {
		s.logger.Error("failed to list relay nodes", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list nodes"})
		return
	}
	c.JSON(http.StatusOK, RelayNodesResponseFromModel(nodes))
}
