// Package apperror defines transport-independent application errors.
package apperror

// Error contains only messages and details safe to return to API clients.
type Error struct {
	RetryAfter int
	Status     int
	Message    string
	Data       any
	Errors     []string
}

func (e *Error) Error() string              { return e.Message }
func New(status int, message string) *Error { return &Error{Status: status, Message: message} }
func BadRequest(message string) *Error      { return New(400, message) }
func Validation(fields map[string]string) *Error {
	return &Error{Status: 400, Message: "Validation failed", Data: fields}
}
func Unauthorized(message string) *Error { return New(401, message) }
func Forbidden(message string) *Error    { return New(403, message) }
func NotFound(message string) *Error     { return New(404, message) }
func Conflict(message string) *Error     { return New(409, message) }
func RateLimit(message string) *Error    { return New(429, message) }

func Unavailable(message string) *Error { return New(503, message) }
