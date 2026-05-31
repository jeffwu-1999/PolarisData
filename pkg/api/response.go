package api

import (
	"encoding/json"
	"net/http"
	"time"
)

type ErrorCode string

const (
	ErrBadRequest   ErrorCode = "BAD_REQUEST"
	ErrUnauthorized ErrorCode = "UNAUTHORIZED"
	ErrForbidden    ErrorCode = "FORBIDDEN"
	ErrNotFound     ErrorCode = "NOT_FOUND"
	ErrConflict     ErrorCode = "CONFLICT"
	ErrInternal     ErrorCode = "INTERNAL_ERROR"
	ErrValidation   ErrorCode = "VALIDATION_ERROR"
)

type Response struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	ErrorCode ErrorCode  `json:"error_code,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

func OK(data interface{}) Response {
	return Response{
		Success:   true,
		Data:      data,
		Timestamp: time.Now().Unix(),
	}
}

func OKWithRequestID(data interface{}, requestID string) Response {
	return Response{
		Success:   true,
		Data:      data,
		RequestID: requestID,
		Timestamp: time.Now().Unix(),
	}
}

func Fail(err string) Response {
	return Response{
		Success:   false,
		Error:     err,
		ErrorCode: ErrInternal,
		Timestamp: time.Now().Unix(),
	}
}

func FailWithCode(err string, code ErrorCode) Response {
	return Response{
		Success:   false,
		Error:     err,
		ErrorCode: code,
		Timestamp: time.Now().Unix(),
	}
}

func FailBadRequest(err string) Response {
	return FailWithCode(err, ErrBadRequest)
}

func FailNotFound(err string) Response {
	return FailWithCode(err, ErrNotFound)
}

func FailValidation(err string) Response {
	return FailWithCode(err, ErrValidation)
}

func WriteJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

type PagedData struct {
	Items      interface{} `json:"items"`
	Pagination Pagination  `json:"pagination"`
}

func ParsePagination(r *http.Request) Pagination {
	page := 1
	size := 20
	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := parseInt(p); err == nil && v > 0 {
			page = v
		}
	}
	if s := r.URL.Query().Get("page_size"); s != "" {
		if v, err := parseInt(s); err == nil && v > 0 && v <= 100 {
			size = v
		}
	}
	return Pagination{Page: page, PageSize: size}
}

func parseInt(s string) (int, error) {
	var v int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, nil
		}
		v = v*10 + int(c-'0')
	}
	return v, nil
}