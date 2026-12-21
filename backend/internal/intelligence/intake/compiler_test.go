package intake

import (
	"strings"
	"testing"
	"time"

	capture "github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func intakeCapture(t *testing.T, raw string, source capture.Source, at time.Time) *capture.CaptureItem {
	t.Helper()
	item, err := capture.NewCaptureItem(id.UUID{1}, capture.CreateParams{RawText: raw, Source: source}, at)
	if err != nil {
		t.Fatal(err)
	}
	return item
}

func TestCaptureCompilerPreservesEvidence(t *testing.T) {
	at := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	raw := "  I need to finish my research paper in 30 days  "
	item := intakeCapture(t, raw, capture.SourceManual, at)
	got, err := Compile(item, "Asia/Tokyo", at.Add(48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !got.ReadOnly || got.CommitAllowed || got.Source.RawText != raw ||
		item.RawText() != raw || item.Status() != capture.StatusInbox ||
		got.Source.RevisionMarker != at.UnixMilli() {
		t.Fatalf("capture evidence changed: %+v", got.Source)
	}
	if got.Candidate.Kind != "project" || got.Candidate.Confidence != "suggested" ||
		got.SelectedPlaybook != "thesis-project" || got.Proposal == nil || got.Graph == nil {
		t.Fatalf("missing supported preview: %+v", got.Candidate)
	}
	wantDeadline := time.Date(2027, 1, 20, 15, 0, 0, 0, time.UTC)
	if got.DeadlineAt == nil || !got.DeadlineAt.Equal(wantDeadline) {
		t.Fatalf("deadline %v, want %v", got.DeadlineAt, wantDeadline)
	}
	if got.EffortMinutes != nil || got.Priority != nil {
		t.Fatal("invented estimates or priority")
	}
	keys := map[string]bool{}
	for _, q := range got.Questions {
		keys[q.FactKey] = true
	}
	for _, key := range []string{"capture.intent", "objective.deadline", "objective.done", "objective.effort_minutes"} {
		if !keys[key] {
			t.Errorf("missing clarification %s", key)
		}
	}
	for _, f := range got.Facts {
		if f.Status != facts.FactStatusEstimated || f.RuleVersion != RulesVersion || f.SourceRevision != at.UnixMilli() {
			t.Fatalf("unsupported provenance: %+v", f)
		}
	}
	if len(got.Proposal.SourceRevisions) != 1 ||
		got.Proposal.SourceRevisions[0].EntityID != item.ID().String() ||
		got.Proposal.SourceRevisions[0].Revision != at.UnixMilli() {
		t.Fatal("proposal lost source revision marker")
	}
}

func TestCaptureCompilerControlledFields(t *testing.T) {
	at := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	raw := "project: Build a software MVP; deadline: 2027-01-10; effort: 20h; priority: P2; scope: Core workflow; done: Accepted demo"
	got, err := Compile(intakeCapture(t, raw, capture.SourceManual, at), "Asia/Tokyo", at)
	if err != nil {
		t.Fatal(err)
	}
	if got.SelectedPlaybook != "software-project" || got.Candidate.Confidence != "explicit" ||
		got.EffortMinutes == nil || *got.EffortMinutes != 1200 ||
		got.Priority == nil || *got.Priority != 2 || got.Proposal == nil {
		t.Fatalf("controlled facts not recognized: %+v", got)
	}
	for _, f := range got.Facts {
		if f.Key == "objective.effort_minutes" && f.Status != facts.FactStatusEstimated {
			t.Fatal("estimated remaining effort incorrectly promoted")
		}
	}
	for _, q := range got.Questions {
		switch q.FactKey {
		case "objective.deadline", "objective.effort_minutes", "objective.scope", "objective.done":
			t.Errorf("unnecessary clarification: %s", q.FactKey)
		}
	}
}

func TestCaptureCompilerAvoidsAmbiguousInterpretation(t *testing.T) {
	at := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name, raw, kind string
		source          capture.Source
	}{
		{"negation", "I should not write a thesis", "unknown", capture.SourceManual},
		{"quoted", "She said build a software MVP", "unknown", capture.SourceManual},
		{"question", "Should I write a thesis?", "question", capture.SourceManual},
		{"note", "note: Research paper", "note", capture.SourceManual},
		{"file", "Finish my research paper", "reference", capture.SourceFile},
		{"multiple", "project: Software MVP and job search", "project", capture.SourceManual},
		{"unsupported", "project: Organize a ceramics exhibition", "project", capture.SourceManual},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Compile(intakeCapture(t, tc.raw, tc.source, at), "UTC", at)
			if err != nil {
				t.Fatal(err)
			}
			if got.Candidate.Kind != tc.kind || got.Proposal != nil || got.SelectedPlaybook != "" ||
				got.DeadlineAt != nil || got.EffortMinutes != nil {
				t.Fatalf("overconfident interpretation: %+v", got)
			}
		})
	}
}

func TestCaptureCompilerRejectsInvalidOrConflictingFacts(t *testing.T) {
	at := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	raw := "project: Software MVP; deadline: 2027-01-10; deadline: 2027-01-12; effort: soon; priority: high"
	got, err := Compile(intakeCapture(t, raw, capture.SourceManual, at), "UTC", at)
	if err != nil {
		t.Fatal(err)
	}
	if got.DeadlineAt != nil || got.EffortMinutes != nil || got.Priority != nil || len(got.Issues) != 3 {
		t.Fatalf("invalid facts silently accepted: %+v", got)
	}
	if _, err := Compile(intakeCapture(t, strings.Repeat("x", MaxCaptureBytes+1), capture.SourceManual, at), "UTC", at); err == nil {
		t.Fatal("oversized input accepted")
	}
	if _, err := Compile(intakeCapture(t, "task: Review", capture.SourceManual, at), "Local", at); err == nil {
		t.Fatal("implicit host timezone accepted")
	}
}

func TestCapturePlaybookDependencyLayers(t *testing.T) {
	at := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	cases := map[string]string{
		"Write a thesis":       "thesis-project",
		"Build a software MVP": "software-project",
		"Find a new job":       "job-search",
	}
	for raw, playbook := range cases {
		t.Run(playbook, func(t *testing.T) {
			got, err := Compile(intakeCapture(t, raw, capture.SourceManual, at), "UTC", at)
			if err != nil {
				t.Fatal(err)
			}
			if got.SelectedPlaybook != playbook || got.Graph == nil || got.Proposal == nil ||
				!got.Graph.Advisory || len(got.Graph.Dependencies) == 0 {
				t.Fatal("missing validated playbook graph")
			}
			layerByID := map[string]int{}
			for i, layer := range got.Graph.Layers {
				for _, key := range layer {
					if _, exists := layerByID[key]; exists {
						t.Fatalf("repeated node %s", key)
					}
					layerByID[key] = i
				}
			}
			if len(layerByID) != len(got.Proposal.Tasks) {
				t.Fatal("graph omitted tasks")
			}
			for _, edge := range got.Graph.Dependencies {
				from, fromOK := layerByID[edge.Predecessor]
				to, toOK := layerByID[edge.Successor]
				if !fromOK || !toOK || from >= to {
					t.Fatalf("invalid graph order: %+v", edge)
				}
			}
			if got.Graph.CriticalPathState != "task_estimates_required" {
				t.Fatal("claimed critical path without estimates")
			}
		})
	}
}
