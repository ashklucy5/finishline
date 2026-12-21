package semantic

const finishlineEvaluationV2ResponseSchema = `{
  "type": "object",
  "properties": {
    "version": {
      "type": "integer",
      "enum": [2]
    },
    "request_digest": {
      "type": "string"
    },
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
    "goal_assessments": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "goal_ref": {"type": "string"},
          "coverage": {
            "type": "string",
            "enum": ["unassessed", "unresolved", "partial", "resolved"]
          },
          "reason": {"type": "string"},
          "evidence_refs": {
            "type": "array",
            "items": {"type": "string"}
          }
        },
        "required": ["goal_ref", "coverage", "reason", "evidence_refs"],
        "additionalProperties": false
      }
    },
    "questions": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "key": {"type": "string"},
          "scope": {
            "type": "string",
            "enum": ["objective", "goal", "constraint", "action"]
          },
          "target_ref": {"type": "string"},
          "prompt": {"type": "string"},
          "reason": {"type": "string"},
          "suggestions": {
            "type": "array",
            "items": {"type": "string"}
          }
        },
        "required": ["key", "scope", "target_ref", "prompt", "reason", "suggestions"],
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
        "assumptions": {
          "type": "array",
          "items": {"type": "string"}
        },
        "risks": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "description": {"type": "string"},
              "mitigation": {"type": "string"},
              "severity": {
                "type": "string",
                "enum": ["unknown", "low", "medium", "high"]
              }
            },
            "required": ["description", "mitigation", "severity"],
            "additionalProperties": false
          }
        },
        "actions": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "id": {"type": "string"},
              "title": {"type": "string"},
              "goal_refs": {
                "type": "array",
                "items": {"type": "string"}
              },
              "after": {
                "type": "array",
                "items": {"type": "string"}
              },
              "exclusive_group": {"type": "string"},
              "effort": {
                "type": "object",
                "properties": {
                  "optimistic_minutes": {"type": "integer"},
                  "likely_minutes": {"type": "integer"},
                  "pessimistic_minutes": {"type": "integer"}
                },
                "required": ["optimistic_minutes", "likely_minutes", "pessimistic_minutes"],
                "additionalProperties": false
              },
              "cost": {
                "type": "object",
                "properties": {
                  "state": {
                    "type": "string",
                    "enum": ["unknown", "no_spend", "estimated"]
                  },
                  "currency": {"type": "string"},
                  "min_minor_units": {"type": "integer"},
                  "max_minor_units": {"type": "integer"}
                },
                "required": ["state", "currency", "min_minor_units", "max_minor_units"],
                "additionalProperties": false
              },
              "external_waits": {
                "type": "array",
                "items": {
                  "type": "object",
                  "properties": {
                    "condition": {"type": "string"},
                    "blocks_action": {"type": "boolean"}
                  },
                  "required": ["condition", "blocks_action"],
                  "additionalProperties": false
                }
              },
              "completion_evidence": {"type": "string"}
            },
            "required": [
              "id",
              "title",
              "goal_refs",
              "after",
              "exclusive_group",
              "effort",
              "cost",
              "external_waits",
              "completion_evidence"
            ],
            "additionalProperties": false
          }
        },
        "routes": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "id": {"type": "string"},
              "kind": {
                "type": "string",
                "enum": ["primary", "alternative"]
              },
              "label": {"type": "string"},
              "rationale": {"type": "string"},
              "tradeoffs": {
                "type": "object",
                "properties": {
                  "time": {"type": "string"},
                  "cost": {"type": "string"},
                  "risk": {"type": "string"},
                  "dependencies": {"type": "string"}
                },
                "required": ["time", "cost", "risk", "dependencies"],
                "additionalProperties": false
              },
              "action_ids": {
                "type": "array",
                "items": {"type": "string"}
              }
            },
            "required": ["id", "kind", "label", "rationale", "tradeoffs", "action_ids"],
            "additionalProperties": false
          }
        }
      },
      "required": [
        "outcome",
        "evidence",
        "how_suggestion",
        "how_suggestion_reason",
        "assumptions",
        "risks",
        "actions",
        "routes"
      ],
      "additionalProperties": false
    }
  },
  "required": [
    "version",
    "request_digest",
    "findings",
    "goal_assessments",
    "questions",
    "plan"
  ],
  "additionalProperties": false
}`

func evaluationResponseSchemaFor(
	schema JSONResponseSchema,
) (string, string, error) {
	switch schema {
	case JSONResponseSchemaDefault,
		JSONResponseSchemaEvaluationV1:
		return "finishline_objective_evaluation",
			finishlineEvaluationResponseSchema,
			nil

	case JSONResponseSchemaEvaluationV2:
		return "finishline_objective_evaluation_v2",
			finishlineEvaluationV2ResponseSchema,
			nil

	default:
		return "", "", ErrInvalidRequest
	}
}
