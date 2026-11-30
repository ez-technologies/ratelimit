package ratelimit

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadmeSaysPackageIsRateLimitingHelpers(t *testing.T) {
	b, err := os.ReadFile("README.md")
	assert.NoError(t, err)
	found := false
	for _, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == "This package is rate limiting helpers." {
			found = true
		}
	}
	assert.True(t, found, "README.md must contain the line %q", "This package is rate limiting helpers.")
}
