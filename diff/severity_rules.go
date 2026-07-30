package diff

import (
	"fmt"
	"strings"
)

// Breaking keywords in config keys
var breakingKeys = map[string]bool{
	"ports":        true,
	"volumes":      true,
	"restart":      true,
	"privileged":   true,
	"cap_add":      true,
	"cap_drop":     true,
	"seccomp":      true,
	"apparmor":     true,
	"network_mode": true,
	"dns":          true,
	"extra_hosts":  true,
}

var moderateKeys = map[string]bool{
	"image":       true,
	"environment": true,
	"command":     true,
	"entrypoint":  true,
	"depends_on":  true,
	"replicas":    true,
	"resources":   true,
	"limits":      true,
	"requests":    true,
}

func classifyRemoval(path string, value interface{}) Severity {
	if matchBreaking(path) {
		return Breaking
	}
	if matchModerate(path) {
		return Moderate
	}
	return Safe
}

func classifyAddition(path string, value interface{}) Severity {
	lower := strings.ToLower(path)

	if strings.Contains(lower, "privileged") || strings.Contains(lower, "cap_add") {
		return Breaking
	}
	if strings.Contains(lower, "port") || strings.Contains(lower, "expose") {
		return Moderate
	}
	if strings.Contains(lower, "volume") || strings.Contains(lower, "mount") {
		return Moderate
	}

	for k := range breakingKeys {
		if strings.Contains(lower, strings.ToLower(k)) {
			return Breaking
		}
	}

	return Safe
}

func classifyModification(path string, oldVal, newVal interface{}) Severity {
	if matchBreaking(path) {
		return Breaking
	}
	if matchModerate(path) {
		return Moderate
	}
	return Safe
}

func matchBreaking(path string) bool {
	parts := strings.Split(path, ".")
	for _, p := range parts {
		if breakingKeys[p] {
			return true
		}
	}
	lower := strings.ToLower(path)
	return containsAny(lower, "volume", "mount", "cap", "secur", "privilege")
}

func matchModerate(path string) bool {
	parts := strings.Split(path, ".")
	for _, p := range parts {
		if moderateKeys[p] {
			return true
		}
	}
	lower := strings.ToLower(path)
	return containsAny(lower, "image", "env", "command", "restart", "depend", "resource")
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func isTagBump(old, new string) bool {
	oldParts := strings.SplitN(old, ":", 2)
	newParts := strings.SplitN(new, ":", 2)
	if len(oldParts) == 2 && len(newParts) == 2 {
		return oldParts[0] == newParts[0]
	}
	return false
}

func SeverityString(s Severity) string {
	return fmt.Sprintf("%v", s)
}
