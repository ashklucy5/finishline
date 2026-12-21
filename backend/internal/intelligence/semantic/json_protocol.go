package semantic

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"strconv"
	"unicode/utf8"

	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective"
)

const (
	MaxResponseBytes = 1024 * 1024
	maxJSONDepth     = 16
)

// checkJSON rejects duplicate object keys (including escaped equivalents),
// excessive nesting, invalid UTF-8, lone surrogate escapes and trailing data.
func checkJSON(raw []byte) error {
	if len(raw) == 0 ||
		len(raw) > MaxResponseBytes ||
		!utf8.Valid(raw) {
		return ErrInvalidResponse
	}

	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()

	if err := scanValue(d, 0); err != nil {
		return ErrInvalidResponse
	}

	if _, err := d.Token(); err != io.EOF ||
		!validSurrogates(raw) {
		return ErrInvalidResponse
	}

	return nil
}

func scanValue(d *json.Decoder, depth int) error {
	if depth > maxJSONDepth {
		return ErrInvalidResponse
	}

	token, err := d.Token()
	if err != nil {
		return err
	}

	switch token {
	case json.Delim('{'):
		seen := make(map[string]bool)

		for d.More() {
			key, err := d.Token()
			if err != nil {
				return err
			}

			name, ok := key.(string)
			if !ok || seen[name] {
				return ErrInvalidResponse
			}

			seen[name] = true

			if err := scanValue(d, depth+1); err != nil {
				return err
			}
		}

	case json.Delim('['):
		for d.More() {
			if err := scanValue(d, depth+1); err != nil {
				return err
			}
		}

	default:
		if _, ok := token.(json.Delim); ok {
			return ErrInvalidResponse
		}

		return nil
	}

	_, err = d.Token()

	return err
}

// The token scan has already validated JSON escape syntax. Go's JSON decoder
// otherwise replaces unpaired UTF-16 surrogate escapes with U+FFFD.
func validSurrogates(raw []byte) bool {
	for i := 0; i < len(raw); i++ {
		if raw[i] != '\\' {
			continue
		}

		i++

		if i >= len(raw) {
			return false
		}

		if raw[i] != 'u' {
			continue
		}

		if i+4 >= len(raw) {
			return false
		}

		v, err := strconv.ParseUint(
			string(raw[i+1:i+5]),
			16,
			16,
		)
		if err != nil {
			return false
		}

		i += 4

		if v >= 0xDC00 && v <= 0xDFFF {
			return false
		}

		if v >= 0xD800 && v <= 0xDBFF {
			if i+6 >= len(raw) ||
				raw[i+1] != '\\' ||
				raw[i+2] != 'u' {
				return false
			}

			low, err := strconv.ParseUint(
				string(raw[i+3:i+7]),
				16,
				16,
			)
			if err != nil ||
				low < 0xDC00 ||
				low > 0xDFFF {
				return false
			}

			i += 6
		}
	}

	return true
}

type jsonObject map[string]json.RawMessage

// exactObject is used only after checkJSON has rejected duplicate keys.
// Every declared field is required, case-sensitive and non-null.
func exactObject(
	raw []byte,
	fields ...string,
) (jsonObject, error) {
	var obj jsonObject

	if err := json.Unmarshal(raw, &obj); err != nil ||
		obj == nil ||
		len(obj) != len(fields) {
		return nil, ErrInvalidResponse
	}

	for _, key := range fields {
		v, ok := obj[key]

		if !ok ||
			bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return nil, ErrInvalidResponse
		}
	}

	return obj, nil
}

func arrayItems(
	raw []byte,
	max int,
) ([]json.RawMessage, error) {
	var items []json.RawMessage

	if err := json.Unmarshal(raw, &items); err != nil ||
		items == nil ||
		len(items) > max {
		return nil, ErrInvalidResponse
	}

	for _, item := range items {
		if bytes.Equal(
			bytes.TrimSpace(item),
			[]byte("null"),
		) {
			return nil, ErrInvalidResponse
		}
	}

	return items, nil
}

func requestForStage(
	r Request,
	stage Stage,
) (RequestDocument, error) {
	d, err := r.Document()

	if err != nil ||
		d.Version != ProtocolVersion ||
		d.Stage != stage ||
		d.Policy != objective.RubricV1 {
		return RequestDocument{}, ErrInvalidRequest
	}

	switch stage {
	case AssessStage:
		if d.Assessment != nil {
			return RequestDocument{}, ErrInvalidRequest
		}

	case QuestionStage:
		if d.Assessment == nil ||
			!d.Assessment.ScoreKnown ||
			d.Assessment.Decision != objective.Clarify {
			return RequestDocument{}, ErrInvalidRequest
		}

	default:
		return RequestDocument{}, ErrInvalidRequest
	}

	return d, nil
}

func digestText(r Request) string {
	digest := r.Digest()

	return hex.EncodeToString(digest[:])
}

func responseItems(
	r Request,
	stage Stage,
	raw []byte,
	field string,
	max int,
) ([]json.RawMessage, error) {
	if _, err := requestForStage(r, stage); err != nil {
		return nil, err
	}

	if err := checkJSON(raw); err != nil {
		return nil, err
	}

	obj, err := exactObject(
		raw,
		"version",
		"stage",
		"request_digest",
		field,
	)
	if err != nil {
		return nil, err
	}

	var version int
	var actualStage Stage
	var digest string

	if json.Unmarshal(obj["version"], &version) != nil ||
		version != ProtocolVersion ||
		json.Unmarshal(obj["stage"], &actualStage) != nil ||
		actualStage != stage ||
		json.Unmarshal(obj["request_digest"], &digest) != nil ||
		digest != digestText(r) {
		return nil, ErrInvalidResponse
	}

	return arrayItems(obj[field], max)
}

type wireFinding struct {
	Criterion   objective.Criterion `json:"criterion"`
	Coverage    objective.Coverage  `json:"coverage"`
	CriticalGap bool                `json:"critical_gap"`
	Reason      string              `json:"reason"`
	EvidenceRef string              `json:"evidence_ref"`
}

// DecodeAssessment verifies the wire envelope and shape. The existing driver
// still validates rubric, evidence and semantic-policy invariants.
func DecodeAssessment(
	r Request,
	raw []byte,
) (AssessmentResponse, error) {
	items, err := responseItems(
		r,
		AssessStage,
		raw,
		"findings",
		len(objective.Rubric()),
	)
	if err != nil {
		return AssessmentResponse{}, err
	}

	out := AssessmentResponse{
		RequestDigest: r.Digest(),
		Findings: make(
			[]objective.Finding,
			0,
			len(items),
		),
	}

	for _, item := range items {
		if _, err := exactObject(
			item,
			"criterion",
			"coverage",
			"critical_gap",
			"reason",
			"evidence_ref",
		); err != nil {
			return AssessmentResponse{}, err
		}

		var f wireFinding

		if err := json.Unmarshal(item, &f); err != nil {
			return AssessmentResponse{}, ErrInvalidResponse
		}

		out.Findings = append(
			out.Findings,
			objective.Finding(f),
		)
	}

	return out, nil
}

type wireQuestion struct {
	Key         string              `json:"key"`
	Criterion   objective.Criterion `json:"criterion"`
	Prompt      string              `json:"prompt"`
	Reason      string              `json:"reason"`
	Suggestions []string            `json:"suggestions"`
}

func DecodeQuestions(
	r Request,
	raw []byte,
) (QuestionResponse, error) {
	items, err := responseItems(
		r,
		QuestionStage,
		raw,
		"questions",
		objective.MaxClarificationResponses,
	)
	if err != nil {
		return QuestionResponse{}, err
	}

	out := QuestionResponse{
		RequestDigest: r.Digest(),
		Questions: make(
			[]objective.QuestionSpec,
			0,
			len(items),
		),
	}

	for _, item := range items {
		obj, err := exactObject(
			item,
			"key",
			"criterion",
			"prompt",
			"reason",
			"suggestions",
		)
		if err != nil {
			return QuestionResponse{}, err
		}

		if _, err := arrayItems(
			obj["suggestions"],
			objective.MaxSuggestions,
		); err != nil {
			return QuestionResponse{}, err
		}

		var q wireQuestion

		if err := json.Unmarshal(item, &q); err != nil {
			return QuestionResponse{}, ErrInvalidResponse
		}

		out.Questions = append(
			out.Questions,
			objective.QuestionSpec(q),
		)
	}

	return out, nil
}
