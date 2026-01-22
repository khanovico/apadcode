package utils

import "strings"

func ParseCommaList(val string) []string {
	val = strings.TrimSpace(val)
	if val == "" {
		return []string{}
	}
	parts := strings.Split(val, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}

func FilterList(list []string, allowed map[string]bool) []string {
	if len(list) == 0 {
		return list
	}
	filtered := make([]string, 0, len(list))
	for _, item := range list {
		if allowed[item] {
			filtered = append(filtered, item)
		}
	}
	return filtered
}
