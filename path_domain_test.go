package githosts

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPathSafeDomain(t *testing.T) {
	t.Parallel()

	require.Equal(t, "github.com", pathSafeDomain("github.com"))

	if runtime.GOOS == "windows" {
		require.Equal(t, "127.0.0.1_8080", pathSafeDomain("127.0.0.1:8080"))

		return
	}

	// keep existing on-disk layout on platforms that permit ':' in paths
	require.Equal(t, "127.0.0.1:8080", pathSafeDomain("127.0.0.1:8080"))
}
