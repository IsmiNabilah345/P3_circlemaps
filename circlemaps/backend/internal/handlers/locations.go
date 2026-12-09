package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/circlemaps/backend/internal/models"
)

type nearbyResponse struct {
	Locations []models.Location `json:"locations"`
	Count     int               `json:"count"`
}

// NearbyLocations godoc
// @Summary Search nearby circular economy locations
// @Description Filters by radius using PostGIS geography distance and orders locations by nearest first.
// @Tags Locations
// @Produce json
// @Param lat query number false "Latitude" default(-6.9025)
// @Param lng query number false "Longitude" default(107.6188)
// @Param radius query number false "Radius in kilometers" default(12)
// @Param category query string false "Location category" Enums(All,Donate,Repair,Recycle,Sell)
// @Param item_type query string false "Item type or location tag"
// @Param open_now query boolean false "Only locations marked as open"
// @Param q query string false "Text search"
// @Success 200 {object} nearbyResponse
// @Failure 400 {object} map[string]string
// @Router /api/v1/locations/nearby [get]
func (h *Handler) NearbyLocations(c *gin.Context) {
	lat, err := queryFloat(c, "lat", -6.9025)
	if err != nil || lat < -90 || lat > 90 {
		respondError(c, http.StatusBadRequest, "lat must be a number between -90 and 90")
		return
	}
	lng, err := queryFloat(c, "lng", 107.6188)
	if err != nil || lng < -180 || lng > 180 {
		respondError(c, http.StatusBadRequest, "lng must be a number between -180 and 180")
		return
	}
	radius, err := queryFloat(c, "radius", 12)
	if err != nil || radius <= 0 || radius > 1000 {
		respondError(c, http.StatusBadRequest, "radius must be greater than 0 and no more than 1000 kilometers")
		return
	}
	category := strings.TrimSpace(c.Query("category"))
	if category == "All" {
		category = ""
	}
	if category != "" && category != "Donate" && category != "Repair" && category != "Recycle" && category != "Sell" {
		respondError(c, http.StatusBadRequest, "category must be All, Donate, Repair, Recycle, or Sell")
		return
	}
	openNow, err := queryBool(c, "open_now", false)
	if err != nil {
		respondError(c, http.StatusBadRequest, "open_now must be true or false")
		return
	}
	locations, err := h.nearbyLocations(c.Request.Context(), lat, lng, radius, category, c.Query("item_type"), openNow, c.Query("q"), 100)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, nearbyResponse{Locations: locations, Count: len(locations)})
}

// GetLocation godoc
// @Summary Get a location by ID
// @Tags Locations
// @Produce json
// @Param id path int true "Location ID"
// @Success 200 {object} models.Location
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/v1/locations/{id} [get]
func (h *Handler) GetLocation(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		respondError(c, http.StatusBadRequest, "Location ID must be a positive integer")
		return
	}
	location, err := scanLocation(h.DB.QueryRow(c.Request.Context(),
		`SELECT `+locationColumns("l")+` FROM locations l WHERE l.id = $1`, id,
	))
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, location)
}

func (h *Handler) nearbyLocations(
	ctx context.Context,
	lat, lng, radiusKM float64,
	category, itemType string,
	openNow bool,
	query string,
	limit int,
) ([]models.Location, error) {
	rows, err := h.DB.Query(ctx,
		`SELECT `+locationColumns("l")+`,
			COALESCE(ST_Distance(l.geom, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) / 1000.0::float8, 0::float8)::float8 AS distance_km
		 FROM locations l
		 WHERE ST_DWithin(l.geom, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3 * 1000.0::float8)
		   AND ($4 = '' OR l.category = $4)
		   AND ($5 = '' OR EXISTS (
				SELECT 1 FROM unnest(l.tags) AS tag WHERE tag ILIKE '%' || $5 || '%'
		   ))
		   AND (NOT $6 OR l.is_open)
		   AND ($7 = '' OR l.name ILIKE '%' || $7 || '%' OR l.area ILIKE '%' || $7 || '%'
				OR l.address ILIKE '%' || $7 || '%' OR l.about ILIKE '%' || $7 || '%')
		 ORDER BY distance_km ASC
		 LIMIT $8`,
		lng, lat, radiusKM, category, strings.TrimSpace(itemType), openNow, strings.TrimSpace(query), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	locations := make([]models.Location, 0)
	for rows.Next() {
		location, err := scanLocationWithDistance(rows)
		if err != nil {
			return nil, err
		}
		locations = append(locations, location)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return locations, nil
}

func scanLocationWithDistance(row interface{ Scan(...any) error }) (models.Location, error) {
	var location models.Location
	var area, address, hours, about, imageURL pgtype.Text
	var rating float64
	var distance float64
	err := row.Scan(
		&location.ID, &location.Name, &location.Category, &area, &address, &hours,
		&location.IsOpen, &rating, &location.ReviewsCount, &location.Lat, &location.Lng,
		&location.Tags, &about, &imageURL, &distance,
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
	location.DistanceKM = &distance
	return location, nil
}

func queryFloat(c *gin.Context, key string, fallback float64) (float64, error) {
	value := c.Query(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.ParseFloat(value, 64)
}

func queryBool(c *gin.Context, key string, fallback bool) (bool, error) {
	value := c.Query(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.ParseBool(value)
}
