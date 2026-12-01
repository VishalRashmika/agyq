package infrastructure

import (
	"reflect"
	"testing"

	"agyq/internal/application"
)

func TestParseAgyModelsOutput(t *testing.T) {
	raw := "\r⠋ Fetching available models...\r⠙ Fetching available models...\r" +
		"gemini-4-hydrogen-high\tGemini 4 Hydrogen (High)\n" +
		"gemini-4-hydrogen-xhigh\tGemini 4 Hydrogen (XHigh)\n" +
		"gemini-4-hydrogen-medium\tGemini 4 Hydrogen (Medium)\n" +
		"gemini-4-hydrogen-low\tGemini 4 Hydrogen (Low)\n" +
		"gemini-4-hydrogen-high\tDuplicate Should Be Ignored\n" +
		"\n"

	got := ParseAgyModelsOutput(raw)
	want := []application.ModelOption{
		{ID: "gemini-4-hydrogen-high", Label: "Gemini 4 Hydrogen (High)"},
		{ID: "gemini-4-hydrogen-xhigh", Label: "Gemini 4 Hydrogen (XHigh)"},
		{ID: "gemini-4-hydrogen-medium", Label: "Gemini 4 Hydrogen (Medium)"},
		{ID: "gemini-4-hydrogen-low", Label: "Gemini 4 Hydrogen (Low)"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseAgyModelsOutput() = %+v, want %+v", got, want)
	}
}

func TestParseAgyModelsOutput_SpaceSeparatedAndEmpty(t *testing.T) {
	if got := ParseAgyModelsOutput("   \n\n"); len(got) != 0 {
		t.Fatalf("expected empty slice for blank input, got %+v", got)
	}

	raw := "Error: not authenticated\n" +
		"gemini-4-pro   Gemini 4 Pro\n"
	got := ParseAgyModelsOutput(raw)
	want := []application.ModelOption{
		{ID: "gemini-4-pro", Label: "Gemini 4 Pro"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
