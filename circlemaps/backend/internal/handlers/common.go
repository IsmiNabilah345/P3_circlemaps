package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/circlemaps/backend/internal/middleware"
	"github.com/circlemaps/backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	DB        *pgxpool.Pool
	JWTSecret string
}

type rowScanner interface {
	Scan(dest ...any) error
}

func respondError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func scanUser(row rowScanner) (models.User, error) {
	var user models.User
	var phone, bio pgtype.Text
	err := row.Scan(
		&user.ID, &user.FullName, &user.Username, &user.Email, &phone, &bio,
		&user.MembershipTier, &user.CircularScore, &user.CreatedAt,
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

func currentUserID(c *gin.Context) uuid.UUID {
	return middleware.UserID(c)
}

func handleDatabaseError(c *gin.Context, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		respondError(c, http.StatusConflict, "A record with the provided unique value already exists")
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		respondError(c, http.StatusNotFound, "The requested resource was not found")
		return
	}
	log.Printf("Database request failed: %v", err)
	respondError(c, http.StatusInternalServerError, "The request could not be completed")
}

func optionalString(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func userProfileQuery() string {
	return `id, full_name, username, email, phone, bio, membership_tier, circular_score, created_at`
}

func locationColumns(alias string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	return prefix + `id, ` + prefix + `name, ` + prefix + `category, ` + prefix +
		`area, ` + prefix + `address, ` + prefix + `hours, ` + prefix + `is_open, ` +
		`COALESCE(` + prefix + `rating::float8, 0::float8), ` + prefix + `reviews_count, ` + prefix + `lat, ` + prefix +
		`lng, ` + prefix + `tags, ` + prefix + `about, ` + prefix + `image_url`
}

func scanLocation(row rowScanner) (models.Location, error) {
	var location models.Location
	var area, address, hours, about, imageURL pgtype.Text
	var rating float64
	err := row.Scan(
		&location.ID, &location.Name, &location.Category, &area, &address, &hours,
		&location.IsOpen, &rating, &location.ReviewsCount, &location.Lat, &location.Lng,
		&location.Tags, &about, &imageURL,
	)
	if err != nil {
		return models.Location{}, err
	}
	if area.Valid {
		location.Area = &area.String
	}
	if address.Valid {
		location.Address = &address.String
	}
	if hours.Valid {
		location.Hours = &hours.String
	}
	if about.Valid {
		location.About = &about.String
	}
	if imageURL.Valid {
		location.ImageURL = &imageURL.String
	}
	location.Rating = &rating
	if location.Tags == nil {
		location.Tags = []string{}
	}
	return location, nil
}
