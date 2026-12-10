package configcmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaskToken(t *testing.T) {
	assert.Empty(t, maskToken(""))
	for _, token := range []string{"abc", "abcd1234567890efghijklmnopqrstuv"} {
		assert.Equal(t, "<redacted>", maskToken(token))
	}
}
