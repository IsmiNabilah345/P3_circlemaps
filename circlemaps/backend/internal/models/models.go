package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID `json:"id"`
	FullName       string    `json:"full_name"`
	Username       string    `json:"username"`
	Email          string    `json:"email"`
	Phone          *string   `json:"phone,omitempty"`
	Bio            *string   `json:"bio,omitempty"`
	MembershipTier string    `json:"membership_tier"`
	CircularScore  int       `json:"circular_score"`
	CreatedAt      time.Time `json:"created_at"`
}

type UserPreferences struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"user_id"`
	MainGoal         *string   `json:"main_goal,omitempty"`
	UsualBehavior    *string   `json:"usual_behavior,omitempty"`
	PriorityFactor   *string   `json:"priority_factor,omitempty"`
	GoodItemAction   *string   `json:"good_item_action,omitempty"`
	DistancePriority *string   `json:"distance_priority,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Location struct {
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	Area         *string  `json:"area,omitempty"`
	Address      *string  `json:"address,omitempty"`
	Hours        *string  `json:"hours,omitempty"`
	IsOpen       bool     `json:"is_open"`
	Rating       *float64 `json:"rating,omitempty"`
	ReviewsCount int      `json:"reviews_count"`
	Lat          float64  `json:"lat"`
	Lng          float64  `json:"lng"`
	Tags         []string `json:"tags"`
	About        *string  `json:"about,omitempty"`
	ImageURL     *string  `json:"image_url,omitempty"`
	DistanceKM   *float64 `json:"distance_km,omitempty"`
}

type Activity struct {
	ID                uuid.UUID `json:"id"`
	UserID            uuid.UUID `json:"user_id"`
	LocationID        int       `json:"location_id"`
	ItemName          string    `json:"item_name"`
	RecommendedAction *string   `json:"recommended_action,omitempty"`
	Status            string    `json:"status"`
	WasteDivertedKG   float64   `json:"waste_diverted_kg"`
	CO2SavedKG        float64   `json:"co2_saved_kg"`
	ImageURL          *string   `json:"image_url,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

type SavedPlace struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Location  Location  `json:"location"`
	CreatedAt time.Time `json:"created_at"`
}

type Notification struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Category  string    `json:"category"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

type Scan struct {
	ID                uuid.UUID `json:"id"`
	ItemName          *string   `json:"item_name,omitempty"`
	Classification    string    `json:"classification"`
	RecommendedAction string    `json:"recommended_action"`
	ImageURL          *string   `json:"image_url,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

type WeeklyProgress struct {
	Date    string `json:"date"`
	Scans   int    `json:"scans"`
	Actions int    `json:"actions"`
}
