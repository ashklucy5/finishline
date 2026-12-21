package semantic

// finishlineEvaluationResponseSchema is the strict JSON Schema used by Groq's
// GPT-OSS 120B structured-output mode. Go still performs the authoritative
// semantic, evidence, digest, rubric, and dependency validation afterward.
const finishlineEvaluationResponseSchema = `{
  "type": "object",
  "properties": {
    "version": {"type": "integer", "enum": [1]},
    "request_digest": {"type": "string"},
    "findings": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "criterion": {
            "type": "string",
            "enum": ["outcome", "method", "prerequisites", "resources_and_constraints", "dependencies", "verification"]
          },
          "coverage": {
            "type": "string",
            "enum": ["unassessed", "unresolved", "partial", "resolved", "not_applicable"]
          },
          "critical_gap": {"type": "boolean"},
          "reason": {"type": "string"},
          "evidence_ref": {"type": "string"}
        },
        "required": ["criterion", "coverage", "critical_gap", "reason", "evidence_ref"],
        "additionalProperties": false
      }
    },
    "questions": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "key": {"type": "string"},
          "criterion": {
            "type": "string",
            "enum": ["outcome", "method", "prerequisites", "resources_and_constraints", "dependencies", "verification"]
          },
          "prompt": {"type": "string"},
          "reason": {"type": "string"},
          "suggestions": {"type": "array", "items": {"type": "string"}}
        },
        "required": ["key", "criterion", "prompt", "reason", "suggestions"],
        "additionalProperties": false
      }
    },
    "plan": {
      "type": "object",
      "properties": {
        "outcome": {"type": "string"},
        "evidence": {"type": "string"},
        "how_suggestion": {"type": "string"},
        "how_suggestion_reason": {"type": "string"},
        "actions": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "title": {"type": "string"},
              "after": {"type": "array", "items": {"type": "integer"}},
              "minutes": {"type": "integer"},
              "spend": {"type": "boolean"},
              "wait_for": {"type": "string"}
            },
            "required": ["title", "after", "minutes", "spend", "wait_for"],
            "additionalProperties": false
          }
        }
      },
      "required": ["outcome", "evidence", "how_suggestion", "how_suggestion_reason", "actions"],
      "additionalProperties": false
    }
  },
  "required": ["version", "request_digest", "findings", "questions", "plan"],
  "additionalProperties": false
}`
