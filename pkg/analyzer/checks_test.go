package analyzer

import (
	"reflect"
	"slices"
	"testing"
)

func TestIsEmoji(t *testing.T) {
	tests := []struct {
		r    rune
		want bool
	}{
		{'a', false},
		{'1', false},
		{' ', false},
		{'.', false},
		{'\U0001F680', true},
		{'\U0001F600', true},
		{'\U00002705', true},
		{'\U0001F4A5', true},
	}

	for _, tt := range tests {
		got := isEmoji(tt.r)
		if got != tt.want {
			t.Errorf("isEmoji(%U) = %v, want %v", tt.r, got, tt.want)
		}
	}
}

func TestIsDisallowedSpecialChar(t *testing.T) {
	tests := []struct {
		r    rune
		want bool
	}{
		{'a', false},
		{'Z', false},
		{'0', false},
		{' ', false},
		{'.', true},
		{',', true},
		{':', true},
		{'-', true},
		{'_', true},
		{'/', true},
		{'(', true},
		{')', true},
		{'!', true},
		{'?', true},
		{'$', true},
	}

	for _, tt := range tests {
		got := isDisallowedSpecialChar(tt.r)
		if got != tt.want {
			t.Errorf("isDisallowedSpecialChar(%q) = %v, want %v", tt.r, got, tt.want)
		}
	}
}

func TestIsDisallowedSpecialChar_AllowedChars(t *testing.T) {
	allowed := []rune{' '}
	for _, r := range allowed {
		if isDisallowedSpecialChar(r) {
			t.Fatalf("expected allowed char %q to be allowed", r)
		}
	}
}

func TestNormalizeKeywords(t *testing.T) {
	in := []string{" Token ", "API_KEY", "token", "", "  "}
	got := normalizeKeywords(in)
	want := []string{"api_key", "token"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalizeKeywords() = %v, want %v", got, want)
	}
}

func TestSetSensitiveKeywords(t *testing.T) {
	original := GetSensitiveKeywords()
	t.Cleanup(func() {
		SetSensitiveKeywords(original)
	})

	SetSensitiveKeywords([]string{"custom_secret", "TOKEN", "custom_secret"})
	got := GetSensitiveKeywords()
	want := []string{"custom_secret", "token"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetSensitiveKeywords() = %v, want %v", got, want)
	}

	SetSensitiveKeywords(nil)
	reset := GetSensitiveKeywords()
	if !slices.Contains(reset, "password") || !slices.Contains(reset, "token") {
		t.Fatalf("expected defaults after reset, got %v", reset)
	}
}

func TestGetSensitiveVarPatterns(t *testing.T) {
	original := GetSensitiveKeywords()
	t.Cleanup(func() {
		SetSensitiveKeywords(original)
	})

	SetSensitiveKeywords([]string{"api_key", "api-key", "password"})
	got := getSensitiveVarPatterns()
	want := []string{"apikey", "password"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("getSensitiveVarPatterns() = %v, want %v", got, want)
	}
}
