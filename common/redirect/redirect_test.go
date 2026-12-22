package redirect

import "testing"

func TestSafeRedirect(t *testing.T) {
	tests := []struct {
		target   string
		fallback string
		want     string
	}{
		{"/dashboard", "/", "/dashboard"},
		{"/articles/hello-world?page=2", "/", "/articles/hello-world?page=2"},
		{"", "/", "/"},
		{"//evil.com", "/", "/"},
		{"https://evil.com", "/", "/"},
		{"http://evil.com/path", "/", "/"},
		{"javascript:alert(1)", "/", "/"},
		{"/\\evil.com", "/", "/"},
		{"/foo\r\nSet-Cookie: a=b", "/", "/"},
		{"relative/path", "/", "/"},
		{"/path?next=https://other.com", "/", "/"},
	}

	for _, tc := range tests {
		if got := SafeRedirect(tc.target, tc.fallback); got != tc.want {
			t.Errorf("SafeRedirect(%q, %q) = %q, want %q", tc.target, tc.fallback, got, tc.want)
		}
	}
}
