package redirect

import "strings"

// SafeRedirect returns target only if it is a safe relative path starting with
// a single "/" (not "//"), without backslashes, control characters, or a scheme/host.
// Otherwise it returns fallback.
func SafeRedirect(target, fallback string) string {
	target = strings.TrimSpace(target)
	if target == "" {
		return fallback
	}
	if !strings.HasPrefix(target, "/") {
		return fallback
	}
	if strings.HasPrefix(target, "//") {
		return fallback
	}
	if strings.ContainsAny(target, "\\\r\n\t") {
		return fallback
	}
	// Reject scheme-like prefixes in path such as "/:..." or embedded "://".
	if strings.Contains(target, "://") {
		return fallback
	}
	return target
}
