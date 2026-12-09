package types

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultParserEngineForOverrides(t *testing.T) {
	t.Run("pdf routes to mineru when the overrides carry an endpoint", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "")
		got := DefaultParserEngineForOverrides("pdf", map[string]string{"mineru_endpoint": "http://mineru:8000"})
		assert.Equal(t, "mineru", got)
	})

	t.Run("pdf falls back to the env endpoint when overrides are nil", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "http://mineru:8000")
		assert.Equal(t, "mineru", DefaultParserEngineForOverrides("pdf", nil))
	})

	t.Run("pdf without any endpoint keeps the builtin routing", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "")
		assert.Equal(t, "", DefaultParserEngineForOverrides("pdf", nil))
		assert.Equal(t, "", DefaultParserEngineForOverrides("pdf", map[string]string{"mineru_endpoint": "   "}))
	})

	t.Run("an endpoint never changes non-pdf types", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "http://mineru:8000")
		assert.Equal(t, "", DefaultParserEngineForOverrides("docx", nil))
		assert.Equal(t, "markitdown", DefaultParserEngineForOverrides("ppt", nil))
		assert.Equal(t, "markitdown", DefaultParserEngineForOverrides("pptx", nil))
	})
}

func TestResolveParserEngineForOverrides(t *testing.T) {
	t.Setenv("MINERU_ENDPOINT", "http://mineru:8000")

	t.Run("rules win over the mineru default", func(t *testing.T) {
		cfg := ChunkingConfig{ParserEngineRules: []ParserEngineRule{{FileTypes: []string{"pdf"}, Engine: "builtin"}}}
		assert.Equal(t, "builtin", cfg.ResolveParserEngineForOverrides("pdf", nil))
	})

	t.Run("no rule falls back to the mineru default", func(t *testing.T) {
		cfg := ChunkingConfig{}
		assert.Equal(t, "mineru", cfg.ResolveParserEngineForOverrides("pdf", nil))
	})
}

func TestResolveChatParserEnginePreferMinerUForPDF(t *testing.T) {
	t.Run("nil config picks up the env default for pdf", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "http://mineru:8000")
		assert.Equal(t, "mineru", (*ParserEngineConfig)(nil).ResolveChatParserEngine("pdf"))
	})

	t.Run("workspace endpoint applies without env", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "")
		cfg := &ParserEngineConfig{MinerUEndpoint: "http://mineru:8000"}
		assert.Equal(t, "mineru", cfg.ResolveChatParserEngine("pdf"))
	})

	t.Run("chat rules keep winning", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "http://mineru:8000")
		cfg := &ParserEngineConfig{ChatParserEngineRules: []ParserEngineRule{{FileTypes: []string{"pdf"}, Engine: "builtin"}}}
		assert.Equal(t, "builtin", cfg.ResolveChatParserEngine("pdf"))
	})

	t.Run("non-pdf chat types stay on the plain default", func(t *testing.T) {
		t.Setenv("MINERU_ENDPOINT", "http://mineru:8000")
		assert.Equal(t, "", (*ParserEngineConfig)(nil).ResolveChatParserEngine("docx"))
	})
}
