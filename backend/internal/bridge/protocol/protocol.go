package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"time"
	"unicode/utf8"
)

const (
	Version = 1

	MaxRequestBytes  = 1024 * 1024
	MaxResponseBytes = 4 * 1024 * 1024

	MaxRequestIDLength = 64
	MaxActionLength    = 96
	MaxJSONDepth       = 32

	DefaultTimeoutMS = 30000
	MaxTimeoutMS     = 120000
)

const (
	CodeInvalidArgument    = "invalid_argument"
	CodeUnsupportedVersion = "unsupported_version"
	CodeUnknownAction      = "unknown_action"
	CodeRequestTooLarge    = "request_too_large"
	CodeResponseTooLarge   = "response_too_large"
	CodeNotFound           = "not_found"
	CodeConflict           = "conflict"
	CodeFailedPrecondition = "failed_precondition"
	CodeUnauthenticated    = "unauthenticated"
	CodePermissionDenied   = "permission_denied"
	CodeUnavailable        = "unavailable"
	CodeCanceled           = "canceled"
	CodeDeadlineExceeded   = "deadline_exceeded"
	CodeBusy               = "busy"
	CodeClosed             = "closed"
	CodeInternal           = "internal"
)

var ErrInvalidJSON = errors.New("invalid JSON object")

type Request struct {
	Version   int             `json:"version"`
	RequestID string          `json:"request_id"`
	Action    string          `json:"action"`
	TimeoutMS int             `json:"timeout_ms,omitempty"`
	Params    json.RawMessage `json:"params"`
}

type ResponseError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Response struct {
	Version   int             `json:"version"`
	RequestID string          `json:"request_id"`
	OK        bool            `json:"ok"`
	Result    json.RawMessage `json:"result,omitempty"`
	Error     *ResponseError  `json:"error,omitempty"`
}

func ValidRequestID(value string) bool {
	if len(value) == 0 || len(value) > MaxRequestIDLength {
		return false
	}

	for i := 0; i < len(value); i++ {
		c := value[i]

		if (c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' {
			continue
		}

		return false
	}

	return true
}

func ValidAction(value string) bool {
	if len(value) == 0 || len(value) > MaxActionLength {
		return false
	}

	segmentStart := true

	for i := 0; i < len(value); i++ {
		c := value[i]

		if segmentStart {
			if c < 'a' || c > 'z' {
				return false
			}

			segmentStart = false
			continue
		}

		if c == '.' {
			segmentStart = true
			continue
		}

		if (c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '_' {
			continue
		}

		return false
	}

	return !segmentStart
}

func validFieldName(value string) bool {
	if len(value) == 0 {
		return false
	}

	for i := 0; i < len(value); i++ {
		c := value[i]

		if c >= 'a' && c <= 'z' {
			continue
		}

		if i > 0 &&
			((c >= '0' && c <= '9') ||
				c == '_' ||
				c == '-' ||
				c == '.') {
			continue
		}

		return false
	}

	return true
}

func DecodeRequest(raw []byte) (Request, string) {
	var request Request

	if len(raw) > MaxRequestBytes {
		return request, CodeRequestTooLarge
	}

	if err := DecodeObject(raw, &request); err != nil {
		return Request{}, CodeInvalidArgument
	}

	if !ValidRequestID(request.RequestID) {
		return Request{}, CodeInvalidArgument
	}

	if request.Version != Version {
		return request, CodeUnsupportedVersion
	}

	if !ValidAction(request.Action) {
		return request, CodeInvalidArgument
	}

	if request.TimeoutMS < 0 ||
		request.TimeoutMS > MaxTimeoutMS {
		return request, CodeInvalidArgument
	}

	params := bytes.TrimSpace(request.Params)

	if len(params) == 0 || params[0] != '{' {
		return request, CodeInvalidArgument
	}

	return request, ""
}

func (r Request) Timeout() time.Duration {
	value := r.TimeoutMS

	if value == 0 {
		value = DefaultTimeoutMS
	}

	return time.Duration(value) * time.Millisecond
}

// DecodeObject rejects unknown fields, duplicate keys, invalid UTF-8,
// excessive nesting and trailing JSON values.
func DecodeObject(raw []byte, destination any) error {
	if len(raw) == 0 ||
		len(raw) > MaxRequestBytes ||
		!utf8.Valid(raw) {
		return ErrInvalidJSON
	}

	trimmed := bytes.TrimSpace(raw)

	if len(trimmed) == 0 || trimmed[0] != '{' {
		return ErrInvalidJSON
	}

	validator := json.NewDecoder(bytes.NewReader(trimmed))
	validator.UseNumber()

	if err := validateValue(validator, 0); err != nil {
		return ErrInvalidJSON
	}

	if _, err := validator.Token(); err != io.EOF {
		return ErrInvalidJSON
	}

	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		return ErrInvalidJSON
	}

	var extra any

	if err := decoder.Decode(&extra); err != io.EOF {
		return ErrInvalidJSON
	}

	return nil
}

func validateValue(decoder *json.Decoder, depth int) error {
	if depth > MaxJSONDepth {
		return ErrInvalidJSON
	}

	token, err := decoder.Token()
	if err != nil {
		return ErrInvalidJSON
	}

	delimiter, ok := token.(json.Delim)

	if !ok {
		return nil
	}

	switch delimiter {
	case '{':
		seen := make(map[string]struct{})

		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return ErrInvalidJSON
			}

			key, ok := keyToken.(string)

			if !ok || !validFieldName(key) {
				return ErrInvalidJSON
			}

			if _, exists := seen[key]; exists {
				return ErrInvalidJSON
			}

			seen[key] = struct{}{}

			if err := validateValue(decoder, depth+1); err != nil {
				return err
			}
		}

		end, err := decoder.Token()

		if err != nil || end != json.Delim('}') {
			return ErrInvalidJSON
		}

	case '[':
		for decoder.More() {
			if err := validateValue(decoder, depth+1); err != nil {
				return err
			}
		}

		end, err := decoder.Token()

		if err != nil || end != json.Delim(']') {
			return ErrInvalidJSON
		}

	default:
		return ErrInvalidJSON
	}

	return nil
}

func Success(requestID string, result any) []byte {
	raw, err := json.Marshal(result)
	if err != nil {
		return Failure(requestID, CodeInternal)
	}

	if len(raw) > MaxResponseBytes {
		return Failure(requestID, CodeResponseTooLarge)
	}

	encoded, err := json.Marshal(Response{
		Version:   Version,
		RequestID: requestID,
		OK:        true,
		Result:    raw,
	})

	if err != nil {
		return Failure(requestID, CodeInternal)
	}

	if len(encoded) > MaxResponseBytes {
		return Failure(requestID, CodeResponseTooLarge)
	}

	return encoded
}

func Failure(requestID string, code string) []byte {
	if !ValidRequestID(requestID) {
		requestID = ""
	}

	message, ok := errorMessages[code]

	if !ok {
		code = CodeInternal
		message = errorMessages[CodeInternal]
	}

	encoded, _ := json.Marshal(Response{
		Version:   Version,
		RequestID: requestID,
		OK:        false,
		Error: &ResponseError{
			Code:    code,
			Message: message,
		},
	})

	return encoded
}

var errorMessages = map[string]string{
	CodeInvalidArgument:    "The request contains invalid arguments.",
	CodeUnsupportedVersion: "The requested protocol version is not supported.",
	CodeUnknownAction:      "The requested action is not supported.",
	CodeRequestTooLarge:    "The request exceeds the supported size.",
	CodeResponseTooLarge:   "The response exceeds the supported size. Request a smaller page.",
	CodeNotFound:           "The requested resource was not found.",
	CodeConflict:           "The requested operation conflicts with current data.",
	CodeFailedPrecondition: "The required conditions for this operation are not satisfied.",
	CodeUnauthenticated:    "Authentication or vault access is required.",
	CodePermissionDenied:   "The requested operation is not permitted.",
	CodeUnavailable:        "The requested service is unavailable.",
	CodeCanceled:           "The operation was canceled.",
	CodeDeadlineExceeded:   "The operation exceeded its time limit.",
	CodeBusy:               "The application is processing its maximum number of concurrent requests.",
	CodeClosed:             "The application dispatcher is closed.",
	CodeInternal:           "An internal application error occurred.",
}
