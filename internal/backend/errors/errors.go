package errors

import "time"

type ErrorResponse struct {
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestampв"`
}

var ErrReadingRequest = "error reading request"
var ErrCreatingUser = "error creating user"
var ErrGettingUser = "error getting user"
