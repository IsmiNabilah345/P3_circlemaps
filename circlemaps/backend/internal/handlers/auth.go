package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/circlemaps/backend/internal/middleware"
	"github.com/circlemaps/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

type registerRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Phone    string `json:"phone"`
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Email      string `json:"email"`
	Password   string `json:"password" binding:"required"`
}

type authResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

// Register godoc
// @Summary Register a new account
// @Description Creates a user account and returns a JWT access token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body registerRequest true "Registration details"
// @Success 201 {object} authResponse
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /api/v1/auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var request registerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondError(c, http.StatusBadRequest, "Provide a full name, username, valid email, and a password of at least 8 characters")
		return
	}
	if len([]byte(request.Password)) > 72 {
		respondError(c, http.StatusBadRequest, "Password must not exceed 72 bytes")
		return
	}
	request.FullName = strings.TrimSpace(request.FullName)
	request.Username = strings.TrimSpace(request.Username)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.Phone = strings.TrimSpace(request.Phone)
	if request.FullName == "" || request.Username == "" {
		respondError(c, http.StatusBadRequest, "Full name and username cannot be empty")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "The password could not be secured")
		return
	}

	user, err := scanUser(h.DB.QueryRow(c.Request.Context(),
		`INSERT INTO users (full_name, username, email, password_hash, phone)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING `+userProfileQuery(),
		request.FullName, request.Username, request.Email, string(hash), optionalString(request.Phone),
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			respondError(c, http.StatusConflict, "The username or email is already in use")
			return
		}
		handleDatabaseError(c, err)
		return
	}
	token, err := middleware.NewToken(h.JWTSecret, user.ID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "The access token could not be created")
		return
	}
	c.JSON(http.StatusCreated, authResponse{Token: token, User: user})
}

// Login godoc
// @Summary Log in
// @Description Authenticates with an email address or username and returns a JWT access token and profile.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body loginRequest true "Login credentials"
// @Success 200 {object} authResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /api/v1/auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var request loginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondError(c, http.StatusBadRequest, "Provide an email or username and password")
		return
	}
	identifier := strings.TrimSpace(request.Identifier)
	if identifier == "" {
		identifier = strings.TrimSpace(request.Email)
	}
	if identifier == "" {
		respondError(c, http.StatusBadRequest, "An email or username is required")
		return
	}

	var hash string
	row := h.DB.QueryRow(c.Request.Context(),
		`SELECT `+userProfileQuery()+`, password_hash FROM users WHERE lower(email) = lower($1) OR username = $1`,
		identifier,
	)
	user, err := scanUserWithPassword(row, &hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			respondError(c, http.StatusUnauthorized, "The credentials are invalid")
			return
		}
		handleDatabaseError(c, err)
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(request.Password)); err != nil {
		respondError(c, http.StatusUnauthorized, "The credentials are invalid")
		return
	}

	token, err := middleware.NewToken(h.JWTSecret, user.ID)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "The access token could not be created")
		return
	}
	c.JSON(http.StatusOK, authResponse{Token: token, User: user})
}

func scanUserWithPassword(row pgx.Row, passwordHash *string) (models.User, error) {
	var user models.User
	var phone, bio pgtype.Text
	err := row.Scan(
		&user.ID, &user.FullName, &user.Username, &user.Email, &phone, &bio,
		&user.MembershipTier, &user.CircularScore, &user.CreatedAt, passwordHash,
	)
	if err != nil {
		return models.User{}, err
	}
	if phone.Valid {
		user.Phone = &phone.String
	}
	if bio.Valid {
		user.Bio = &bio.String
	}
	return user, nil
}
