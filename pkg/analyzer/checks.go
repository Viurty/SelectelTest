package analyzer

import (
	"go/token"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

// список ключевых слов по умолчанию
var defaultSensitiveKeywords = []string{
	"password", "passwd", "pwd",
	"secret",
	"token",
	"api_key", "apikey", "api-key",
	"access_key", "accesskey",
	"private_key", "privatekey",
	"credential",
	"auth_token", "auth_key",
	"ssn",
	"credit_card", "creditcard",
}

var sensitiveKeywords = append([]string(nil), defaultSensitiveKeywords...)

// установка списка ключевых слов для проверки чувствительных данных
func SetSensitiveKeywords(keywords []string) {
	if len(keywords) == 0 {
		sensitiveKeywords = append([]string(nil), defaultSensitiveKeywords...)
		return
	}

	normalized := normalizeKeywords(keywords)
	if len(normalized) == 0 {
		sensitiveKeywords = append([]string(nil), defaultSensitiveKeywords...)
		return
	}

	sensitiveKeywords = normalized
}

// чтение текущего списка ключевых слов
func GetSensitiveKeywords() []string {
	return append([]string(nil), sensitiveKeywords...)
}

// получение паттернов имён переменных для проверки конкатенации
func getSensitiveVarPatterns() []string {
	patterns := make([]string, 0, len(sensitiveKeywords))
	seen := map[string]struct{}{}

	for _, keyword := range sensitiveKeywords {
		pattern := strings.ReplaceAll(strings.ReplaceAll(strings.ToLower(keyword), "_", ""), "-", "")
		if pattern == "" {
			continue
		}
		if _, ok := seen[pattern]; ok {
			continue
		}
		seen[pattern] = struct{}{}
		patterns = append(patterns, pattern)
	}

	sort.Strings(patterns)
	return patterns
}

func normalizeKeywords(keywords []string) []string {
	result := make([]string, 0, len(keywords))
	seen := map[string]struct{}{}

	for _, keyword := range keywords {
		normalized := strings.ToLower(strings.TrimSpace(keyword))
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, normalized)
	}

	sort.Strings(result)
	return result
}

// запускает все правила линтера для переданного лог-сообщения
func checkMessage(pass *analysis.Pass, pos token.Pos, msg string) {
	checkCapitalization(pass, pos, msg)
	if containsSpecialOrEmoji(msg) {
		checkSpecialChars(pass, pos, msg)
		return
	}
	if containsNonEnglishOrSpace(msg) {
		checkEnglishOnly(pass, pos, msg)
		return
	}
	checkSensitiveData(pass, pos, msg)
}

func containsSpecialOrEmoji(msg string) bool {
	for _, r := range msg {
		if isEmoji(r) || isDisallowedSpecialChar(r) {
			return true
		}
	}
	return false
}

func containsNonEnglishOrSpace(msg string) bool {
	for _, r := range msg {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == ' ') {
			return true
		}
	}
	return false
}

// проверка на заглавную букву в лог-сообщении
func checkCapitalization(pass *analysis.Pass, pos token.Pos, msg string) {
	if msg == "" {
		return
	}
	r, _ := utf8.DecodeRuneInString(msg)
	if r == utf8.RuneError {
		return
	}
	if unicode.IsUpper(r) {
		pass.Reportf(pos, "log message should start with a lowercase letter")
	}
}

// проверка на не-английские символы в лог-сообщении
func checkEnglishOnly(pass *analysis.Pass, pos token.Pos, msg string) {
	for _, r := range msg {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == ' ') {
			pass.Reportf(pos, "log message should contain only English letters and spaces, found invalid character: %c", r)
			return
		}
	}
}

// проверка на спецсимволы и эмодзи в лог-сообщении
func checkSpecialChars(pass *analysis.Pass, pos token.Pos, msg string) {
	for _, r := range msg {
		if isEmoji(r) {
			pass.Reportf(pos, "log message should not contain emoji")
			return
		}
		if isDisallowedSpecialChar(r) {
			pass.Reportf(pos, "log message should not contain special characters: %c", r)
			return
		}
	}
}

// проверка на чувствительные данные по ключевым словам
func checkSensitiveData(pass *analysis.Pass, pos token.Pos, msg string) {
	lower := strings.ToLower(msg)
	for _, keyword := range sensitiveKeywords {
		if strings.Contains(lower, keyword) {
			pass.Reportf(pos, "log message may contain sensitive data (keyword: %q)", keyword)
			return
		}
	}
}

// проверка, является ли символ эмодзи
func isEmoji(r rune) bool {
	return (r >= 0x1F600 && r <= 0x1F64F) ||
		(r >= 0x1F300 && r <= 0x1F5FF) ||
		(r >= 0x1F680 && r <= 0x1F6FF) ||
		(r >= 0x1F1E0 && r <= 0x1F1FF) ||
		(r >= 0x2600 && r <= 0x26FF) ||
		(r >= 0x2700 && r <= 0x27BF) ||
		(r >= 0xFE00 && r <= 0xFE0F) ||
		(r >= 0x1F900 && r <= 0x1F9FF) ||
		(r >= 0x1FA00 && r <= 0x1FA6F) ||
		(r >= 0x1FA70 && r <= 0x1FAFF) ||
		(r >= 0x200D && r <= 0x200D) ||
		(r >= 0x231A && r <= 0x231B) ||
		(r >= 0x23E9 && r <= 0x23F3) ||
		(r >= 0x23F8 && r <= 0x23FA)
}

// проверка, является ли символ запрещённым спецсимволом
func isDisallowedSpecialChar(r rune) bool {
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		return false
	}

	allowed := " "
	for _, a := range allowed {
		if r == a {
			return false
		}
	}

	return true
}
