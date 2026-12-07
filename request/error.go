package request

import "fmt"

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
	if e.ErrorCode != "" && e.ErrorMessage != "" {
		return fmt.Sprintf("%s: %s", e.ErrorCode, e.ErrorMessage)
	}
	if e.ErrorMessage != "" {
		return e.ErrorMessage
	}
	if e.ErrorCode != "" {
		return e.ErrorCode
	}
	return fmt.Sprintf("epic games rest error (status %d)", e.StatusCode)
}
