package service

import (
	"strings"

	"github.com/tidwall/gjson"
)

// Official Codex CLI (0.17x+) ships its base prompt as a leading developer
// message inside input (optionally after additional_tools) and omits the
// top-level instructions field.
//
// Starting with GPT-6.2 the top-level instructions field is appended after
// input and billed as uncached input, so synthesizing a default template for
// such a request charges a full extra prompt on every turn and never lets it
// join the reusable prefix. Skip the synthesis only when the bundled official
// template is clearly recognized; every unrecognized shape keeps the previous
// behaviour so a client can never silently lose its base instructions.
func codexInputCarriesBaseInstructions(input gjson.Result) bool {
	if !input.IsArray() {
		return false
	}
	scanned := 0
	for _, item := range input.Array() {
		if scanned >= 4 {
			break
		}
		scanned++
		if item.Get("type").String() == "additional_tools" {
			continue
		}
		role := item.Get("role").String()
		if role != "developer" && role != "system" {
			return false
		}
		return codexTextIsOfficialBasePrompt(codexInputItemText(item))
	}
	return false
}

// codexMapInputCarriesBaseInstructions is the map-shaped equivalent used by the
// Codex OAuth transform and the 409 recovery projection.
func codexMapInputCarriesBaseInstructions(reqBody map[string]any) bool {
	if reqBody == nil {
		return false
	}
	input, ok := reqBody["input"].([]any)
	if !ok {
		return false
	}
	scanned := 0
	for _, raw := range input {
		if scanned >= 4 {
			break
		}
		scanned++
		item, ok := raw.(map[string]any)
		if !ok {
			return false
		}
		if kind, _ := item["type"].(string); kind == "additional_tools" {
			continue
		}
		role, _ := item["role"].(string)
		if role != "developer" && role != "system" {
			return false
		}
		return codexTextIsOfficialBasePrompt(codexMapInputItemText(item))
	}
	return false
}

// codexTextIsOfficialBasePrompt recognizes the opening of the bundled official
// Codex base prompts without requiring byte equality across versions.
func codexTextIsOfficialBasePrompt(text string) bool {
	trimmed := strings.TrimSpace(text)
	if len(trimmed) < 256 {
		return false
	}
	if strings.HasPrefix(trimmed, "You are Codex") {
		return true
	}
	return strings.Contains(trimmed, "running in the Codex CLI")
}

func codexInputItemText(item gjson.Result) string {
	content := item.Get("content")
	if content.Type == gjson.String {
		return content.String()
	}
	if !content.IsArray() {
		return ""
	}
	var b strings.Builder
	for _, part := range content.Array() {
		switch part.Get("type").String() {
		case "text", "input_text", "output_text":
			b.WriteString(part.Get("text").String())
		}
	}
	return b.String()
}

func codexMapInputItemText(item map[string]any) string {
	switch content := item["content"].(type) {
	case string:
		return content
	case []any:
		var b strings.Builder
		for _, raw := range content {
			part, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			kind, _ := part["type"].(string)
			switch kind {
			case "text", "input_text", "output_text":
				if text, ok := part["text"].(string); ok {
					b.WriteString(text)
				}
			}
		}
		return b.String()
	default:
		return ""
	}
}
