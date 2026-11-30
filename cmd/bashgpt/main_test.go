package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestGenerateCommand(t *testing.T) {
	const prompt = "print the working directory"
	wantRequest := map[string]any{
		"model":        "gpt-6-luna",
		"instructions": SystemMsg,
		"input": []any{map[string]any{
			"type": "message", "role": "user",
			"content": []any{map[string]any{"type": "input_text", "text": prompt}},
		}},
		"service_tier": "priority",
		"reasoning":    map[string]any{"effort": "none"},
		"text":         map[string]any{"verbosity": "low"},
		"store":        false,
	}
	textReply := func(text string) string {
		return fmt.Sprintf(`{"status":"completed","output":[{"type":"message","role":"assistant",
			"content":[{"type":"output_text","text":%q}]}]}`, text)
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
		{"reasoning and multipart command", 200, `{"status":"completed","output":[
			{"type":"reasoning","summary":[{"type":"summary_text","text":"Use pwd."}]},
			{"type":"message","role":"assistant","content":[
				{"type":"output_text","text":"p"},{"type":"output_text","text":"wd"}]}]}`, "pwd", ""},
		{"empty command", 200, textReply(" \n"), "", "no shell command"},
		{"missing output", 200, `{"status":"completed","output":[]}`, "", "no output items"},
		{"tool call without text", 200, `{"status":"completed","output":[
			{"type":"function_call","call_id":"call_1","name":"pwd","arguments":"{}"}]}`, "", "no shell command"},
		{"truncated command", 200, `{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},
			"output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ls |"}]}]}`, "", "MAX_TOKENS"},
		{"failed response", 200, `{"status":"failed","error":{"code":"server_error","message":"generation failed"}}`, "", "generation failed"},
		{"API error", 401, `{"error":{"message":"invalid key"}}`, "", "401"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/v1/responses" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("Authorization") != "Bearer test-key" {
					t.Error("request did not use the configured API key")
				}
				var req map[string]any
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
				} else if !reflect.DeepEqual(req, wantRequest) {
					t.Errorf("got request %#v, want %#v", req, wantRequest)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			defer server.Close()

			llm, err := newCommandModel(t.Context(), "test-key", server.URL+"/v1")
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
