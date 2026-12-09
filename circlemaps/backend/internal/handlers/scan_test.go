package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestClassifyItem(t *testing.T) {
	tests := []struct {
		name               string
		input              string
		wantClassification string
		wantCategory       string
		wantItemType       string
	}{
		{
			name:               "repairable electronics",
			input:              "broken laptop",
			wantClassification: "Damaged item requiring repair",
			wantCategory:       "Repair",
			wantItemType:       "Electronics",
		},
		{
			name:               "damaged clothing takes priority over reusable classification",
			input:              "sobek hoodie",
			wantClassification: "Damaged item requiring repair",
			wantCategory:       "Repair",
			wantItemType:       "Clothes",
		},
		{
			name:               "torn sofa is repaired before resale",
			input:              "sofa sobek",
			wantClassification: "Damaged item requiring repair",
			wantCategory:       "Repair",
			wantItemType:       "Furniture",
		},
		{
			name:               "broken recyclable material takes priority",
			input:              "pecah glass bottle",
			wantClassification: "Damaged item requiring repair",
			wantCategory:       "Repair",
		},
		{
			name:               "no damage does not trigger repair",
			input:              "clothes in good condition with no damage",
			wantClassification: "Reusable item",
			wantCategory:       "Donate",
			wantItemType:       "Clothes",
		},
		{
			name:               "severe damage is recycled rather than repaired",
			input:              "laptop rusak berat dan tidak layak pakai",
			wantClassification: "Heavily damaged item",
			wantCategory:       "Recycle",
			wantItemType:       "Electronics",
		},
		{
			name:               "nonfunctional item is repaired first",
			input:              "hp tidak berfungsi",
			wantClassification: "Damaged item requiring repair",
			wantCategory:       "Repair",
			wantItemType:       "Electronics",
		},
		{
			name:               "repair description wins over the word can in recyclable rules",
			input:              "clothes can be repaired",
			wantClassification: "Damaged item requiring repair",
			wantCategory:       "Repair",
			wantItemType:       "Clothes",
		},
		{
			name:               "metal can remains recyclable",
			input:              "metal can",
			wantClassification: "Recyclable material",
			wantCategory:       "Recycle",
			wantItemType:       "Metal",
		},
		{
			name:               "recyclable material",
			input:              "plastic bottle",
			wantClassification: "Recyclable material",
			wantCategory:       "Recycle",
			wantItemType:       "Plastic",
		},
		{
			name:               "donatable books use seeded location tags",
			input:              "books",
			wantClassification: "Reusable item",
			wantCategory:       "Donate",
			wantItemType:       "Books",
		},
		{
			name:               "unknown item is not assigned a default action",
			input:              "unusual household object",
			wantClassification: "Unclassified item",
		},
		{
			name:               "sell alone is not treated as an item",
			input:              "sell",
			wantClassification: "Unclassified item",
		},
		{
			name:               "resale is selected only when requested",
			input:              "good condition jacket, want to sell",
			wantClassification: "Reusable item for resale",
			wantCategory:       "Sell",
			wantItemType:       "Clothes",
		},
		{
			name:               "good books are donated by default",
			input:              "used books in good condition",
			wantClassification: "Reusable item",
			wantCategory:       "Donate",
			wantItemType:       "Books",
		},
		{
			name:               "Indonesian books are donated by default",
			input:              "buku bekas",
			wantClassification: "Reusable item",
			wantCategory:       "Donate",
			wantItemType:       "Books",
		},
		{
			name:               "negated selling intention does not recommend sell",
			input:              "buku, tidak ingin menjual",
			wantClassification: "Reusable item",
			wantCategory:       "Donate",
			wantItemType:       "Books",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			classification, _, category, itemType, _ := classifyItem(test.input)
			if classification != test.wantClassification {
				t.Errorf("classification = %q, want %q", classification, test.wantClassification)
			}
			if category != test.wantCategory {
				t.Errorf("category = %q, want %q", category, test.wantCategory)
			}
			if itemType != test.wantItemType {
				t.Errorf("item type = %q, want %q", itemType, test.wantItemType)
			}
		})
	}
}

func TestClassifyDamagedItemSuggestsNextSteps(t *testing.T) {
	_, action, category, _, reason := classifyItem("laptop rusak")
	if category != "Repair" {
		t.Fatalf("category = %q, want Repair", category)
	}
	for _, nextStep := range []string{"Repair the item first", "donate it", "sell it"} {
		if !strings.Contains(action, nextStep) {
			t.Errorf("action %q does not include %q", action, nextStep)
		}
	}
	if !strings.Contains(reason, "damage") {
		t.Errorf("reason %q should explain the damage-based recommendation", reason)
	}
}

func TestDecodeScanImage(t *testing.T) {
	mimeType, imageData, hasImage, err := decodeScanImage("data:image/png;base64,iVBORw0KGgo=")
	if err != nil {
		t.Fatal(err)
	}
	if mimeType != "image/png" || imageData != "iVBORw0KGgo=" || !hasImage {
		t.Errorf("decodeScanImage() = (%q, %q, %t), want image/png, encoded image data, true", mimeType, imageData, hasImage)
	}

	for _, invalid := range []string{
		"data:image/svg+xml;base64,PHN2Zz4=",
		"data:image/jpeg;base64,not-base64",
		"data:image/jpeg;base64,iVBORw0KGgo=",
	} {
		if _, _, _, err := decodeScanImage(invalid); err == nil {
			t.Errorf("decodeScanImage(%q) error = nil, want validation error", invalid)
		}
	}
}

func TestBindScanRequestAcceptsMultipartImageAndItemCondition(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("item_name", "hoodie"); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("item_condition", "sobek di bagian lengan"); err != nil {
		t.Fatal(err)
	}
	image, err := writer.CreateFormFile("image", "hoodie.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := image.Write([]byte{0xff, 0xd8, 0xff, 0xe0, 0x00}); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/api/v1/scan", &body)
	context.Request.Header.Set("Content-Type", writer.FormDataContentType())

	request, err := bindScanRequest(context)
	if err != nil {
		t.Fatal(err)
	}
	if request.ItemName != "hoodie" || request.ItemCondition != "sobek di bagian lengan" {
		t.Errorf("multipart fields = %#v, want item name and condition", request)
	}
	mimeType, _, hasImage, err := decodeScanImage(request.ImageURL)
	if err != nil || !hasImage || mimeType != "image/jpeg" {
		t.Errorf("multipart image decoded as (%q, %t, %v), want image/jpeg, true, nil", mimeType, hasImage, err)
	}
}

func TestBindScanRequestAcceptsJSONBase64Image(t *testing.T) {
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/api/v1/scan",
		strings.NewReader(`{"item_condition":"sobek di bagian lengan","image_base64":"iVBORw0KGgo=","mime_type":"image/png"}`))
	context.Request.Header.Set("Content-Type", "application/json")

	request, err := bindScanRequest(context)
	if err != nil {
		t.Fatal(err)
	}
	mimeType, _, hasImage, err := decodeScanImage(request.ImageURL)
	if err != nil || !hasImage || mimeType != "image/png" {
		t.Errorf("JSON image decoded as (%q, %t, %v), want image/png, true, nil", mimeType, hasImage, err)
	}
}

func TestBindScanRequestAcceptsJSONImageDataURL(t *testing.T) {
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/api/v1/scan",
		strings.NewReader(`{"image":"data:image/png;base64,iVBORw0KGgo="}`))
	context.Request.Header.Set("Content-Type", "application/json")

	request, err := bindScanRequest(context)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, hasImage, err := decodeScanImage(request.ImageURL); err != nil || !hasImage {
		t.Errorf("JSON image field failed to decode: hasImage=%t, err=%v", hasImage, err)
	}
}

func TestBuildScanGeminiRequestIncludesPhotoAndDescription(t *testing.T) {
	request, err := buildScanGeminiRequest("image/jpeg", "aGVsbG8=", "book.jpg", "sobek di sampul")
	if err != nil {
		t.Fatal(err)
	}
	if len(request.Contents) != 1 || len(request.Contents[0].Parts) != 2 {
		t.Fatalf("request contents = %#v, want text context and image parts", request.Contents)
	}
	if request.GenerationConfig == nil || request.GenerationConfig.ResponseMIMEType != "application/json" ||
		request.GenerationConfig.Temperature != 0.2 || request.GenerationConfig.ThinkingConfig == nil ||
		request.GenerationConfig.ThinkingConfig.ThinkingLevel != "LOW" {
		t.Errorf("generation config = %#v, want JSON output mode, temperature 0.2, and LOW thinking", request.GenerationConfig)
	}
	if request.Contents[0].Parts[1].InlineData == nil ||
		request.Contents[0].Parts[1].InlineData.MIMEType != "image/jpeg" ||
		request.Contents[0].Parts[1].InlineData.Data != "aGVsbG8=" {
		t.Errorf("image part = %#v, want original JPEG data", request.Contents[0].Parts[1])
	}
	if !strings.Contains(request.Contents[0].Parts[0].Text, "sobek di sampul") {
		t.Errorf("text prompt %q does not include the user description", request.Contents[0].Parts[0].Text)
	}
	encodedRequest, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encodedRequest), `"inline_data":{"mime_type":"image/jpeg","data":"aGVsbG8="}`) ||
		strings.Contains(string(encodedRequest), "data:image/jpeg;base64,") ||
		!strings.Contains(string(encodedRequest), `"temperature":0.2`) ||
		!strings.Contains(string(encodedRequest), `"thinkingConfig":{"thinkingLevel":"LOW"}`) {
		t.Errorf("Gemini request JSON does not contain clean inline image data and low-latency generation settings: %s", encodedRequest)
	}
}

func TestScanGeminiAttemptTimeoutAndRetryLimit(t *testing.T) {
	if scanGeminiAttemptTimeout != 30*time.Second {
		t.Errorf("scan attempt timeout = %s, want 30s", scanGeminiAttemptTimeout)
	}
	if geminiScanHTTPClient.Timeout != 15*time.Second {
		t.Errorf("scan HTTP client timeout = %s, want 30s", geminiScanHTTPClient.Timeout)
	}
	if scanGeminiMaxRetries != 1 || len(scanGeminiRetryDelays) != 1 {
		t.Errorf("scan retry limit/delays = %d/%d, want 1/1", scanGeminiMaxRetries, len(scanGeminiRetryDelays))
	}
}

func TestSendScanGeminiRequestRetries429Once(t *testing.T) {
	statuses := []int{http.StatusTooManyRequests, http.StatusOK}
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		status := statuses[attempts]
		attempts++
		w.WriteHeader(status)
		if status == http.StatusOK {
			_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"analysis"}]}}]}`))
		}
	}))
	defer server.Close()

	var delays []time.Duration
	answer, err := sendScanGeminiRequestWithWait(
		context.Background(), "test-key", server.URL, server.Client(), geminiGenerateRequest{},
		func(_ context.Context, delay time.Duration) error {
			delays = append(delays, delay)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("sendScanGeminiRequestWithWait() error = %v, want success", err)
	}
	if answer != "analysis" {
		t.Errorf("answer = %q, want analysis", answer)
	}
	if attempts != 2 {
		t.Errorf("request attempts = %d, want 2", attempts)
	}
	wantDelays := []time.Duration{1500 * time.Millisecond}
	if len(delays) != len(wantDelays) {
		t.Fatalf("retry delays = %v, want %v", delays, wantDelays)
	}
	for i := range wantDelays {
		if delays[i] != wantDelays[i] {
			t.Errorf("retry delay %d = %s, want %s", i+1, delays[i], wantDelays[i])
		}
	}
}

func TestSendScanGeminiRequestRetriesAnyHTTPFailureOnlyOnce(t *testing.T) {
	tests := []struct {
		name            string
		status          int
		wantAttempts    int
		wantRetryDelays int
	}{
		{name: "unavailable", status: http.StatusServiceUnavailable, wantAttempts: 2, wantRetryDelays: 1},
		{name: "other HTTP failure", status: http.StatusForbidden, wantAttempts: 2, wantRetryDelays: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			attempts := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				attempts++
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(`{"error":{"message":"provider failure"}}`))
			}))
			defer server.Close()

			retryDelays := 0
			_, err := sendScanGeminiRequestWithWait(
				context.Background(), "test-key", server.URL, server.Client(), geminiGenerateRequest{},
				func(_ context.Context, _ time.Duration) error {
					retryDelays++
					return nil
				},
			)
			if err == nil {
				t.Fatal("sendScanGeminiRequestWithWait() error = nil, want provider error")
			}
			if attempts != test.wantAttempts || retryDelays != test.wantRetryDelays {
				t.Errorf("attempts/retry delays = %d/%d, want %d/%d",
					attempts, retryDelays, test.wantAttempts, test.wantRetryDelays)
			}
		})
	}
}

func TestFallbackAfterScanGeminiErrorHandlesAllFailureTypes(t *testing.T) {
	failures := []error{
		errors.New("context deadline exceeded"),
		errors.New("connection reset by peer"),
		&geminiAPIError{statusCode: http.StatusServiceUnavailable, message: "HTTP 503"},
		&geminiAPIError{statusCode: http.StatusTooManyRequests, message: "HTTP 429"},
		&geminiAPIError{statusCode: http.StatusBadRequest, message: "HTTP 400"},
	}
	for _, failure := range failures {
		analysis, ok := fallbackAfterScanGeminiError("", "buku bekas masih bagus", failure)
		if !ok {
			t.Errorf("fallbackAfterScanGeminiError(%v) returned false for a classifiable description", failure)
			continue
		}
		if analysis.RecommendedCategory != "Donate" {
			t.Errorf("fallback category for %v = %q, want Donate", failure, analysis.RecommendedCategory)
		}
	}
}

func TestFallbackScanAnalysisUsesDescriptionRules(t *testing.T) {
	tests := []struct {
		name               string
		itemName           string
		description        string
		wantCategory       string
		wantClassification string
		wantFallback       bool
	}{
		{name: "repairable damage", description: "sofa sobek", wantCategory: "Repair", wantClassification: "Damaged item requiring repair", wantFallback: true},
		{name: "repair request", description: "perbaiki meja yang rusak", wantCategory: "Repair", wantClassification: "Damaged item requiring repair", wantFallback: true},
		{name: "severe damage", description: "barang hancur dan tidak layak pakai", wantCategory: "Recycle", wantClassification: "Heavily damaged item", wantFallback: true},
		{name: "books favor donation over resale", description: "buku bekas ingin dijual", wantCategory: "Donate", wantClassification: "Reusable item", wantFallback: true},
		{name: "shareable item", description: "barang plastik layak pakai untuk dibagikan", wantCategory: "Donate", wantClassification: "Reusable item", wantFallback: true},
		{name: "very good item with resale intent", description: "jacket in very good condition, want to sell", wantCategory: "Sell", wantClassification: "Reusable item for resale", wantFallback: true},
		{name: "ordinary sale intent is not enough", description: "jacket in good condition, want to sell", wantCategory: "Donate", wantClassification: "Reusable item", wantFallback: true},
		{name: "item name alone is not used as fallback evidence", itemName: "torn jacket", description: "unknown object", wantFallback: false},
		{name: "empty description cannot be analyzed", itemName: "book", wantFallback: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			analysis, ok := fallbackScanAnalysis(test.itemName, test.description)
			if ok != test.wantFallback {
				t.Fatalf("fallbackScanAnalysis() ok = %t, want %t (analysis: %#v)", ok, test.wantFallback, analysis)
			}
			if !ok {
				return
			}
			if analysis.RecommendedCategory != test.wantCategory {
				t.Errorf("category = %q, want %q", analysis.RecommendedCategory, test.wantCategory)
			}
			if analysis.Classification != test.wantClassification {
				t.Errorf("classification = %q, want %q", analysis.Classification, test.wantClassification)
			}
			if !strings.Contains(analysis.RecommendationReason, "based only on the supplied description") {
				t.Errorf("recommendation reason %q does not disclose description-based fallback", analysis.RecommendationReason)
			}
		})
	}
}

func TestParseScanAnalysisAcceptsValidCategoryAndRejectsInvalidCategory(t *testing.T) {
	_, err := parseScanAnalysis(`{"item_name":"book","classification":"Reusable","recommended_category":"Donate","recommended_action":"Donate it","recommendation_reason":"Good condition"}`)
	if err != nil {
		t.Fatalf("parseScanAnalysis() error = %v, want valid Donate analysis", err)
	}
	_, err = parseScanAnalysis(`{"item_name":"book","classification":"Reusable","recommended_category":"Unknown","recommended_action":"Sell it","recommendation_reason":"unsure"}`)
	if err == nil {
		t.Fatal("parseScanAnalysis() error = nil, want invalid category error")
	}
	_, err = parseScanAnalysis(`{"item_name":"book","classification":"Reusable","recommended_category":"Sell","recommended_action":"Maybe sell it","recommendation_reason":"Uncertain"}`)
	if err == nil {
		t.Fatal("parseScanAnalysis() error = nil, want uncertain Sell recommendation rejected")
	}
	_, err = parseScanAnalysis(`{"item_name":"jacket","classification":"Good condition, functional jacket","recommended_category":"Sell","recommended_action":"Sell it for resale","recommendation_reason":"It is functional and has resale value"}`)
	if err != nil {
		t.Fatalf("parseScanAnalysis() error = %v, want justified Sell analysis", err)
	}
}

func TestScanImageWithoutGeminiKeyReturnsExplicitError(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/api/v1/scan",
		strings.NewReader(`{"item_name":"mystery item","description":"unusual object","image_url":"data:image/png;base64,iVBORw0KGgo="}`))
	context.Request.Header.Set("Content-Type", "application/json")

	(&Handler{}).ScanItem(context)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
	if !strings.Contains(recorder.Body.String(), "description is not sufficient") {
		t.Errorf("response %q does not explain why a fallback could not be generated", recorder.Body.String())
	}
}

