package tests

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func validateField(value string) (string, bool) {
	v := strings.TrimSpace(value)
	if v == "" || len([]rune(v)) > 200 {
		return "", false
	}
	return v, true
}

func TestValidateField(t *testing.T) {
	cases := []struct {
		in  string
		ok  bool
		out string
	}{
		{"Backend", true, "Backend"},
		{"  Backend  ", true, "Backend"},
		{"", false, ""},
		{"   ", false, ""},
		{strings.Repeat("a", 201), false, ""},
		{strings.Repeat("a", 200), true, strings.Repeat("a", 200)},
	}
	for _, c := range cases {
		out, ok := validateField(c.in)
		require.Equal(t, c.ok, ok, "input=%q", c.in)
		require.Equal(t, c.out, out, "input=%q", c.in)
	}
}
