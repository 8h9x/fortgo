package request

import (
	"cmp"
	"errors"
	"fmt"
	"net/http"
)

// EpicGamesRestError is returned for every unsuccessful HTTP response.
type EpicGamesRestError struct {
	StatusCode         int            `json:"-"`
	ErrorCode          string         `json:"errorCode"`
	ErrorMessage       string         `json:"errorMessage"`
	NumericErrorCode   int            `json:"numericErrorCode"`
	OriginatingService string         `json:"originatingService"`
	MessageVars        []string       `json:"messageVars,omitempty"`
	Intent             string         `json:"intent"`
	Continuation       string         `json:"continuation,omitempty"`
	ContinuationURL    string         `json:"continuationUrl,omitempty"`
	CorrectiveAction   string         `json:"correctiveAction,omitempty"`
	ValidationFailures map[string]any `json:"validationFailures,omitempty"`
}

func (e *EpicGamesRestError) Error() string {
	message := cmp.Or(e.ErrorMessage, http.StatusText(e.StatusCode), "unknown error")
	if e.ErrorCode == "" {
		return fmt.Sprintf("unexpected HTTP status %d: %s", e.StatusCode, message)
	}
	return e.ErrorCode + ": " + message
}

// HasErrorCode reports whether err is, or wraps, an [EpicGamesRestError] with
// the given code. Known codes are listed in the consts package.
func HasErrorCode(err error, code string) bool {
	apiErr, ok := errors.AsType[*EpicGamesRestError](err)
	return ok && apiErr.ErrorCode == code
}
