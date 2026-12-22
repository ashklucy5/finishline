package protocol

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDecodeRequest(t *testing.T) {
	raw := []byte(`{
		"version": 1,
		"request_id": "request-001",
		"action": "project.list",
		"params": {}
	}`)

	request, failure := DecodeRequest(raw)

	if failure != "" {
		t.Fatalf("unexpected failure: %s", failure)
	}

	if request.Version != Version ||
		request.RequestID != "request-001" ||
		request.Action != "project.list" {
		t.Fatalf("unexpected request: %+v", request)
	}

	if request.Timeout() != 30*time.Second {
		t.Fatalf("unexpected default timeout: %s", request.Timeout())
	}
}

func TestDecodeRequestRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		code string
	}{
		{
			name: "unsupported_version",
			raw:  `{"version":2,"request_id":"req","action":"project.list","params":{}}`,
			code: CodeUnsupportedVersion,
		},
		{
			name: "duplicate_version",
			raw:  `{"version":1,"version":2,"request_id":"req","action":"project.list","params":{}}`,
			code: CodeInvalidArgument,
		},
		{
			name: "duplicate_nested_key",
			raw:  `{"version":1,"request_id":"req","action":"project.list","params":{"limit":1,"limit":2}}`,
			code: CodeInvalidArgument,
		},
		{
			name: "unknown_envelope_field",
			raw:  `{"version":1,"request_id":"req","action":"project.list","params":{},"secret":true}`,
			code: CodeInvalidArgument,
		},
		{
			name: "null_params",
			raw:  `{"version":1,"request_id":"req","action":"project.list","params":null}`,
			code: CodeInvalidArgument,
		},
		{
			name: "missing_params",
			raw:  `{"version":1,"request_id":"req","action":"project.list"}`,
			code: CodeInvalidArgument,
		},
		{
			name: "array_params",
			raw:  `{"version":1,"request_id":"req","action":"project.list","params":[]}`,
			code: CodeInvalidArgument,
		},
		{
			name: "invalid_request_id",
			raw:  `{"version":1,"request_id":"invalid id","action":"project.list","params":{}}`,
			code: CodeInvalidArgument,
		},
		{
			name: "negative_timeout",
			raw:  `{"version":1,"request_id":"req","action":"project.list","timeout_ms":-1,"params":{}}`,
			code: CodeInvalidArgument,
		},
		{
			name: "excessive_timeout",
			raw:  `{"version":1,"request_id":"req","action":"project.list","timeout_ms":120001,"params":{}}`,
			code: CodeInvalidArgument,
		},
		{
			name: "uppercase_field",
			raw:  `{"Version":1,"request_id":"req","action":"project.list","params":{}}`,
			code: CodeInvalidArgument,
		},
		{
			name: "trailing_document",
			raw:  `{"version":1,"request_id":"req","action":"project.list","params":{}} {}`,
			code: CodeInvalidArgument,
		},
		{
			name: "malformed",
			raw:  `{"version":`,
			code: CodeInvalidArgument,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, failure := DecodeRequest([]byte(test.raw))

			if failure != test.code {
				t.Fatalf(
					"wanted %q, got %q",
					test.code,
					failure,
				)
			}
		})
	}
}

func TestProtocolPayloadLimits(t *testing.T) {
	raw := []byte(strings.Repeat("a", MaxRequestBytes+1))

	_, failure := DecodeRequest(raw)

	if failure != CodeRequestTooLarge {
		t.Fatalf("unexpected request error: %s", failure)
	}

	encoded := Success(
		"request-001",
		strings.Repeat("a", MaxResponseBytes+1),
	)

	var response Response

	if err := json.Unmarshal(encoded, &response); err != nil {
		t.Fatal(err)
	}

	if response.OK ||
		response.Error == nil ||
		response.Error.Code != CodeResponseTooLarge {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestDecodeObjectRejectsExcessiveNesting(t *testing.T) {
	raw := `{"value":` +
		strings.Repeat("[", MaxJSONDepth+2) +
		"0" +
		strings.Repeat("]", MaxJSONDepth+2) +
		"}"

	var destination map[string]any

	if err := DecodeObject([]byte(raw), &destination); err == nil {
		t.Fatal("excessive nesting was accepted")
	}
}

func TestProtocolRejectsInvalidUTF8(t *testing.T) {
	raw := []byte{'{', '"', 'a', '"', ':', '"', 0xff, '"', '}'}

	var destination map[string]any

	if err := DecodeObject(raw, &destination); err == nil {
		t.Fatal("invalid UTF-8 was accepted")
	}
}

func TestProtocolFailureSanitizesUnknownCode(t *testing.T) {
	raw := Failure(
		"request-001",
		"sensitive database failure",
	)

	var response Response

	if err := json.Unmarshal(raw, &response); err != nil {
		t.Fatal(err)
	}

	if response.Error == nil ||
		response.Error.Code != CodeInternal {
		t.Fatalf("unexpected response: %+v", response)
	}

	if strings.Contains(string(raw), "sensitive") {
		t.Fatal("internal information was exposed")
	}
}

func FuzzDecodeRequest(f *testing.F) {
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"version":1,"request_id":"req","action":"project.list","params":{}}`))
	f.Add([]byte(`{"version":1,"version":2}`))
	f.Add([]byte{0xff, 0xfe})

	f.Fuzz(func(t *testing.T, raw []byte) {
		request, failure := DecodeRequest(raw)

		if failure != "" {
			return
		}

		if request.Version != Version {
			t.Fatal("unsupported version was accepted")
		}

		if !ValidRequestID(request.RequestID) {
			t.Fatal("invalid request ID was accepted")
		}

		if !ValidAction(request.Action) {
			t.Fatal("invalid action was accepted")
		}

		if request.Timeout() <= 0 ||
			request.Timeout() > MaxTimeoutMS*time.Millisecond {
			t.Fatal("invalid request timeout")
		}
	})
}
