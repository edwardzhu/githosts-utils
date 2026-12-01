package githosts

import (
	"runtime"
	"strings"
)

// pathSafeDomain returns a repository domain that can be used as a path element.
// Domains may include a port (e.g. "host:3000"), and ':' is not a valid path
// character on Windows, so it is replaced there. Other platforms keep the domain
// unchanged to preserve the existing backup directory layout.
func pathSafeDomain(domain string) string {
	if runtime.GOOS != "windows" {
		return domain
	}

	return strings.ReplaceAll(domain, ":", "_")
}
