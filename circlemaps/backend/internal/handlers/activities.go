package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/circlemaps/backend/internal/models"
)

const pointsPerActivity = 10

// Baseline estimates apply to saved activities without measured impact values.
const estimatedWasteDivertedPerActivityKG = 1.0
const estimatedCO2SavedPerActivityKG = 0.8

type createActivityRequest struct {
	LocationID        int     `json:"location_id" binding:"required,min=1"`
	ItemName          string  `json:"item_name" binding:"required"`
	RecommendedAction string  `json:"recommended_action"`
	Status            string  `json:"status"`
	WasteDivertedKG   float64 `json:"waste_diverted_kg"`
	CO2SavedKG        float64 `json:"co2_saved_kg"`
	ImageURL          string  `json:"image_url"`
}

type createActivityResponse struct {
	Activity      models.Activity `json:"activity"`
	PointsAwarded int             `json:"points_awarded"`
}

// ListActivities godoc
// @Summary List the authenticated user's activities
// @Tags Activities
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Activity
// @Failure 401 {object} map[string]string
// @Router /api/v1/activities [get]
func (h *Handler) ListActivities(c *gin.Context) {
	rows, err := h.DB.Query(c.Request.Context(),
		`SELECT id, user_id, location_id, item_name, recommended_action, status,
			COALESCE(waste_diverted_kg::float8, 0::float8),
			COALESCE(co2_saved_kg::float8, 0::float8), image_url, created_at
		 FROM activities WHERE user_id = $1 ORDER BY created_at DESC`,
		currentUserID(c),
	)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	defer rows.Close()
	activities := make([]models.Activity, 0)
	for rows.Next() {
		activity, err := scanActivity(rows)
		if err != nil {
			handleDatabaseError(c, err)
			return
		}
		activities = append(activities, activity)
	}
	if err := rows.Err(); err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, activities)
}

// CreateActivity godoc
// @Summary Record a circular activity
// @Description Records a drop-off or reuse action, atomically awards 10 circular points, and estimates environmental impact for saved activities without measured values.
// @Tags Activities
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body createActivityRequest true "Activity details"
// @Success 201 {object} createActivityResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/activities [post]
func (h *Handler) CreateActivity(c *gin.Context) {
	var request createActivityRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondError(c, http.StatusBadRequest, "Provide a valid location_id and item_name")
		return
	}
	request.ItemName = strings.TrimSpace(request.ItemName)
	if request.ItemName == "" || request.WasteDivertedKG < 0 || request.CO2SavedKG < 0 {
		respondError(c, http.StatusBadRequest, "item_name is required and environmental impact values cannot be negative")
		return
	}
	if request.Status == "" {
		request.Status = "Completed"
	}
	if request.Status != "Donated" && request.Status != "Listed" && request.Status != "In Progress" && request.Status != "Completed" {
		respondError(c, http.StatusBadRequest, "status must be Donated, Listed, In Progress, or Completed")
		return
	}
	estimateActivityImpact(&request)

	tx, err := h.DB.Begin(c.Request.Context())
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	defer tx.Rollback(c.Request.Context())

	var activity models.Activity
	var recommendedAction, imageURL pgtype.Text
	err = tx.QueryRow(c.Request.Context(),
		`INSERT INTO activities
			(user_id, location_id, item_name, recommended_action, status, waste_diverted_kg, co2_saved_kg, image_url)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		 RETURNING id, user_id, location_id, item_name, recommended_action, status,
			COALESCE(waste_diverted_kg::float8, 0::float8),
			COALESCE(co2_saved_kg::float8, 0::float8), image_url, created_at`,
		currentUserID(c), request.LocationID, request.ItemName, optionalString(request.RecommendedAction),
		request.Status, request.WasteDivertedKG, request.CO2SavedKG, optionalString(request.ImageURL),
	).Scan(
		&activity.ID, &activity.UserID, &activity.LocationID, &activity.ItemName, &recommendedAction,
		&activity.Status, &activity.WasteDivertedKG, &activity.CO2SavedKG, &imageURL, &activity.CreatedAt,
	)
	if err != nil {
		if isForeignKeyError(err) {
			respondError(c, http.StatusNotFound, "The specified location was not found")
			return
		}
		handleDatabaseError(c, err)
		return
	}
	activity.RecommendedAction = textPointer(recommendedAction)
	activity.ImageURL = textPointer(imageURL)

	if _, err := tx.Exec(c.Request.Context(),
		`UPDATE users SET circular_score = circular_score + $2 WHERE id = $1`,
		currentUserID(c), pointsPerActivity,
	); err != nil {
		handleDatabaseError(c, err)
		return
	}
	if err := tx.Commit(c.Request.Context()); err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusCreated, createActivityResponse{Activity: activity, PointsAwarded: pointsPerActivity})
}

func scanActivity(row pgx.Row) (models.Activity, error) {
	var activity models.Activity
	var recommendedAction, imageURL pgtype.Text
	err := row.Scan(
		&activity.ID, &activity.UserID, &activity.LocationID, &activity.ItemName,
		&recommendedAction, &activity.Status, &activity.WasteDivertedKG,
		&activity.CO2SavedKG, &imageURL, &activity.CreatedAt,
	)
	if err != nil {
		return models.Activity{}, err
	}
	activity.RecommendedAction = textPointer(recommendedAction)
	activity.ImageURL = textPointer(imageURL)
	return activity, nil
}

func isForeignKeyError(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

func estimateActivityImpact(request *createActivityRequest) {
	if request.Status != "Donated" && request.Status != "Listed" && request.Status != "Completed" {
		return
	}
	if request.WasteDivertedKG == 0 {
		request.WasteDivertedKG = estimatedWasteDivertedPerActivityKG
	}
	if request.CO2SavedKG == 0 {
		request.CO2SavedKG = estimatedCO2SavedPerActivityKG
	}
}
