package formaterror

import (
	"errors"
	"strings"
)

func FormatError(err string) error {
	if strings.Contains(err, "invalid character") {
		return errors.New("Invalid Character") //nolint:staticcheck // ST1005: user-facing API message, kept for compatibility
	}
	if strings.Contains(err, "json") {
		return errors.New("Json Error") //nolint:staticcheck // ST1005: user-facing API message, kept for compatibility
	}
	return errors.New("Incorrect Details") //nolint:staticcheck // ST1005: user-facing API message, kept for compatibility
}
