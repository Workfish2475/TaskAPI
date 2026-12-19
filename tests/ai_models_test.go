package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"todoAPI/models"
	"todoAPI/services"
)

var (
	_ services.ModelService = (*services.OpenAIClient)(nil)
	_ services.ModelService = (*services.AnthropicClient)(nil)
	_ services.ModelService = (*services.GeminiClient)(nil)
)

func TestProviderString(t *testing.T) {
	tests := []struct {
		provider services.Provider
		want     string
	}{
		{services.OpenAI, "OpenAI"},
		{services.Anthropic, "Anthropic"},
		{services.Gemini, "Gemini"},
		{services.Provider(99), "Unknown"},
		{services.Provider(-1), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.provider.String(); got != tt.want {
			t.Errorf("Provider(%d).String() = %q, want %q", int(tt.provider), got, tt.want)
		}
	}
}

func TestProviderEnumValuesAreDistinct(t *testing.T) {
	seen := map[services.Provider]string{}
	for _, p := range []services.Provider{services.OpenAI, services.Anthropic, services.Gemini} {
		if prev, dup := seen[p]; dup {
			t.Fatalf("provider %s shares a value with %s", p, prev)
		}
		seen[p] = p.String()
	}
}

func TestParseProvider(t *testing.T) {
	tests := []struct {
		input   string
		want    services.Provider
		wantErr bool
	}{
		{"openai", services.OpenAI, false},
		{"chatgpt", services.OpenAI, false},
		{"OpenAI", services.OpenAI, false},
		{"  OPENAI  ", services.OpenAI, false},
		{"anthropic", services.Anthropic, false},
		{"claude", services.Anthropic, false},
		{"Claude", services.Anthropic, false},
		{"gemini", services.Gemini, false},
		{"GEMINI", services.Gemini, false},
		{"\tgemini\n", services.Gemini, false},
		{"", 0, true},
		{"   ", 0, true},
		{"llama", 0, true},
		{"open ai", 0, true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q", tt.input), func(t *testing.T) {
			got, err := services.ParseProvider(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseProvider(%q) = %v, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseProvider(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ParseProvider(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseProviderErrorMentionsInput(t *testing.T) {
	_, err := services.ParseProvider("llama")
	if err == nil {
		t.Fatal("expected error for unknown provider")
	}
	if !strings.Contains(err.Error(), "llama") {
		t.Errorf("error %q should mention the rejected input", err)
	}
}

func TestNewModelServiceSelectsProvider(t *testing.T) {
	t.Setenv("OPEN_AI_API", "test-openai-key")
	t.Setenv("ANTHROPIC_API_KEY", "test-anthropic-key")
	t.Setenv("GEMINI_AI_API", "test-gemini-key")

	tests := []struct {
		provider services.Provider
		check    func(services.ModelService) bool
		wantType string
	}{
		{services.OpenAI, func(s services.ModelService) bool { _, ok := s.(*services.OpenAIClient); return ok }, "*OpenAIClient"},
		{services.Anthropic, func(s services.ModelService) bool { _, ok := s.(*services.AnthropicClient); return ok }, "*AnthropicClient"},
		{services.Gemini, func(s services.ModelService) bool { _, ok := s.(*services.GeminiClient); return ok }, "*GeminiClient"},
	}

	for _, tt := range tests {
		t.Run(tt.provider.String(), func(t *testing.T) {
			svc, err := services.NewModelService(tt.provider)
			if err != nil {
				t.Fatalf("NewModelService(%v) unexpected error: %v", tt.provider, err)
			}
			if svc == nil {
				t.Fatalf("NewModelService(%v) returned nil service", tt.provider)
			}
			if !tt.check(svc) {
				t.Errorf("NewModelService(%v) returned %T, want %s", tt.provider, svc, tt.wantType)
			}
		})
	}
}

func TestNewModelServiceMissingConfig(t *testing.T) {
	t.Setenv("OPEN_AI_API", "")
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("GEMINI_AI_API", "")

	tests := []struct {
		provider services.Provider
		wantMsg  string
	}{
		{services.OpenAI, "Open AI API is not configured"},
		{services.Anthropic, "Anthropic API is not configured"},
		{services.Gemini, "Gemini API is not configured"},
	}

	for _, tt := range tests {
		t.Run(tt.provider.String(), func(t *testing.T) {
			svc, err := services.NewModelService(tt.provider)
			if err == nil {
				t.Fatalf("NewModelService(%v) expected error when key missing", tt.provider)
			}
			if svc != nil {
				t.Errorf("NewModelService(%v) returned non-nil service alongside error: %T", tt.provider, svc)
			}
			if !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("error %q does not contain %q", err, tt.wantMsg)
			}
		})
	}
}

func TestNewModelServiceOnlyRequiresSelectedProviderKey(t *testing.T) {
	t.Setenv("OPEN_AI_API", "")
	t.Setenv("ANTHROPIC_API_KEY", "test-anthropic-key")
	t.Setenv("GEMINI_AI_API", "")

	if _, err := services.NewModelService(services.Anthropic); err != nil {
		t.Fatalf("Anthropic should not need other providers' keys: %v", err)
	}
	if _, err := services.NewModelService(services.OpenAI); err == nil {
		t.Fatal("OpenAI should fail when only the Anthropic key is set")
	}
}

func TestNewModelServiceUnknownProvider(t *testing.T) {
	for _, p := range []services.Provider{services.Provider(3), services.Provider(99), services.Provider(-1)} {
		svc, err := services.NewModelService(p)
		if err == nil {
			t.Fatalf("NewModelService(%d) expected error", int(p))
		}
		if svc != nil {
			t.Errorf("NewModelService(%d) returned non-nil service: %T", int(p), svc)
		}
		if !strings.Contains(err.Error(), "unsupported provider") {
			t.Errorf("error %q should mention unsupported provider", err)
		}
	}
}

func TestNewClientConstructorsRequireKeys(t *testing.T) {
	t.Setenv("OPEN_AI_API", "")
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("GEMINI_AI_API", "")

	if c, err := services.NewOpenAIClient(); err == nil || c != nil {
		t.Errorf("NewOpenAIClient() = (%v, %v), want (nil, error)", c, err)
	}
	if c, err := services.NewClaudeClient(); err == nil || c != nil {
		t.Errorf("NewClaudeClient() = (%v, %v), want (nil, error)", c, err)
	}
	if c, err := services.NewGeminiClient(); err == nil || c != nil {
		t.Errorf("NewGeminiClient() = (%v, %v), want (nil, error)", c, err)
	}
}

type schemaFixture struct {
	Suggestions []string `json:"suggestions" jsonschema_description:"Actionable follow-up task titles"`
}

func TestGenerateSchema(t *testing.T) {
	schema, err := services.GenerateSchema[schemaFixture]()
	if err != nil {
		t.Fatalf("GenerateSchema error: %v", err)
	}

	data, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("schema is not JSON serialisable: %v", err)
	}

	var decoded struct {
		Type                 string                     `json:"type"`
		Properties           map[string]json.RawMessage `json:"properties"`
		Required             []string                   `json:"required"`
		AdditionalProperties *bool                      `json:"additionalProperties"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("decode schema: %v", err)
	}

	if decoded.Type != "object" {
		t.Errorf("schema type = %q, want object", decoded.Type)
	}
	if _, ok := decoded.Properties["suggestions"]; !ok {
		t.Errorf("schema properties %v missing %q", decoded.Properties, "suggestions")
	}
	if decoded.AdditionalProperties == nil || *decoded.AdditionalProperties {
		t.Error("schema should set additionalProperties=false (required for strict structured output)")
	}
	found := false
	for _, r := range decoded.Required {
		if r == "suggestions" {
			found = true
		}
	}
	if !found {
		t.Errorf("schema required = %v, want it to include %q", decoded.Required, "suggestions")
	}
}

func sampleTasks() []models.Task {
	return []models.Task{
		{ID: 1, Title: "Write quarterly report", Description: "Finance numbers", Priority: 2},
		{ID: 2, Title: "Book dentist appointment", Priority: 1},
	}
}

type fakeAPI struct {
	mu     sync.Mutex
	status int
	body   string
	calls  int
	path   string
	method string
	reqRaw string
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)

	f.mu.Lock()
	f.calls++
	f.path = r.URL.Path
	f.method = r.Method
	f.reqRaw = string(raw)
	status, body := f.status, f.body
	f.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

func (f *fakeAPI) snapshot() (calls int, path, method, req string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls, f.path, f.method, f.reqRaw
}

func (f *fakeAPI) reply(status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status, f.body = status, body
}

func newFake(t *testing.T) (*fakeAPI, string) {
	t.Helper()
	api := &fakeAPI{status: http.StatusOK, body: "{}"}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	return api, srv.URL
}

// mustJSON marshals static fixtures; a failure is a programming error.
func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("marshal fixture: %v", err))
	}
	return string(b)
}

type providerHarness struct {
	name       string
	newService func(t *testing.T, baseURL string) services.ModelService
	success    func(text string) string
	errBody    string
	errPrefix  string
	emptyBody  string
	pathSuffix string
}

func harnesses() []providerHarness {
	return []providerHarness{
		{
			name: "OpenAI",
			newService: func(t *testing.T, baseURL string) services.ModelService {
				t.Setenv("OPEN_AI_API", "test-key")
				t.Setenv("OPENAI_BASE_URL", baseURL)
				svc, err := services.NewOpenAIClient()
				if err != nil {
					t.Fatalf("NewOpenAIClient: %v", err)
				}
				return svc
			},
			success: func(text string) string {
				return mustJSON(map[string]any{
					"id":         "resp_1",
					"object":     "response",
					"created_at": 0,
					"status":     "completed",
					"model":      "test-model",
					"output": []any{map[string]any{
						"id":     "msg_1",
						"type":   "message",
						"role":   "assistant",
						"status": "completed",
						"content": []any{map[string]any{
							"type":        "output_text",
							"text":        text,
							"annotations": []any{},
						}},
					}},
				})
			},
			errBody:    `{"error":{"message":"bad request","type":"invalid_request_error"}}`,
			errPrefix:  "openai responses request",
			emptyBody:  `{"id":"resp_1","object":"response","created_at":0,"status":"completed","model":"test-model","output":[]}`,
			pathSuffix: "/responses",
		},
		{
			name: "Anthropic",
			newService: func(t *testing.T, baseURL string) services.ModelService {
				t.Setenv("ANTHROPIC_API_KEY", "test-key")
				t.Setenv("ANTHROPIC_BASE_URL", baseURL)
				svc, err := services.NewClaudeClient()
				if err != nil {
					t.Fatalf("NewClaudeClient: %v", err)
				}
				return svc
			},
			success: func(text string) string {
				return mustJSON(map[string]any{
					"id":            "msg_1",
					"type":          "message",
					"role":          "assistant",
					"model":         "test-model",
					"content":       []any{map[string]any{"type": "text", "text": text}},
					"stop_reason":   "end_turn",
					"stop_sequence": nil,
					"usage":         map[string]any{"input_tokens": 1, "output_tokens": 1},
				})
			},
			errBody:    `{"type":"error","error":{"type":"invalid_request_error","message":"bad request"}}`,
			errPrefix:  "anthropic messages request",
			emptyBody:  `{"id":"msg_1","type":"message","role":"assistant","model":"test-model","content":[],"stop_reason":"end_turn","stop_sequence":null,"usage":{"input_tokens":1,"output_tokens":0}}`,
			pathSuffix: "/messages",
		},
		{
			name: "Gemini",
			newService: func(t *testing.T, baseURL string) services.ModelService {
				t.Setenv("GEMINI_AI_API", "test-key")
				t.Setenv("GOOGLE_GEMINI_BASE_URL", baseURL)
				svc, err := services.NewGeminiClient()
				if err != nil {
					t.Fatalf("NewGeminiClient: %v", err)
				}
				return svc
			},
			success: func(text string) string {
				return mustJSON(map[string]any{
					"id":     "interaction_1",
					"status": "completed",
					"steps": []any{map[string]any{
						"type":    "model_output",
						"content": []any{map[string]any{"type": "text", "text": text}},
					}},
				})
			},
			errBody:    `{"error":{"code":400,"message":"bad request","status":"INVALID_ARGUMENT"}}`,
			errPrefix:  "gemini interactions request",
			emptyBody:  `{"id":"interaction_1","status":"completed","steps":[]}`,
			pathSuffix: "/interactions",
		},
	}
}

func harnessNamed(t *testing.T, name string) providerHarness {
	t.Helper()
	for _, h := range harnesses() {
		if h.name == name {
			return h
		}
	}
	t.Fatalf("no harness named %q", name)
	return providerHarness{}
}

func forEachProvider(t *testing.T, fn func(t *testing.T, h providerHarness, svc services.ModelService, api *fakeAPI)) {
	t.Helper()
	for _, h := range harnesses() {
		t.Run(h.name, func(t *testing.T) {
			api, url := newFake(t)
			fn(t, h, h.newService(t, url), api)
		})
	}
}

func TestGetSuggestionsReturnsModelText(t *testing.T) {
	forEachProvider(t, func(t *testing.T, h providerHarness, svc services.ModelService, api *fakeAPI) {
		const want = "Focus on the quarterly report first."
		api.reply(http.StatusOK, h.success(want))

		got, err := svc.GetSuggestions(context.Background(), "Plan my day")
		if err != nil {
			t.Fatalf("GetSuggestions error: %v", err)
		}
		if got != want {
			t.Errorf("GetSuggestions = %q, want %q", got, want)
		}

		calls, path, method, req := api.snapshot()
		if calls != 1 {
			t.Errorf("expected exactly 1 API call, got %d", calls)
		}
		if method != http.MethodPost {
			t.Errorf("method = %s, want POST", method)
		}
		if !strings.HasSuffix(path, h.pathSuffix) {
			t.Errorf("path = %q, want suffix %q", path, h.pathSuffix)
		}
		if !strings.Contains(req, "Plan my day") {
			t.Errorf("request body does not contain the prompt: %s", req)
		}
		if strings.Contains(req, "additionalProperties") {
			t.Errorf("plain suggestions request should not carry a JSON schema: %s", req)
		}
	})
}

func TestGetSuggestionsPassesPromptVerbatim(t *testing.T) {
	forEachProvider(t, func(t *testing.T, h providerHarness, svc services.ModelService, api *fakeAPI) {
		api.reply(http.StatusOK, h.success("ok"))

		prompt := `Quotes "like this", unicode ✓ and a newline` + "\nsecond line"
		if _, err := svc.GetSuggestions(context.Background(), prompt); err != nil {
			t.Fatalf("GetSuggestions error: %v", err)
		}

		_, _, _, req := api.snapshot()
		encoded, _ := json.Marshal(prompt)
		inner := strings.Trim(string(encoded), `"`)
		if !strings.Contains(req, inner) {
			t.Errorf("request body does not contain the escaped prompt %q:\n%s", inner, req)
		}
	})
}

func TestGetSuggestionsAPIError(t *testing.T) {
	forEachProvider(t, func(t *testing.T, h providerHarness, svc services.ModelService, api *fakeAPI) {
		api.reply(http.StatusBadRequest, h.errBody)

		got, err := svc.GetSuggestions(context.Background(), "Plan my day")
		if err == nil {
			t.Fatal("expected error from API failure")
		}
		if got != "" {
			t.Errorf("expected empty text on error, got %q", got)
		}
		if !strings.Contains(err.Error(), h.errPrefix) {
			t.Errorf("error %q should be wrapped with %q", err, h.errPrefix)
		}
	})
}

func TestGetSuggestionsEmptyResponse(t *testing.T) {
	forEachProvider(t, func(t *testing.T, h providerHarness, svc services.ModelService, api *fakeAPI) {
		api.reply(http.StatusOK, h.emptyBody)

		got, err := svc.GetSuggestions(context.Background(), "Plan my day")

		if err == nil && got != "" {
			t.Errorf("got text %q from an empty response", got)
		}
	})
}

func TestGeminiNoOutputIsAnError(t *testing.T) {
	h := harnessNamed(t, "Gemini")
	api, url := newFake(t)
	svc := h.newService(t, url)
	api.reply(http.StatusOK, h.emptyBody)

	got, err := svc.GetSuggestions(context.Background(), "Plan my day")
	if err == nil {
		t.Fatalf("expected error when gemini returns no text, got %q", got)
	}
	if !strings.Contains(err.Error(), "no text output") {
		t.Errorf("error %q should mention missing text output", err)
	}

	tasks, err := svc.GetSuggestionsFromTasks(context.Background(), sampleTasks())
	if err == nil {
		t.Fatalf("expected error when gemini returns no text, got %v", tasks)
	}
}

func TestAnthropicConcatenatesTextBlocks(t *testing.T) {
	h := harnessNamed(t, "Anthropic")
	api, url := newFake(t)
	svc := h.newService(t, url)
	api.reply(http.StatusOK, `{
		"id":"msg_1","type":"message","role":"assistant","model":"test-model",
		"content":[
			{"type":"text","text":"Hello, "},
			{"type":"text","text":"world"}
		],
		"stop_reason":"end_turn","stop_sequence":null,
		"usage":{"input_tokens":1,"output_tokens":1}
	}`)

	got, err := svc.GetSuggestions(context.Background(), "hi")
	if err != nil {
		t.Fatalf("GetSuggestions error: %v", err)
	}
	if got != "Hello, world" {
		t.Errorf("got %q, want %q", got, "Hello, world")
	}
}

func TestGetSuggestionsFromTasksParsesStructuredOutput(t *testing.T) {
	forEachProvider(t, func(t *testing.T, h providerHarness, svc services.ModelService, api *fakeAPI) {
		want := []string{"Send report to finance", "Confirm dentist time"}
		api.reply(http.StatusOK, h.success(mustJSON(map[string]any{"suggestions": want})))

		got, err := svc.GetSuggestionsFromTasks(context.Background(), sampleTasks())
		if err != nil {
			t.Fatalf("GetSuggestionsFromTasks error: %v", err)
		}
		if len(got) != len(want) {
			t.Fatalf("got %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("suggestion[%d] = %q, want %q", i, got[i], want[i])
			}
		}

		calls, path, method, req := api.snapshot()
		if calls != 1 {
			t.Errorf("expected exactly 1 API call, got %d", calls)
		}
		if method != http.MethodPost {
			t.Errorf("method = %s, want POST", method)
		}
		if !strings.HasSuffix(path, h.pathSuffix) {
			t.Errorf("path = %q, want suffix %q", path, h.pathSuffix)
		}
		for _, task := range sampleTasks() {
			if !strings.Contains(req, task.Title) {
				t.Errorf("request body missing task title %q:\n%s", task.Title, req)
			}
		}
		// Structured output must be requested via the JSON schema.
		if !strings.Contains(req, "additionalProperties") || !strings.Contains(req, "suggestions") {
			t.Errorf("request body does not include the suggestions JSON schema:\n%s", req)
		}
	})
}

func TestGetSuggestionsFromTasksNoTasks(t *testing.T) {
	forEachProvider(t, func(t *testing.T, h providerHarness, svc services.ModelService, api *fakeAPI) {
		for name, tasks := range map[string][]models.Task{"nil": nil, "empty": {}} {
			api.reply(http.StatusOK, h.success(`{"suggestions":[]}`))

			got, err := svc.GetSuggestionsFromTasks(context.Background(), tasks)
			if err != nil {
				t.Fatalf("%s tasks: unexpected error: %v", name, err)
			}
			if len(got) != 0 {
				t.Errorf("%s tasks: got %v, want no suggestions", name, got)
			}
		}
	})
}

func TestGetSuggestionsFromTasksOutputParsing(t *testing.T) {
	cases := []struct {
		name    string
		text    string
		want    []string
		wantErr bool
	}{
		{"multiple", `{"suggestions":["a","b","c"]}`, []string{"a", "b", "c"}, false},
		{"single", `{"suggestions":["only"]}`, []string{"only"}, false},
		{"empty list", `{"suggestions":[]}`, nil, false},
		{"missing key", `{}`, nil, false},
		{"unknown fields ignored", `{"suggestions":["a"],"extra":1}`, []string{"a"}, false},
		{"not json", `here are some ideas`, nil, true},
		{"truncated json", `{"suggestions":["a"`, nil, true},
		{"wrong type", `{"suggestions":"a"}`, nil, true},
		{"wrong element type", `{"suggestions":[1,2]}`, nil, true},
	}

	forEachProvider(t, func(t *testing.T, h providerHarness, svc services.ModelService, api *fakeAPI) {
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				api.reply(http.StatusOK, h.success(tc.text))

				got, err := svc.GetSuggestionsFromTasks(context.Background(), sampleTasks())
				if tc.wantErr {
					if err == nil {
						t.Fatalf("expected error, got %v", got)
					}
					if !strings.Contains(err.Error(), "unmarshal suggestions") {
						t.Errorf("error %q should describe the parse failure", err)
					}
					if got != nil {
						t.Errorf("expected nil suggestions on error, got %v", got)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(got) != len(tc.want) {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
				for i := range got {
					if got[i] != tc.want[i] {
						t.Errorf("suggestion[%d] = %q, want %q", i, got[i], tc.want[i])
					}
				}
			})
		}
	})
}

func TestGetSuggestionsFromTasksAPIError(t *testing.T) {
	forEachProvider(t, func(t *testing.T, h providerHarness, svc services.ModelService, api *fakeAPI) {
		api.reply(http.StatusBadRequest, h.errBody)

		got, err := svc.GetSuggestionsFromTasks(context.Background(), sampleTasks())
		if err == nil {
			t.Fatal("expected error from API failure")
		}
		if got != nil {
			t.Errorf("expected nil suggestions on error, got %v", got)
		}
		if !strings.Contains(err.Error(), h.errPrefix) {
			t.Errorf("error %q should be wrapped with %q", err, h.errPrefix)
		}
	})
}

func TestSuggestionsRespectCancelledContext(t *testing.T) {
	forEachProvider(t, func(t *testing.T, h providerHarness, svc services.ModelService, api *fakeAPI) {
		api.reply(http.StatusOK, h.success("should not be returned"))

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := svc.GetSuggestions(ctx, "Plan my day"); err == nil {
			t.Error("GetSuggestions should fail with a cancelled context")
		}
		if _, err := svc.GetSuggestionsFromTasks(ctx, sampleTasks()); err == nil {
			t.Error("GetSuggestionsFromTasks should fail with a cancelled context")
		}
	})
}

type stubService struct {
	text        string
	suggestions []string
	err         error
}

func (s stubService) GetSuggestions(context.Context, string) (string, error) {
	return s.text, s.err
}

func (s stubService) GetSuggestionsFromTasks(context.Context, []models.Task) ([]string, error) {
	return s.suggestions, s.err
}

func TestModelServiceIsMockable(t *testing.T) {
	var svc services.ModelService = stubService{text: "hi", suggestions: []string{"a"}}

	text, err := svc.GetSuggestions(context.Background(), "x")
	if err != nil || text != "hi" {
		t.Errorf("GetSuggestions = (%q, %v)", text, err)
	}

	got, err := svc.GetSuggestionsFromTasks(context.Background(), nil)
	if err != nil || len(got) != 1 || got[0] != "a" {
		t.Errorf("GetSuggestionsFromTasks = (%v, %v)", got, err)
	}
}
