package cli

import (
	"os"
	"strings"

	"github.com/mozaru/mede-cli/internal/shared"
)

// HandleError logs diagnostic context to stderr, prints a friendly error
// according to --json mode, and returns a non-zero exit code.
func HandleError(err error) int {
	if err == nil {
		return 0
	}
	if strings.EqualFold(os.Getenv("MEDE_DEBUG"), "true") {
		shared.LogErr("CLI failure: %+v", err)
	}
	PrintError(err)
	return 1
}
