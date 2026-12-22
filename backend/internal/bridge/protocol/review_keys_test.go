package protocol

import "testing"

func TestProtocolAcceptsCanonicalReviewKeys(t *testing.T) {
	type input struct {
		Answers     map[string]string `json:"answers"`
		TaskMinutes map[string]int    `json:"task_minutes"`
	}

	var result input

	raw := []byte(`{
		"answers": {
			"objective.outcome": "Publish the research paper"
		},
		"task_minutes": {
			"research-writing": 90
		}
	}`)

	if err := DecodeObject(raw, &result); err != nil {
		t.Fatal(err)
	}

	if result.Answers["objective.outcome"] !=
		"Publish the research paper" {
		t.Fatal("fact key was not preserved")
	}

	if result.TaskMinutes["research-writing"] != 90 {
		t.Fatal("work item identifier was not preserved")
	}
}

func TestProtocolRejectsDuplicateReviewKeys(t *testing.T) {
	var result struct {
		Answers map[string]string `json:"answers"`
	}

	raw := []byte(`{
		"answers": {
			"objective.outcome": "First",
			"objective.outcome": "Second"
		}
	}`)

	if err := DecodeObject(raw, &result); err == nil {
		t.Fatal("duplicate fact key was accepted")
	}
}
