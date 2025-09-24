package controllers

// ErrorResponse is a generic error payload
type ErrorResponse struct {
    Error string `json:"error" example:"invalid request"`
}

// MessageResponse is a simple message payload
type MessageResponse struct {
    Message string `json:"message" example:"ok"`
}


