package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadConfigFile_QuickReplies(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, ".crit.config.json")
	os.WriteFile(configPath, []byte(`{"quick_replies": [
		{"authors": ["ponytail-bot"], "label": "Approve", "reply": "Accepted", "only_unreplied": true}
	]}`), 0644)

	cfg, _, err := LoadConfigFile(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []QuickReply{{Authors: []string{"ponytail-bot"}, Label: "Approve", Reply: "Accepted", OnlyUnreplied: true}}
	if !reflect.DeepEqual(cfg.QuickReplies, want) {
		t.Errorf("quick_replies = %+v, want %+v", cfg.QuickReplies, want)
	}
}

func TestMergeConfigs_QuickRepliesUnion(t *testing.T) {
	global := Config{QuickReplies: []QuickReply{{Label: "A", Reply: "a"}}}
	project := Config{QuickReplies: []QuickReply{{Label: "B", Reply: "b"}}}
	merged := mergeConfigs(global, project, ConfigPresence{})

	if len(merged.QuickReplies) != 2 || merged.QuickReplies[0].Label != "A" || merged.QuickReplies[1].Label != "B" {
		t.Errorf("quick_replies = %+v, want global then project", merged.QuickReplies)
	}
}

func TestDefaultConfig_QuickRepliesEmpty(t *testing.T) {
	if got := defaultConfig().QuickReplies; got == nil || len(got) != 0 {
		t.Errorf("default quick_replies = %#v, want empty non-nil slice", got)
	}
}
