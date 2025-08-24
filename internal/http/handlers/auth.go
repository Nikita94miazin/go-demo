package handlers

import (
	"context"
	"net/http"
	"time"

	"go-demo/ent"
	"go-demo/ent/user"
	"go-demo/internal/auth"

	"github.com/gin-gonic/gin"
)

// Request/Response DTOs
type RegisterRequest struct {
	Email    string  `json:"email" binding:"required,email"`
	Password string  `json:"password" binding:"required,min=6"`
	Nickname *string `json:"nickname,omitempty"`
}
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
type TokenPair struct {
	AccessToken   string    `json:"access_token"`
	AccessExpiry  time.Time `json:"access_expiry"`
	RefreshToken  string    `json:"refresh_token"`
	RefreshExpiry time.Time `json:"refresh_expiry"`
}
type MeResponse struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Nickname  *string   `json:"nickname,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// @Summary Register user
// @Tags    auth
// @Accept  json
// @Produce json
// @Param   payload body RegisterRequest true "Register payload"
// @Success 201 {object} MeResponse
// @Failure 400 {object} map[string]string
// @Router  /auth/register [post]
func Register(client *ent.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx := context.Background()
		exists, _ := client.User.Query().Where(user.EmailEQ(req.Email)).Exist(ctx)
		if exists {
			c.JSON(http.StatusBadRequest, gin.H{"error": "email already registered"})
			return
		}
		hash, err := auth.HashPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "hashing failed"})
			return
		}
		u, err := client.User.
			Create().
			SetEmail(req.Email).
			SetPasswordHash(hash).
			SetNillableNickname(req.Nickname).
			Save(ctx)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "create failed"})
			return
		}
		c.JSON(http.StatusCreated, MeResponse{
			ID: u.ID, Email: u.Email, CreatedAt: u.CreatedAt, Nickname: u.Nickname,
		})
	}
}

// @Summary Login
// @Tags    auth
// @Accept  json
// @Produce json
// @Param   payload body LoginRequest true "Login payload"
// @Success 200 {object} TokenPair
// @Failure 401 {object} map[string]string
// @Router  /auth/login [post]
func Login(client *ent.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx := context.Background()
		u, err := client.User.Query().Where(user.EmailEQ(req.Email)).Only(ctx)
		if err != nil || !auth.CheckPassword(u.PasswordHash, req.Password) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		access, axp, err := auth.NewAccessToken(u.ID, u.Email)
		if err != nil {
			c.JSON(500, gin.H{"error": "token error"})
			return
		}
		refresh, rxp, err := auth.NewRefreshToken(u.ID, u.Email)
		if err != nil {
			c.JSON(500, gin.H{"error": "token error"})
			return
		}
		c.JSON(http.StatusOK, TokenPair{
			AccessToken: access, AccessExpiry: axp,
			RefreshToken: refresh, RefreshExpiry: rxp,
		})
	}
}

// @Summary Refresh access token
// @Tags    auth
// @Accept  json
// @Produce json
// @Param   refresh_token body map[string]string true "Refresh token payload: {\"refresh_token\":\"...\"}"
// @Success 200 {object} TokenPair
// @Failure 401 {object} map[string]string
// @Router  /auth/refresh [post]
func Refresh() gin.HandlerFunc {
	return func(c *gin.Context) {
		var body map[string]string
		if err := c.ShouldBindJSON(&body); err != nil || body["refresh_token"] == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token required"})
			return
		}
		claims, err := auth.ParseToken(body["refresh_token"])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh token"})
			return
		}
		access, axp, err := auth.NewAccessToken(claims.UserID, claims.Email)
		if err != nil {
			c.JSON(500, gin.H{"error": "token error"})
			return
		}
		// rotate refresh token
		refresh, rxp, err := auth.NewRefreshToken(claims.UserID, claims.Email)
		if err != nil {
			c.JSON(500, gin.H{"error": "token error"})
			return
		}
		c.JSON(http.StatusOK, TokenPair{
			AccessToken: access, AccessExpiry: axp,
			RefreshToken: refresh, RefreshExpiry: rxp,
		})
	}
}

// @Summary Me
// @Tags    auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} MeResponse
// @Failure 401 {object} map[string]string
// @Router  /auth/me [post]
func Me(client *ent.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		uidVal, ok := c.Get("uid")
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "no user in context"})
			return
		}
		uid := uidVal.(int)
		ctx := context.Background()
		u, err := client.User.Get(ctx, uid)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusOK, MeResponse{
			ID: u.ID, Email: u.Email, CreatedAt: u.CreatedAt, Nickname: u.Nickname,
		})
	}
}
