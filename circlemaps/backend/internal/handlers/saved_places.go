package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/circlemaps/backend/internal/models"
)

// ListSavedPlaces godoc
// @Summary List saved locations
// @Tags Saved Places
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.SavedPlace
// @Failure 401 {object} map[string]string
// @Router /api/v1/saved-places [get]
func (h *Handler) ListSavedPlaces(c *gin.Context) {
	rows, err := h.DB.Query(c.Request.Context(),
		`SELECT s.id, s.user_id, s.created_at, `+locationColumns("l")+`
		 FROM saved_places s
		 JOIN locations l ON l.id = s.location_id
		 WHERE s.user_id = $1
		 ORDER BY s.created_at DESC`,
		currentUserID(c),
	)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	defer rows.Close()
	saved := make([]models.SavedPlace, 0)
	for rows.Next() {
		place, err := scanSavedPlace(rows)
		if err != nil {
			handleDatabaseError(c, err)
			return
		}
		saved = append(saved, place)
	}
	if err := rows.Err(); err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, saved)
}

// SavePlace godoc
// @Summary Save a location
// @Tags Saved Places
// @Produce json
// @Security BearerAuth
// @Param locationId path int true "Location ID"
// @Success 200 {object} models.SavedPlace
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/saved-places/{locationId} [post]
func (h *Handler) SavePlace(c *gin.Context) {
	locationID, err := savedLocationID(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, "Location ID must be a positive integer")
		return
	}
	_, err = h.DB.Exec(c.Request.Context(),
		`INSERT INTO saved_places (user_id, location_id)
		 VALUES ($1, $2) ON CONFLICT (user_id, location_id) DO NOTHING`,
		currentUserID(c), locationID,
	)
	if err != nil {
		if isForeignKeyError(err) {
			respondError(c, http.StatusNotFound, "The specified location was not found")
			return
		}
		handleDatabaseError(c, err)
		return
	}
	place, err := h.getSavedPlace(c, locationID)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, place)
}

// DeleteSavedPlace godoc
// @Summary Remove a saved location
// @Tags Saved Places
// @Produce json
// @Security BearerAuth
// @Param locationId path int true "Location ID"
// @Success 204 "Saved location removed"
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/saved-places/{locationId} [delete]
func (h *Handler) DeleteSavedPlace(c *gin.Context) {
	locationID, err := savedLocationID(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, "Location ID must be a positive integer")
		return
	}
	tag, err := h.DB.Exec(c.Request.Context(),
		`DELETE FROM saved_places WHERE user_id = $1 AND location_id = $2`,
		currentUserID(c), locationID,
	)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(c, http.StatusNotFound, "The saved location was not found")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) getSavedPlace(c *gin.Context, locationID int) (models.SavedPlace, error) {
	return scanSavedPlace(h.DB.QueryRow(c.Request.Context(),
		`SELECT s.id, s.user_id, s.created_at, `+locationColumns("l")+`
		 FROM saved_places s JOIN locations l ON l.id = s.location_id
		 WHERE s.user_id = $1 AND s.location_id = $2`,
		currentUserID(c), locationID,
	))
}

func scanSavedPlace(row pgx.Row) (models.SavedPlace, error) {
	var place models.SavedPlace
	var location models.Location
	var area, address, hours, about, imageURL pgtype.Text
	var rating float64
	err := row.Scan(
		&place.ID, &place.UserID, &place.CreatedAt,
		&location.ID, &location.Name, &location.Category, &area, &address, &hours,
		&location.IsOpen, &rating, &location.ReviewsCount, &location.Lat, &location.Lng,
		&location.Tags, &about, &imageURL,
	)
	if err != nil {
		return models.SavedPlace{}, err
	}
	location.Area = textPointer(area)
	location.Address = textPointer(address)
	location.Hours = textPointer(hours)
	location.About = textPointer(about)
	location.ImageURL = textPointer(imageURL)
	location.Rating = &rating
	if location.Tags == nil {
		location.Tags = []string{}
	}
	place.Location = location
	return place, nil
}

func savedLocationID(c *gin.Context) (int, error) {
	id, err := strconv.Atoi(c.Param("locationId"))
	if err != nil || id < 1 {
		return 0, pgx.ErrNoRows
	}
	return id, nil
}
