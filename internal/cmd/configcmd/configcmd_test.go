package configcmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-cli-collective/hubspot-cli/internal/cmd/root"
)

func TestShowRedactsTheToken(t *testing.T) {
	for _, token := range []string{"abc", "abcd-dummy-token-wxyz"} {
		for _, format := range []string{"table", "json", "plain"} {
			t.Run(token+" "+format, func(t *testing.T) {
				t.Setenv("HUBSPOT_ACCESS_TOKEN", token)
				var stdout, stderr bytes.Buffer
				cmd := newShowCmd(&root.Options{Output: format, NoColor: true, Stdout: &stdout, Stderr: &stderr})
				cmd.SetArgs(nil)
				require.NoError(t, cmd.Execute())
				assert.Contains(t, stdout.String(), "<redacted>")
				for _, part := range []string{"abc", "wxyz"} {
					assert.NotContains(t, stdout.String()+stderr.String(), part)
				}
			})
		}
	}
}
