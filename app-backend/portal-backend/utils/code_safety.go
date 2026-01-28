package utils

import (
	"fmt"
	"regexp"
	"strings"
)

var dangerousKeywords = []string{
	"eval", "exec", "compile", "__import__",
	"os", "subprocess", "socket", "shutil",
	"pathlib", "sys", "ctypes", "pickle",
	"importlib", "multiprocessing", "threading",
	"open", "getattr", "setattr", "globals", "locals",
}

func ContainsDangerousKeyword(code string) (bool, string) {
	codeLower := strings.ToLower(code)
	for _, keyword := range dangerousKeywords {
		var pattern string
		if strings.HasPrefix(keyword, "__") && strings.HasSuffix(keyword, "__") {
			pattern = regexp.QuoteMeta(keyword)
		} else {
			pattern = fmt.Sprintf(`\b%s\b`, regexp.QuoteMeta(keyword))
		}
		matched, err := regexp.MatchString(pattern, codeLower)
		if err == nil && matched {
			return true, keyword
		}
	}
	return false, ""
}

