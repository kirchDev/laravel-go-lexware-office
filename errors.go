package lexwareoffice

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"go.laravel.com/httpclient"
)

// LexwareOfficeException is the common base of all upstream errors.
// Status is zero when no HTTP response was received.
type LexwareOfficeException struct {
	Message  string
	Status   int
	Response map[string]any
	Cause    error
}

func (e *LexwareOfficeException) Error() string   { return e.Message }
func (e *LexwareOfficeException) Unwrap() error   { return e.Cause }
func (e *LexwareOfficeException) StatusCode() int { return e.Status }

// Validation represents HTTP 400, 406 or 422.
type Validation struct{ *LexwareOfficeException }

// Unauthorized means the API key was absent or the server rejected access.
type Unauthorized struct{ *LexwareOfficeException }

// NotFound represents HTTP 404.
type NotFound struct{ *LexwareOfficeException }

// Conflict represents HTTP 409, including stale revisions.
type Conflict struct{ *LexwareOfficeException }

// RateLimited means the local pacing wait timed out or the HTTP 429 retry
// budget was exhausted.
type RateLimited struct{ *LexwareOfficeException }

// Server is a final HTTP 5xx response.
type Server struct{ *LexwareOfficeException }

// Connection wraps a failed HTTP attempt and its transport cause.
type Connection struct{ *LexwareOfficeException }

// SubscriptionReplacementFailed means deletion succeeded and creating the
// replacement failed. DeletedID is the ID that no longer exists.
type SubscriptionReplacementFailed struct {
	*LexwareOfficeException
	DeletedID string
}

func (e *Validation) Unwrap() error                    { return e.LexwareOfficeException }
func (e *Unauthorized) Unwrap() error                  { return e.LexwareOfficeException }
func (e *NotFound) Unwrap() error                      { return e.LexwareOfficeException }
func (e *Conflict) Unwrap() error                      { return e.LexwareOfficeException }
func (e *RateLimited) Unwrap() error                   { return e.LexwareOfficeException }
func (e *Server) Unwrap() error                        { return e.LexwareOfficeException }
func (e *Connection) Unwrap() error                    { return e.LexwareOfficeException }
func (e *SubscriptionReplacementFailed) Unwrap() error { return e.LexwareOfficeException }

// Issues returns the server's regular or legacy issue objects in order.
func (e *Validation) Issues() []map[string]any {
	details := e.Response["details"]
	if details == nil {
		details = e.Response["IssueList"]
	}
	values, _ := details.([]any)
	issues := make([]map[string]any, 0, len(values))
	for _, value := range values {
		if issue, ok := value.(map[string]any); ok {
			issues = append(issues, issue)
		}
	}
	return issues
}

func exception(message string, status int, cause error) *LexwareOfficeException {
	return &LexwareOfficeException{Message: message, Status: status, Response: map[string]any{}, Cause: cause}
}

func httpFailure(response *httpclient.Response) error {
	base := exception(fmt.Sprintf("Lexware Office HTTP %d", response.Status), response.Status, nil)
	var object map[string]any
	decoder := json.NewDecoder(bytes.NewReader(response.Body))
	decoder.UseNumber()
	if json.Valid(response.Body) && decoder.Decode(&object) == nil && object != nil {
		base.Response = object
		if message, ok := object["message"].(string); ok {
			base.Message = message
		}
	}
	switch response.Status {
	case 400, 406, 422:
		return &Validation{base}
	case 401, 403:
		return &Unauthorized{base}
	case 404:
		return &NotFound{base}
	case 409:
		return &Conflict{base}
	case 429:
		return &RateLimited{base}
	}
	if response.ServerError() {
		return &Server{base}
	}
	return base
}

func replacementFailure(id string, err error) error {
	base := exception(fmt.Sprintf("Subscription %s was deleted. Check subscriptions before retrying creation.", id), 0, err)
	var upstream *LexwareOfficeException
	if errors.As(err, &upstream) {
		base.Status, base.Response = upstream.Status, upstream.Response
	}
	return &SubscriptionReplacementFailed{LexwareOfficeException: base, DeletedID: id}
}
