package api

import "net/http"

const (
	ErrorBadJSON                = "bad_json"
	ErrorLanguageRequired       = "language_required"
	ErrorUnknownLanguage        = "unknown_language"
	ErrorSourceRequired         = "source_required"
	ErrorSourceTooLarge         = "source_too_large"
	ErrorTestsRequired          = "tests_required"
	ErrorTooManyTests           = "too_many_tests"
	ErrorExpectedStdoutRequired = "expected_stdout_required"
	ErrorStdinTooLarge          = "stdin_too_large"
	ErrorExpectedStdoutTooLarge = "expected_stdout_too_large"
	ErrorInvalidFilename        = "invalid_filename"
	ErrorDisallowedFlag         = "disallowed_flag"
	ErrorLimitOutOfRange        = "limit_out_of_range"
	ErrorRequestTooLarge        = "request_too_large"
	ErrorMethodNotAllowed       = "method_not_allowed"
	ErrorWorkspace              = "workspace_error"
	ErrorSandbox                = "sandbox_error"
	ErrorInternal               = "internal_error"
)

// ErrorResponse is the JSON shape returned for request errors.
type ErrorResponse struct {
	Error APIError `json:"error"`
}

// APIError gives clients a stable code plus a readable message.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeAPIError(w http.ResponseWriter, statusCode int, code, message string) {
	writeJSON(w, statusCode, ErrorResponse{
		Error: APIError{
			Code:    code,
			Message: message,
		},
	})
}
