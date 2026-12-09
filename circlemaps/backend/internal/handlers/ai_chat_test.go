package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/circlemaps/backend/internal/models"
)

func TestGenerateAIChatReplyUsesImpactContext(t *testing.T) {
	context := aiChatContext{
		Profile: aiChatProfile{Name: "Ayu", CircularScore: 820},
		Impact:  aiChatImpact{ItemsScanned: 12, ItemsSaved: 5, WasteDivertedKG: 3.4, CO2SavedKG: 1.8},
	}

	reply := generateAIChatReply("What is my impact?", nil, context)
	for _, expected := range []string{"Ayu", "820", "12 items", "5 items", "3.4 kg", "1.8 kg"} {
		if !strings.Contains(reply, expected) {
			t.Errorf("reply %q does not contain %q", reply, expected)
		}
	}
}

func TestGenerateAIChatReplyUsesNearestLocations(t *testing.T) {
	distance := 1.2
	context := aiChatContext{
		Profile: aiChatProfile{Name: "Ayu"},
		Nearby: []models.Location{{
			Name: "Bank Sampah Resik", Category: "Recycle", IsOpen: true, DistanceKM: &distance,
		}},
	}

	reply := generateAIChatReply("Where can I recycle?", nil, context)
	for _, expected := range []string{"Bank Sampah Resik", "recycling", "1.2 km", "listed as open"} {
		if !strings.Contains(reply, expected) {
			t.Errorf("reply %q does not contain %q", reply, expected)
		}
	}
}

func TestGenerateAIChatReplyUsesHistoryForFollowUp(t *testing.T) {
	context := aiChatContext{
		Profile: aiChatProfile{Name: "Ayu", CircularScore: 820},
		Impact:  aiChatImpact{ItemsScanned: 12},
	}
	history := []aiChatHistoryMessage{{Role: "user", Content: "What is my impact?"}}

	reply := generateAIChatReply("Tell me more", history, context)
	if !strings.Contains(reply, "820") {
		t.Errorf("follow-up reply %q does not use the prior impact question", reply)
	}
}

func TestSendGeminiRequestIncludesRAGContextAndParsesReply(t *testing.T) {
	distance := 1.4
	chatContext := aiChatContext{
		Profile: aiChatProfile{
			Name: "Private User Name", Bio: "Private biography",
			CircularScore: 815, MainGoal: "reduce waste", GoodItemAction: "repair",
		},
		Impact: aiChatImpact{ItemsScanned: 8, WasteDivertedKG: 2.5},
		Nearby: []models.Location{{
			Name: "Repair Hub", Category: "Repair", DistanceKM: &distance,
		}},
	}
	requestBody, err := buildGeminiRequest(
		"Where should I repair an item?",
		[]aiChatHistoryMessage{{Role: "assistant", Content: "What item do you have?"}},
		chatContext,
	)
	if err != nil {
		t.Fatalf("buildGeminiRequest() error = %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if got := r.URL.Query().Get("key"); got != "test-api-key" {
			t.Errorf("API key query parameter = %q, want test-api-key", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}

		var received geminiGenerateRequest
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode request body: %v", err)
		}
		instruction := received.SystemInstruction.Parts[0].Text
		for _, expected := range []string{`"main_goal":"reduce waste"`, `"circular_score":815`,
			`"items_scanned":8`, `"name":"Repair Hub"`} {
			if !strings.Contains(instruction, expected) {
				t.Errorf("system instruction does not contain RAG data %q", expected)
			}
		}
		if !strings.Contains(instruction, `"name":"Private User Name"`) {
			t.Errorf("system instruction does not contain the user's name")
		}
		if strings.Contains(instruction, "Private biography") {
			t.Errorf("system instruction contains unnecessary private biography")
		}
		for _, personaTerm := range []string{"AI Circle Assistant", "ekonomi sirkular", "bandung", "Bahasa Indonesia"} {
			if !strings.Contains(strings.ToLower(instruction), strings.ToLower(personaTerm)) {
				t.Errorf("system instruction does not contain persona guidance %q", personaTerm)
			}
		}
		if len(received.Contents) != 2 {
			t.Errorf("contents = %#v, want prior assistant message and current user message", received.Contents)
		} else if received.Contents[0].Role != "model" ||
			received.Contents[1].Parts[0].Text != "Where should I repair an item?" {
			t.Errorf("contents = %#v, want prior assistant message and current user message", received.Contents)
		}
		if len(received.Contents) == 2 && (len(received.Contents[1].Parts) != 1 ||
			received.Contents[1].Parts[0].Text != "Where should I repair an item?") {
			t.Errorf("current user parts = %#v, want one text part", received.Contents[1].Parts)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"Try the Repair Hub."}]}}]}`))
	}))
	defer server.Close()

	reply, err := sendGeminiRequest(context.Background(), "test-api-key", server.URL, server.Client(), requestBody)
	if err != nil {
		t.Fatalf("sendGeminiRequest() error = %v", err)
	}
	if reply != "Try the Repair Hub." {
		t.Errorf("reply = %q, want %q", reply, "Try the Repair Hub.")
	}
}

func TestFallbackAIChatReplyIsPersonalizedAndOmitsProviderError(t *testing.T) {
	reply := fallbackAIChatReply("Apa dampak saya?", nil, aiChatContext{
		Profile: aiChatProfile{Name: "Ayu", CircularScore: 780},
		Impact:  aiChatImpact{ItemsScanned: 4, ItemsSaved: 2, WasteDivertedKG: 1.2, CO2SavedKG: 0.6},
	})
	for _, expected := range []string{"Hai Ayu", "780", "4 barang", "2 barang", "1.2 kg", "0.6 kg"} {
		if !strings.Contains(reply, expected) {
			t.Errorf("fallback reply %q does not contain %q", reply, expected)
		}
	}
	if strings.Contains(reply, "Gemini is temporarily unavailable") {
		t.Errorf("fallback reply exposes a provider error: %q", reply)
	}
}

func TestFallbackAIChatReplyGivesRelevantAdviceInUserLanguage(t *testing.T) {
	indonesianReply := fallbackAIChatReply("Bagaimana cara mendaur ulang baterai?", nil, aiChatContext{
		Profile: aiChatProfile{Name: "Ayu"},
		Nearby: []models.Location{{
			Name: "Bank Sampah Resik", Category: "Recycle",
		}},
	})
	for _, expected := range []string{"memilah material", "baterai", "Bank Sampah Resik"} {
		if !strings.Contains(indonesianReply, expected) {
			t.Errorf("Indonesian fallback %q does not contain %q", indonesianReply, expected)
		}
	}

	englishReply := fallbackAIChatReply("How do I use CircleMaps?", nil, aiChatContext{
		Profile: aiChatProfile{Name: "Ayu"},
	})
	for _, expected := range []string{"CircleMaps helps", "scan it", "use the map"} {
		if !strings.Contains(englishReply, expected) {
			t.Errorf("English fallback %q does not contain %q", englishReply, expected)
		}
	}
}

func TestSendGeminiRequestReturnsErrorForNonSuccessfulStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"status":"PERMISSION_DENIED","message":"API key test-api-key is invalid"}}`))
	}))
	defer server.Close()

	_, err := sendGeminiRequest(context.Background(), "test-api-key", server.URL, server.Client(), geminiGenerateRequest{})
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") ||
		!strings.Contains(err.Error(), "PERMISSION_DENIED") ||
		!strings.Contains(err.Error(), "API key [REDACTED] is invalid") ||
		!strings.Contains(err.Error(), "response body:") {
		t.Fatalf("sendGeminiRequest() error = %v, want detailed HTTP 403 error with key redacted", err)
	}
	if strings.Contains(err.Error(), "test-api-key") {
		t.Errorf("error message contains the API key: %v", err)
	}
}

func TestSendGeminiRequestReportsTransportErrorWithoutLeakingAPIKey(t *testing.T) {
	client := &http.Client{Transport: roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		return nil, fmt.Errorf("connection refused for %s", request.URL.String())
	})}

	endpoint := geminiAPIBaseURL + defaultGeminiModel + ":generateContent"
	_, err := sendGeminiRequest(context.Background(), "test-api-key", endpoint, client, geminiGenerateRequest{})
	if err == nil || !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("sendGeminiRequest() error = %v, want original transport details", err)
	}
	if strings.Contains(err.Error(), "test-api-key") {
		t.Errorf("error message contains the API key: %v", err)
	}
}

func TestGeminiAPIEndpointUsesDefaultAndEnvironmentModel(t *testing.T) {
	t.Setenv("GEMINI_MODEL", "")
	endpoint, err := geminiAPIEndpoint()
	if err != nil {
		t.Fatal(err)
	}
	if want := geminiAPIBaseURL + "gemini-3.8-flash:generateContent"; endpoint != want {
		t.Errorf("default endpoint = %q, want %q", endpoint, want)
	}

	t.Setenv("GEMINI_MODEL", "gemini-custom-preview")
	endpoint, err = geminiAPIEndpoint()
	if err != nil {
		t.Fatal(err)
	}
	if want := geminiAPIBaseURL + "gemini-custom-preview:generateContent"; endpoint != want {
		t.Errorf("configured endpoint = %q, want %q", endpoint, want)
	}
}

func TestGeminiAPIEndpointRejectsInvalidModelName(t *testing.T) {
	t.Setenv("GEMINI_MODEL", "gemini/test")
	if _, err := geminiAPIEndpoint(); err == nil {
		t.Fatal("geminiAPIEndpoint() error = nil, want invalid model name error")
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (roundTripper roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTripper(request)
}
