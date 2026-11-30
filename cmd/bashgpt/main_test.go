package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"google.golang.org/adk/v2/model/openaimodel"
)

func TestGenerateCommand(t *testing.T) {
	const prompt = "print the working directory"
	type message struct{ Role, Content string }
	wantMessages := []message{{"system", SystemMsg}, {"user", prompt}}
	textReply := func(text string) string {
		return fmt.Sprintf(`{"choices":[{"message":{"role":"assistant","content":%q}}]}`, text)
	}

	for _, tc := range []struct {
		name    string
		status  int
		body    string
		want    string
		wantErr string
	}{
		{"fenced command", 200, textReply("```bash\npwd\n```"), "pwd\n", ""},
		{"plain command", 200, textReply("pwd"), "pwd", ""},
		{"missing choices", 200, `{"choices":[]}`, "", "no choices"},
		{"tool call without text", 200, `{"choices":[{"message":{"tool_calls":[
			{"type":"function","function":{"name":"pwd","arguments":"{}"}}]}}]}`, "", "no shell command"},
		{"API error", 401, `{"error":{"message":"invalid key"}}`, "", "401"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				var req struct{ Messages []message }
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
				} else if !slices.Equal(req.Messages, wantMessages) {
					t.Errorf("got messages %#v, want %#v", req.Messages, wantMessages)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			defer server.Close()

			llm, err := openaimodel.NewModel(t.Context(), "test-model", &openaimodel.ClientConfig{
				API:     openaimodel.APIChatCompletions,
				APIKey:  "test-key",
				BaseURL: server.URL + "/v1",
			})
			if err != nil {
				t.Fatal(err)
			}
			got, err := generateCommand(t.Context(), llm, prompt)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("got error %v, want %q", err, tc.wantErr)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got command %q, want %q", got, tc.want)
			}
		})
	}
}
