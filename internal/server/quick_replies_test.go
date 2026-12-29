package server

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestHandleConfig_QuickReplies(t *testing.T) {
	s, _ := newTestServer(t)

	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/api/config", nil))
	var data map[string]any
	json.Unmarshal(w.Body.Bytes(), &data)
	if got, ok := data["quick_replies"].([]any); !ok || len(got) != 0 {
		t.Fatalf("quick_replies = %#v, want empty array when unset", data["quick_replies"])
	}

	s.cfg = Config{QuickReplies: []QuickReply{
		{Authors: []string{"ponytail-bot"}, Label: "Approve", Reply: "Accepted", OnlyUnreplied: true},
	}}
	w = httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/api/config", nil))
	data = nil
	json.Unmarshal(w.Body.Bytes(), &data)
	want := []any{map[string]any{
		"authors": []any{"ponytail-bot"}, "label": "Approve", "reply": "Accepted", "only_unreplied": true,
	}}
	if !reflect.DeepEqual(data["quick_replies"], want) {
		t.Errorf("quick_replies = %#v, want %#v", data["quick_replies"], want)
	}
}
