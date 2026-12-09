package handlers

import (
	"net/http"

	"github.com/circlemaps/backend/internal/models"
	"github.com/gin-gonic/gin"
)

// ListNotifications godoc
// @Summary List notifications
// @Tags Notifications
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Notification
// @Failure 401 {object} map[string]string
// @Router /api/v1/notifications [get]
func (h *Handler) ListNotifications(c *gin.Context) {
	rows, err := h.DB.Query(c.Request.Context(),
		`SELECT id, user_id, category, title, message, is_read, created_at
		 FROM notifications WHERE user_id = $1 ORDER BY created_at DESC`,
		currentUserID(c),
	)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	defer rows.Close()
	notifications := make([]models.Notification, 0)
	for rows.Next() {
		var notification models.Notification
		if err := rows.Scan(
			&notification.ID, &notification.UserID, &notification.Category,
			&notification.Title, &notification.Message, &notification.IsRead, &notification.CreatedAt,
		); err != nil {
			handleDatabaseError(c, err)
			return
		}
		notifications = append(notifications, notification)
	}
	if err := rows.Err(); err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, notifications)
}

// ReadAllNotifications godoc
// @Summary Mark all notifications as read
// @Tags Notifications
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]int
// @Failure 401 {object} map[string]string
// @Router /api/v1/notifications/read-all [patch]
func (h *Handler) ReadAllNotifications(c *gin.Context) {
	tag, err := h.DB.Exec(c.Request.Context(),
		`UPDATE notifications SET is_read = TRUE WHERE user_id = $1 AND is_read = FALSE`,
		currentUserID(c),
	)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated_count": tag.RowsAffected()})
}
