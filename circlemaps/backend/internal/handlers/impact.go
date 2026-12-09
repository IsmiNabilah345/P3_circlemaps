package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"github.com/circlemaps/backend/internal/models"
)

type impactResponse struct {
	CircularScore         int                     `json:"circular_score"`
	ItemsScanned          int                     `json:"items_scanned"`
	ItemsSaved            int                     `json:"items_saved"`
	WasteDivertedKG       float64                 `json:"waste_diverted_kg"`
	CO2SavedKG            float64                 `json:"co2_saved_kg"`
	WeeklyProgress        []models.WeeklyProgress `json:"weekly_progress"`
	MostCommonAction      string                  `json:"most_common_action"`
	MostCommonActionCount int                     `json:"most_common_action_count"`
}

// GetImpact godoc
// @Summary Get the authenticated user's circular impact
// @Description Returns points, scan and saved-item totals, CO2 savings, the last seven days of activity, and the most frequent action.
// @Tags Impact
// @Produce json
// @Security BearerAuth
// @Success 200 {object} impactResponse
// @Failure 401 {object} map[string]string
// @Router /api/v1/impact [get]
func (h *Handler) GetImpact(c *gin.Context) {
	userID := currentUserID(c)
	var response impactResponse
	err := h.DB.QueryRow(c.Request.Context(),
		`SELECT circular_score FROM users WHERE id = $1`, userID,
	).Scan(&response.CircularScore)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}

	err = h.DB.QueryRow(c.Request.Context(),
		`SELECT COUNT(*)::int,
			COALESCE((SELECT COUNT(*)::int FROM activities
				WHERE user_id = $1 AND status IN ('Donated', 'Listed', 'Completed')), 0),
			COALESCE((SELECT SUM(CASE WHEN waste_diverted_kg > 0 THEN waste_diverted_kg ELSE $2 END)::float8
				FROM activities WHERE user_id = $1 AND status IN ('Donated', 'Listed', 'Completed')), 0::float8),
			COALESCE((SELECT SUM(CASE WHEN co2_saved_kg > 0 THEN co2_saved_kg ELSE $3 END)::float8
				FROM activities WHERE user_id = $1 AND status IN ('Donated', 'Listed', 'Completed')), 0::float8)
		 FROM scans WHERE user_id = $1`,
		userID, estimatedWasteDivertedPerActivityKG, estimatedCO2SavedPerActivityKG,
	).Scan(&response.ItemsScanned, &response.ItemsSaved, &response.WasteDivertedKG, &response.CO2SavedKG)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}

	rows, err := h.DB.Query(c.Request.Context(),
		`SELECT days.day::date::text,
			COUNT(DISTINCT scans.id)::int AS scans,
			COUNT(DISTINCT activities.id)::int AS actions
		 FROM generate_series(CURRENT_DATE - INTERVAL '6 days', CURRENT_DATE, INTERVAL '1 day') AS days(day)
		 LEFT JOIN scans ON scans.user_id = $1 AND scans.created_at::date = days.day::date
		 LEFT JOIN activities ON activities.user_id = $1 AND activities.created_at::date = days.day::date
		 GROUP BY days.day ORDER BY days.day`,
		userID,
	)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	response.WeeklyProgress = make([]models.WeeklyProgress, 0, 7)
	for rows.Next() {
		var day models.WeeklyProgress
		if err := rows.Scan(&day.Date, &day.Scans, &day.Actions); err != nil {
			rows.Close()
			handleDatabaseError(c, err)
			return
		}
		response.WeeklyProgress = append(response.WeeklyProgress, day)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		handleDatabaseError(c, err)
		return
	}
	rows.Close()

	err = h.DB.QueryRow(c.Request.Context(),
		`SELECT COALESCE(recommended_action, ''), COUNT(*)::int
		 FROM activities
		 WHERE user_id = $1 AND recommended_action IS NOT NULL AND recommended_action <> ''
		 GROUP BY recommended_action
		 ORDER BY COUNT(*) DESC, recommended_action ASC
		 LIMIT 1`,
		userID,
	).Scan(&response.MostCommonAction, &response.MostCommonActionCount)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		handleDatabaseError(c, err)
		return
	}
	if response.MostCommonAction == "" {
		response.MostCommonAction = "No activity recorded"
	}
	c.JSON(http.StatusOK, response)
}
