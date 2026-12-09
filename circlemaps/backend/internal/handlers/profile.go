package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/circlemaps/backend/internal/models"
)

type updateProfileRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone"`
	Bio      string `json:"bio"`
}

type preferencesRequest struct {
	MainGoal         string `json:"main_goal" binding:"required"`
	UsualBehavior    string `json:"usual_behavior" binding:"required"`
	PriorityFactor   string `json:"priority_factor" binding:"required"`
	GoodItemAction   string `json:"good_item_action" binding:"required"`
	DistancePriority string `json:"distance_priority" binding:"required"`
}

// GetProfile godoc
// @Summary Get the authenticated user's profile
// @Tags Profile
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.User
// @Failure 401 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/profile [get]
func (h *Handler) GetProfile(c *gin.Context) {
	user, err := scanUser(h.DB.QueryRow(c.Request.Context(),
		`SELECT `+userProfileQuery()+` FROM users WHERE id = $1`, currentUserID(c),
	))
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}

// UpdateProfile godoc
// @Summary Update the authenticated user's profile
// @Tags Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body updateProfileRequest true "Profile fields"
// @Success 200 {object} models.User
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /api/v1/profile [put]
func (h *Handler) UpdateProfile(c *gin.Context) {
	var request updateProfileRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondError(c, http.StatusBadRequest, "Provide a full name, username, and valid email address")
		return
	}
	request.FullName = strings.TrimSpace(request.FullName)
	request.Username = strings.TrimSpace(request.Username)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))
	request.Phone = strings.TrimSpace(request.Phone)
	request.Bio = strings.TrimSpace(request.Bio)
	if request.FullName == "" || request.Username == "" {
		respondError(c, http.StatusBadRequest, "Full name and username cannot be empty")
		return
	}

	user, err := scanUser(h.DB.QueryRow(c.Request.Context(),
		`UPDATE users
		 SET full_name = $2, username = $3, email = $4, phone = $5, bio = $6
		 WHERE id = $1
		 RETURNING `+userProfileQuery(),
		currentUserID(c), request.FullName, request.Username, request.Email,
		optionalString(request.Phone), optionalString(request.Bio),
	))
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}

// SavePreferences godoc
// @Summary Save onboarding questionnaire answers
// @Tags Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body preferencesRequest true "Five onboarding answers"
// @Success 200 {object} models.UserPreferences
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /api/v1/preferences [post]
func (h *Handler) SavePreferences(c *gin.Context) {
	var request preferencesRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondError(c, http.StatusBadRequest, "Provide valid onboarding answers")
		return
	}
	request.MainGoal = strings.TrimSpace(request.MainGoal)
	request.UsualBehavior = strings.TrimSpace(request.UsualBehavior)
	request.PriorityFactor = strings.TrimSpace(request.PriorityFactor)
	request.GoodItemAction = strings.TrimSpace(request.GoodItemAction)
	request.DistancePriority = strings.TrimSpace(request.DistancePriority)
	if request.MainGoal == "" || request.UsualBehavior == "" || request.PriorityFactor == "" ||
		request.GoodItemAction == "" || request.DistancePriority == "" {
		respondError(c, http.StatusBadRequest, "All five onboarding answers are required")
		return
	}
	var preferences models.UserPreferences
	var mainGoal, usualBehavior, priorityFactor, goodItemAction, distancePriority pgtype.Text
	err := h.DB.QueryRow(c.Request.Context(),
		`INSERT INTO user_preferences
			(user_id, main_goal, usual_behavior, priority_factor, good_item_action, distance_priority)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (user_id) DO UPDATE SET
			main_goal = EXCLUDED.main_goal,
			usual_behavior = EXCLUDED.usual_behavior,
			priority_factor = EXCLUDED.priority_factor,
			good_item_action = EXCLUDED.good_item_action,
			distance_priority = EXCLUDED.distance_priority,
			updated_at = NOW()
		 RETURNING id, user_id, main_goal, usual_behavior, priority_factor, good_item_action, distance_priority, updated_at`,
		currentUserID(c),
		optionalString(request.MainGoal), optionalString(request.UsualBehavior),
		optionalString(request.PriorityFactor), optionalString(request.GoodItemAction),
		optionalString(request.DistancePriority),
	).Scan(
		&preferences.ID, &preferences.UserID, &mainGoal, &usualBehavior, &priorityFactor,
		&goodItemAction, &distancePriority, &preferences.UpdatedAt,
	)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	preferences.MainGoal = textPointer(mainGoal)
	preferences.UsualBehavior = textPointer(usualBehavior)
	preferences.PriorityFactor = textPointer(priorityFactor)
	preferences.GoodItemAction = textPointer(goodItemAction)
	preferences.DistancePriority = textPointer(distancePriority)
	c.JSON(http.StatusOK, preferences)
}

func textPointer(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}
