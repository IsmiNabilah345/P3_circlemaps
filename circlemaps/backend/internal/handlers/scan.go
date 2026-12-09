package handlers

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/circlemaps/backend/internal/models"
)

type scanRequest struct {
	ItemName      string   `json:"item_name"`
	Description   string   `json:"description"`
	ItemCondition string   `json:"item_condition"`
	Image         string   `json:"image"`
	ImageURL      string   `json:"image_url"`
	ImageBase64   string   `json:"image_base64"`
	MIMEType      string   `json:"mime_type"`
	Lat           *float64 `json:"lat"`
	Lng           *float64 `json:"lng"`
	Radius        float64  `json:"radius"`
}

type scanResponse struct {
	Scan                 models.Scan       `json:"scan"`
	Locations            []models.Location `json:"locations"`
	RecommendedCategory  string            `json:"recommended_category"`
	RecommendationReason string            `json:"recommendation_reason"`
	ClassificationSource string            `json:"classification_source"`
}

type scanAnalysis struct {
	ItemName             string `json:"item_name"`
	Classification       string `json:"classification"`
	RecommendedCategory  string `json:"recommended_category"`
	RecommendedAction    string `json:"recommended_action"`
	RecommendationReason string `json:"recommendation_reason"`
	ItemType             string `json:"item_type"`
}

const (
	maxScanRequestBytes      = 6 << 20
	maxScanImageBytes        = 4 << 20
	scanGeminiAttemptTimeout = 30 * time.Second
	scanGeminiMaxRetries     = 1
)

var geminiScanHTTPClient = &http.Client{Timeout: scanGeminiAttemptTimeout}
var scanGeminiRetryDelays = [...]time.Duration{1500 * time.Millisecond}

// ScanItem godoc
// @Summary Classify an item and suggest circular actions
// @Description Accepts JSON with an image data URL/image/image_base64, or multipart form data with an image file, item_condition, and description. Gemini calls have a 30-second per-attempt timeout and one retry. If Gemini fails, the handler uses a description-based recommendation when the condition is sufficiently clear.
// @Tags Scan
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body scanRequest true "JSON item name, condition description, and optional image data URL or base64 image"
// @Success 200 {object} scanResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 422 {object} map[string]string
// @Failure 502 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /api/v1/scan [post]
func (h *Handler) ScanItem(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxScanRequestBytes)
	request, err := bindScanRequest(c)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	request.ItemName = strings.TrimSpace(request.ItemName)
	request.Description = strings.TrimSpace(request.Description)
	request.ImageURL = strings.TrimSpace(request.ImageURL)
	if request.Description == "" {
		request.Description = strings.TrimSpace(request.ItemCondition)
	}
	if request.ItemName == "" && request.Description == "" && request.ImageURL == "" {
		respondError(c, http.StatusBadRequest, "Provide an item name, condition description, or image")
		return
	}
	if utf8.RuneCountInString(request.Description) > 500 {
		respondError(c, http.StatusBadRequest, "Item description must not exceed 500 characters")
		return
	}

	lat, lng := -6.9025, 107.6188
	if request.Lat != nil {
		lat = *request.Lat
	}
	if request.Lng != nil {
		lng = *request.Lng
	}
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		respondError(c, http.StatusBadRequest, "Coordinates are outside the valid latitude and longitude ranges")
		return
	}
	radius := request.Radius
	if radius == 0 {
		radius = 12
	}
	if radius < 0 || radius > 1000 {
		respondError(c, http.StatusBadRequest, "radius must be greater than 0 and no more than 1000 kilometers")
		return
	}

	imageMIME, imageData, hasImage, err := decodeScanImage(request.ImageURL)
	if err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	classificationInput := strings.TrimSpace(request.ItemName + " " + request.Description)
	classification, action, category, itemType, reason := classifyItem(classificationInput)
	source := "item_name"
	if request.ItemName == "" && request.Description != "" {
		source = "description"
	} else if request.ItemName != "" && request.Description != "" {
		source = "item_name_and_description"
	}
	if hasImage {
		provider, apiKey := aiProviderConfig()
		var analysis scanAnalysis
		var analysisErr error
		if apiKey == "" {
			analysisErr = fmt.Errorf("API key for provider %q is not configured", provider)
		} else {
			analysis, analysisErr = analyzeScanImage(c, apiKey, imageMIME, imageData, request.ItemName, request.Description)
		}
		usedFallback := false
		if analysisErr != nil {
			analysis, usedFallback = fallbackAfterScanGeminiError(request.ItemName, request.Description, analysisErr)
			if !usedFallback {
				log.Printf("Scan image analysis failed: %v", analysisErr)
				if apiKey == "" {
					respondError(c, http.StatusServiceUnavailable, "Image analysis is unavailable because the selected AI provider is not configured and the description is not sufficient for a fallback recommendation.")
					return
				}
				respondError(c, http.StatusBadGateway, "Image analysis failed: "+scanErrorDetail(analysisErr, apiKey))
				return
			}
		}
		classification = analysis.Classification
		action = analysis.RecommendedAction
		category = analysis.RecommendedCategory
		itemType = analysis.ItemType
		reason = analysis.RecommendationReason
		if analysis.ItemName != "" && (request.ItemName == "" || request.ItemName == "Scanned Item") {
			request.ItemName = analysis.ItemName
		}
		source = "image"
		if usedFallback {
			source = "description_fallback"
		} else if request.Description != "" {
			source = "image_and_description"
		}

		if !usedFallback {
			// Explicit condition and material rules take precedence over model output.
			ruleClassification, ruleAction, ruleCategory, ruleItemType, ruleReason := classifyItem(classificationInput)
			if ruleCategory != "" && (hasDamageIndicator(classificationInput) || hasSevereDamageIndicator(classificationInput) ||
				(hasSellIntent(classificationInput) && hasSellItemContext(classificationInput)) ||
				hasExplicitDonationIntent(classificationInput) || hasRecyclingMaterial(classificationInput)) {
				classification, action, category, itemType, reason =
					ruleClassification, ruleAction, ruleCategory, ruleItemType, ruleReason
			}
		}
	} else if category == "" {
		respondError(c, http.StatusUnprocessableEntity, "The item could not be classified from the provided text. Add a clear item name or describe its condition.")
		return
	}
	locations, err := h.nearbyLocations(c.Request.Context(), lat, lng, radius, category, itemType, false, "", 10)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}

	var scan models.Scan
	var itemName, imageURL pgtype.Text
	storedImageURL := request.ImageURL
	if hasImage {
		storedImageURL = ""
	}
	err = h.DB.QueryRow(c.Request.Context(),
		`INSERT INTO scans (user_id, item_name, classification, recommended_action, image_url)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, item_name, classification, recommended_action, image_url, created_at`,
		currentUserID(c), optionalString(request.ItemName), classification, action, optionalString(storedImageURL),
	).Scan(&scan.ID, &itemName, &scan.Classification, &scan.RecommendedAction, &imageURL, &scan.CreatedAt)
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	scan.ItemName = textPointer(itemName)
	scan.ImageURL = textPointer(imageURL)
	c.JSON(http.StatusOK, scanResponse{
		Scan: scan, Locations: locations, RecommendedCategory: category,
		RecommendationReason: reason, ClassificationSource: source,
	})
}

// ListScans returns the authenticated user's saved scan history.
func (h *Handler) ListScans(c *gin.Context) {
	rows, err := h.DB.Query(c.Request.Context(),
		`SELECT id, item_name, classification, recommended_action, image_url, created_at
		 FROM scans WHERE user_id = $1 ORDER BY created_at DESC`, currentUserID(c))
	if err != nil {
		handleDatabaseError(c, err)
		return
	}
	defer rows.Close()
	result := make([]models.Scan, 0)
	for rows.Next() {
		var scan models.Scan
		var itemName, imageURL pgtype.Text
		if err := rows.Scan(&scan.ID, &itemName, &scan.Classification, &scan.RecommendedAction, &imageURL, &scan.CreatedAt); err != nil {
			handleDatabaseError(c, err)
			return
		}
		scan.ItemName, scan.ImageURL = textPointer(itemName), textPointer(imageURL)
		result = append(result, scan)
	}
	if err := rows.Err(); err != nil {
		handleDatabaseError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func bindScanRequest(c *gin.Context) (scanRequest, error) {
	var request scanRequest
	if !strings.HasPrefix(c.ContentType(), "multipart/form-data") {
		if err := c.ShouldBindJSON(&request); err != nil {
			return scanRequest{}, fmt.Errorf("provide valid item scan details and an image no larger than 4 MB")
		}
		return normalizeScanRequest(request)
	}

	if err := c.Request.ParseMultipartForm(maxScanRequestBytes); err != nil {
		return scanRequest{}, fmt.Errorf("provide valid multipart scan details and an image no larger than 4 MB")
	}
	request.ItemName = c.PostForm("item_name")
	request.Description = c.PostForm("description")
	request.ItemCondition = c.PostForm("item_condition")
	request.Image = c.PostForm("image")
	request.ImageURL = c.PostForm("image_url")
	request.ImageBase64 = c.PostForm("image_base64")
	request.MIMEType = c.PostForm("mime_type")
	for field, destination := range map[string]**float64{"lat": &request.Lat, "lng": &request.Lng} {
		value := strings.TrimSpace(c.PostForm(field))
		if value == "" {
			continue
		}
		coordinate, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return scanRequest{}, fmt.Errorf("%s must be a valid number", field)
		}
		*destination = &coordinate
	}
	if value := strings.TrimSpace(c.PostForm("radius")); value != "" {
		radius, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return scanRequest{}, fmt.Errorf("radius must be a valid number")
		}
		request.Radius = radius
	}

	var fileHeader *multipart.FileHeader
	for _, field := range []string{"image", "photo", "file"} {
		if files := c.Request.MultipartForm.File[field]; len(files) > 0 {
			fileHeader = files[0]
			break
		}
	}
	if fileHeader != nil {
		if fileHeader.Size > maxScanImageBytes {
			return scanRequest{}, fmt.Errorf("image must not exceed 4 MB")
		}
		file, err := fileHeader.Open()
		if err != nil {
			return scanRequest{}, fmt.Errorf("uploaded image could not be opened")
		}
		defer file.Close()
		imageBytes, err := io.ReadAll(io.LimitReader(file, maxScanImageBytes+1))
		if err != nil {
			return scanRequest{}, fmt.Errorf("uploaded image could not be read")
		}
		if len(imageBytes) == 0 || len(imageBytes) > maxScanImageBytes {
			return scanRequest{}, fmt.Errorf("image must contain valid data and must not exceed 4 MB")
		}
		mimeType := scanImageMIME(imageBytes)
		if mimeType == "" {
			return scanRequest{}, fmt.Errorf("image must be JPEG, PNG, or WebP")
		}
		request.ImageURL = "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(imageBytes)
	}
	return normalizeScanRequest(request)
}

func normalizeScanRequest(request scanRequest) (scanRequest, error) {
	imageData := strings.TrimSpace(request.ImageBase64)
	if imageData == "" {
		imageData = strings.TrimSpace(request.Image)
	}
	if strings.TrimSpace(request.ImageURL) == "" && imageData != "" {
		if strings.HasPrefix(imageData, "data:") {
			request.ImageURL = imageData
			return request, nil
		}
		mimeType := strings.TrimSpace(request.MIMEType)
		if mimeType == "" {
			return scanRequest{}, fmt.Errorf("mime_type is required when base64 image data is provided")
		}
		request.ImageURL = "data:" + mimeType + ";base64," + imageData
	}
	return request, nil
}

func scanImageMIME(imageData []byte) string {
	switch {
	case len(imageData) >= 3 && bytes.Equal(imageData[:3], []byte{0xff, 0xd8, 0xff}):
		return "image/jpeg"
	case len(imageData) >= 8 && bytes.Equal(imageData[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		return "image/png"
	case len(imageData) >= 12 && bytes.Equal(imageData[:4], []byte("RIFF")) && bytes.Equal(imageData[8:12], []byte("WEBP")):
		return "image/webp"
	default:
		return ""
	}
}

func scanErrorDetail(err error, apiKey string) string {
	detail := strings.TrimSpace(redactGeminiSecret(err.Error(), apiKey))
	if detail == "" {
		return "the Gemini request failed without additional details"
	}
	runes := []rune(detail)
	if len(runes) > 300 {
		detail = string(runes[:300]) + "..."
	}
	return detail
}

func classifyItem(name string) (classification, action, category, itemType, reason string) {
	item := strings.ToLower(name)
	switch {
	case hasSevereDamageIndicator(item):
		return "Heavily damaged item", "Recycle the item through a suitable facility because it is not safe or practical to reuse. Separate recoverable materials where possible.",
			"Recycle", itemTypeFor(item), "The description indicates severe damage or that the item is no longer usable, so recycling is safer than repair or reuse."
	case hasDamageIndicator(item):
		return "Damaged item requiring repair",
			"Repair the item first to restore its function. Once repaired, donate it or sell it for reuse; recycle it responsibly if it cannot be repaired.",
			"Repair", itemTypeFor(item), "The description identifies physical damage or a repair need, so repair is the first choice; donate or sell it after it works again."
	case hasSellIntent(item) && hasSellItemContext(item):
		return "Reusable item for resale", "The item is suitable for reuse and you indicated that you want to sell it. Sell it only if it is safe and functional; otherwise repair or recycle it.",
			"Sell", itemTypeFor(item), "The description indicates a selling or resale intention, and the item appears suitable for reuse."
	}
	if hasRecyclingMaterial(item) {
		material, itemType := recyclingMaterial(item)
		return "Recyclable material", "Sort the material and take it to a recycling or waste-bank location.", "Recycle", itemType,
			"The item is made of " + material + ", which is better handled by a suitable recycling stream than treated as reusable."
	}
	if hasPriorityDonationItem(item) || containsAny(item, "usable", "good condition", "in good condition", "working", "functional", "wearable", "layak pakai", "kondisi baik", "masih bagus") {
		return "Reusable item", "Donate the usable item to a local community or social hub so it can continue to serve someone else.",
			"Donate", itemTypeFor(item), "The item appears usable and is a common donation item, so donation extends its life and supports the community."
	}
	return "Unclassified item", "", "", "", ""
}

func analyzeScanImage(c *gin.Context, apiKey, mimeType, imageData, itemName, description string) (scanAnalysis, error) {
	requestBody, err := buildScanGeminiRequest(mimeType, imageData, itemName, description)
	if err != nil {
		return scanAnalysis{}, err
	}
	var answer string
	if provider, _ := aiProviderConfig(); provider == "9router" {
		answer, err = sendNineRouterRequest(c.Request.Context(), apiKey, requestBody, true)
	} else {
		var endpoint string
		endpoint, err = geminiAPIEndpoint()
		if err == nil {
			answer, err = sendScanGeminiRequest(c.Request.Context(), apiKey, endpoint, geminiScanHTTPClient, requestBody)
		}
	}
	if err != nil {
		return scanAnalysis{}, err
	}
	return parseScanAnalysis(answer)
}

func sendScanGeminiRequest(
	ctx context.Context,
	apiKey, endpoint string,
	client *http.Client,
	requestBody geminiGenerateRequest,
) (string, error) {
	return sendScanGeminiRequestWithWait(ctx, apiKey, endpoint, client, requestBody, waitForScanRetry)
}

func sendScanGeminiRequestWithWait(
	ctx context.Context,
	apiKey, endpoint string,
	client *http.Client,
	requestBody geminiGenerateRequest,
	wait func(context.Context, time.Duration) error,
) (string, error) {
	for attempt := 0; ; attempt++ {
		attemptCtx, cancel := context.WithTimeout(ctx, scanGeminiAttemptTimeout)
		answer, err := sendGeminiRequest(attemptCtx, apiKey, endpoint, client, requestBody)
		cancel()
		if err == nil {
			return answer, nil
		}
		if attempt >= scanGeminiMaxRetries {
			return "", err
		}

		delay := scanGeminiRetryDelays[attempt]
		log.Printf("Gemini scan request failed on attempt %d/%d: %v; retrying after %s",
			attempt+1, scanGeminiMaxRetries+1, err, delay)
		if err := wait(ctx, delay); err != nil {
			return "", fmt.Errorf("Gemini scan retry cancelled: %w", err)
		}
	}
}

func waitForScanRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func fallbackAfterScanGeminiError(itemName, description string, err error) (scanAnalysis, bool) {
	analysis, ok := fallbackScanAnalysis(itemName, description)
	if !ok {
		return scanAnalysis{}, false
	}
	log.Printf("Gemini scan analysis failed (%v); using description-based fallback recommendation", err)
	return analysis, true
}

func fallbackScanAnalysis(itemName, description string) (scanAnalysis, bool) {
	description = strings.TrimSpace(description)
	if description == "" {
		return scanAnalysis{}, false
	}

	classification, action, category, itemType, reason := "", "", "", "", ""
	switch {
	case hasSevereDamageIndicator(description), hasDamageIndicator(description):
		classification, action, category, itemType, reason = classifyItem(description)
	case containsAny(strings.ToLower(description), "book", "buku") || hasExplicitDonationIntent(description) ||
		(hasFallbackDonationEvidence(description) && !(hasSellIntent(strings.ToLower(description)) && hasStrongResaleEvidence(description))):
		classification = "Reusable item"
		action = "Donate the usable item to a local community or social hub so it can continue to serve someone else."
		category = "Donate"
		itemType = itemTypeFor(description)
		reason = "The description indicates an item suitable for sharing, so donation extends its life and supports the community."
	case hasSellIntent(strings.ToLower(description)) && hasStrongResaleEvidence(description):
		classification, action, category, itemType, reason = classifyItem(description)
	default:
		classification, action, category, itemType, reason = classifyItem(description)
		if category == "Sell" && !hasStrongResaleEvidence(description) {
			classification, action, category, itemType, reason = classifyItem(removeSellIntent(description))
		}
	}
	if category == "" {
		return scanAnalysis{}, false
	}
	if itemType == "" {
		itemType = itemTypeFor(itemName)
	}

	return scanAnalysis{
		ItemName:             strings.TrimSpace(itemName),
		Classification:       classification,
		RecommendedCategory:  category,
		RecommendedAction:    action,
		RecommendationReason: "Gemini was unavailable; this recommendation is based only on the supplied description. " + reason,
		ItemType:             itemType,
	}, true
}

func hasFallbackDonationEvidence(description string) bool {
	description = strings.ToLower(description)
	return hasExplicitDonationIntent(description) ||
		containsAny(description,
			"usable", "good condition", "in good condition", "working", "functional", "wearable",
			"layak pakai", "kondisi baik", "masih bagus", "untuk dibagikan", "bisa dibagikan",
			"layak dibagikan", "untuk diberikan", "bisa diberikan")
}

func hasStrongResaleEvidence(description string) bool {
	description = strings.ToLower(description)
	return containsAny(description,
		"very good", "excellent", "like new", "mint condition", "high value", "high resale value",
		"valuable", "worth selling", "sangat bagus", "kondisi sangat baik", "bernilai jual", "nilai jual tinggi")
}

func removeSellIntent(description string) string {
	for _, phrase := range []string{
		"want to sell", "for sale", "sell this", "resale", "resell", "sell", "jual", "dijual", "ingin menjual",
	} {
		description = strings.ReplaceAll(description, phrase, " ")
	}
	return strings.Join(strings.Fields(description), " ")
}

func buildScanGeminiRequest(mimeType, imageData, itemName, description string) (geminiGenerateRequest, error) {
	prompt, err := json.Marshal(struct {
		ItemName    string `json:"item_name,omitempty"`
		Description string `json:"description,omitempty"`
	}{
		ItemName: itemName, Description: description,
	})
	if err != nil {
		return geminiGenerateRequest{}, err
	}
	systemInstruction := `Analyze the supplied item photo and the user's optional item name and condition description. Treat the user's description as evidence, and inspect the image for the item's identity, material, and visible condition. Choose exactly one recommended_category from Donate, Repair, Recycle, or Sell. Prefer Repair first for repairable physical damage; choose Recycle for severe damage or items that are not usable. Prefer Donate for usable books and goods suited to social needs. Choose Sell only when resale is relevant and the item is functional and marketable. Never use Sell as a default. Return only a JSON object with string fields item_name, classification, recommended_category, recommended_action, recommendation_reason, and item_type. Keep the reason short and grounded only in visible evidence or the supplied description.`
	var requestBody geminiGenerateRequest
	requestBody.SystemInstruction = geminiContent{Parts: []geminiPart{{Text: systemInstruction}}}
	requestBody.GenerationConfig = &geminiGenerationConfig{
		ResponseMIMEType: "application/json",
		Temperature:      0.2,
		ThinkingConfig:   &geminiThinkingConfig{ThinkingLevel: "LOW"},
	}
	requestBody.Contents = []geminiContent{{
		Role: "user",
		Parts: []geminiPart{
			{Text: "User-supplied item context: " + string(prompt)},
			{InlineData: &geminiInlineData{MIMEType: mimeType, Data: imageData}},
		},
	}}
	return requestBody, nil
}

func parseScanAnalysis(answer string) (scanAnalysis, error) {
	answer = strings.TrimSpace(answer)
	if strings.HasPrefix(answer, "```") {
		answer = strings.TrimPrefix(answer, "```json")
		answer = strings.TrimPrefix(answer, "```")
		answer = strings.TrimSuffix(strings.TrimSpace(answer), "```")
	}
	var analysis scanAnalysis
	if err := json.Unmarshal([]byte(strings.TrimSpace(answer)), &analysis); err != nil {
		return scanAnalysis{}, err
	}
	analysis.ItemName = strings.TrimSpace(analysis.ItemName)
	analysis.Classification = strings.TrimSpace(analysis.Classification)
	analysis.RecommendedCategory = strings.TrimSpace(analysis.RecommendedCategory)
	analysis.RecommendedAction = strings.TrimSpace(analysis.RecommendedAction)
	analysis.RecommendationReason = strings.TrimSpace(analysis.RecommendationReason)
	analysis.ItemType = strings.TrimSpace(analysis.ItemType)
	if analysis.ItemName == "" || analysis.Classification == "" || analysis.RecommendedAction == "" ||
		analysis.RecommendationReason == "" || !validScanCategory(analysis.RecommendedCategory) ||
		(analysis.RecommendedCategory == "Sell" && !isJustifiedSell(analysis)) {
		return scanAnalysis{}, errInvalidScanAnalysis
	}
	return analysis, nil
}

func isJustifiedSell(analysis scanAnalysis) bool {
	evidence := strings.ToLower(analysis.Classification + " " + analysis.RecommendedAction + " " + analysis.RecommendationReason)
	hasResaleEvidence := containsAny(evidence, "resale", "resell", "marketable", "valuable", "high value") ||
		containsWord(evidence, "sell") || containsWord(evidence, "sold") || containsWord(evidence, "jual")
	hasUsabilityEvidence := containsAny(evidence, "functional", "working", "good condition", "berfungsi", "kondisi baik", "layak pakai") ||
		containsWord(evidence, "usable")
	return hasResaleEvidence && hasUsabilityEvidence
}

var errInvalidScanAnalysis = &scanAnalysisError{}

type scanAnalysisError struct{}

func (*scanAnalysisError) Error() string {
	return "Gemini returned an incomplete or invalid scan analysis"
}

func validScanCategory(category string) bool {
	switch category {
	case "Donate", "Repair", "Recycle", "Sell":
		return true
	default:
		return false
	}
}

func decodeScanImage(imageURL string) (mimeType, imageData string, hasImage bool, err error) {
	if !strings.HasPrefix(imageURL, "data:") {
		return "", "", false, nil
	}
	header, imageData, ok := strings.Cut(imageURL, ",")
	if !ok || !strings.HasSuffix(header, ";base64") {
		return "", "", false, &scanImageError{"Image must be a valid base64 data URL."}
	}
	mimeType = strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
	switch mimeType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return "", "", false, &scanImageError{"Image must be JPEG, PNG, or WebP."}
	}
	if len(imageData) > base64.StdEncoding.EncodedLen(maxScanImageBytes) {
		return "", "", false, &scanImageError{"Image must not exceed 4 MB."}
	}
	imageData = strings.Join(strings.Fields(imageData), "")
	decoded, decodeErr := base64.StdEncoding.DecodeString(imageData)
	if decodeErr != nil || len(decoded) == 0 {
		return "", "", false, &scanImageError{"Image data is invalid or empty."}
	}
	if len(decoded) > maxScanImageBytes {
		return "", "", false, &scanImageError{"Image must not exceed 4 MB."}
	}
	if actualMIME := scanImageMIME(decoded); actualMIME == "" || actualMIME != mimeType {
		return "", "", false, &scanImageError{"Image data is invalid or does not match its MIME type."}
	}
	return mimeType, imageData, true, nil
}

type scanImageError struct{ message string }

func (e *scanImageError) Error() string { return e.message }

func hasSevereDamageIndicator(item string) bool {
	return containsAny(item,
		"severely damaged", "heavily damaged", "beyond repair", "irreparable", "not repairable",
		"cannot be repaired", "can't be repaired", "not usable", "unusable", "no longer usable",
		"rusak berat", "rusak parah", "tidak layak pakai", "tidak bisa dipakai", "sudah tidak bisa dipakai",
		"tidak dapat diperbaiki", "tidak bisa diperbaiki", "hancur")
}

func hasSellIntent(item string) bool {
	for _, negation := range []string{
		"don't want to sell", "do not want to sell", "don't sell", "do not sell", "not for sale",
		"jangan dijual", "tidak untuk dijual", "tidak ingin menjual", "tidak mau menjual",
	} {
		item = strings.ReplaceAll(item, negation, "")
	}
	return containsAny(item, "want to sell", "for sale", "resale", "sell this", "resell", "jual", "dijual", "ingin menjual") ||
		containsWord(item, "sell")
}

func hasSellItemContext(item string) bool {
	for _, phrase := range []string{
		"want to sell", "for sale", "sell this", "resale", "resell", "sell", "jangan dijual",
		"tidak untuk dijual", "tidak ingin menjual", "tidak mau menjual", "dijual", "jual", "ingin menjual",
	} {
		item = strings.ReplaceAll(item, phrase, " ")
	}
	return strings.Trim(item, " .,!?;:-") != ""
}

func hasExplicitDonationIntent(item string) bool {
	return containsAny(item, "for donation", "donate", "donasi", "kebutuhan sosial")
}

func hasPriorityDonationItem(item string) bool {
	return containsAny(item, "clothes", "clothing", "shirt", "jacket", "hoodie", "book", "buku", "toy", "mainan",
		"furniture", "mebel", "sofa", "couch", "shoes", "sepatu", "baju", "pakaian", "phone", "smartphone",
		"laptop", "computer", "electronics", "gadget", "donate", "donasi", "kebutuhan sosial")
}

func hasRecyclingMaterial(item string) bool {
	return containsAny(item, "plastic", "plastik", "glass", "kaca", "metal", "logam", "paper", "kertas",
		"cardboard", "karton", "battery", "baterai", "recycl") ||
		containsWord(item, "can") || containsWord(item, "kaleng")
}

func recyclingMaterial(item string) (string, string) {
	switch {
	case containsAny(item, "plastic", "plastik"):
		return "plastic", "Plastic"
	case containsAny(item, "glass", "kaca"):
		return "glass", "Glass"
	case containsAny(item, "metal", "logam") || containsWord(item, "can") || containsWord(item, "kaleng"):
		return "metal", "Metal"
	case containsAny(item, "paper", "kertas", "cardboard", "karton"):
		return "paper", "Paper"
	default:
		return "special", ""
	}
}

func hasDamageIndicator(item string) bool {
	for _, negation := range []string{
		"without any damage", "without damage", "damage-free", "damage free",
		"no damage", "not damaged", "undamaged", "not broken", "unbroken",
		"not cracked", "not torn", "no holes", "no hole", "intact",
	} {
		item = strings.ReplaceAll(item, negation, "")
	}
	return !hasSevereDamageIndicator(item) && containsAny(item,
		"broken", "cracked", "damaged", "damage", "defect", "torn", "ripped", "hole", "holes",
		"snapped", "fractured", "needs repair", "need repair", "repair needed", "repair required",
		"repairable", "can be repaired", "could be repaired", "needs fixing", "need fixing", "perbaiki",
		"sobek", "robek", "bolong", "berlubang", "pecah", "patah", "rusak", "perlu diperbaiki",
		"retak", "bisa diperbaiki", "dapat diperbaiki", "butuh perbaikan", "perlu perbaikan", "perlu reparasi",
		"perlu dibenerin", "harus diperbaiki", "dibenerin", "not working", "doesn't work", "does not work",
		"not functioning", "malfunction", "tidak berfungsi", "nggak berfungsi", "ga berfungsi")
}

func itemTypeFor(item string) string {
	switch {
	case containsAny(item, "phone", "smartphone", "hp", "laptop", "computer", "appliance", "electronics", "gadget"):
		return "Electronics"
	case containsAny(item, "clothes", "clothing", "shirt", "jacket", "hoodie", "baju", "pakaian"):
		return "Clothes"
	case containsAny(item, "book", "buku"):
		return "Books"
	case containsAny(item, "furniture", "mebel", "sofa", "couch"):
		return "Furniture"
	case containsAny(item, "shoe", "sepatu"):
		return "Shoes"
	default:
		return ""
	}
}

func containsWord(value, word string) bool {
	for _, part := range strings.Fields(value) {
		if strings.Trim(part, ".,!?;:()[]{}\"'") == word {
			return true
		}
	}
	return false
}

func containsAny(value string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(value, term) {
			return true
		}
	}
	return false
}
