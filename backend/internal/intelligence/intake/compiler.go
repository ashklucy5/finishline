// Package intake interprets bounded capture input without a model.
// It produces reviewable evidence and proposal previews, never canonical writes.
package intake

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	capture "github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/clarification"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/decomposition"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/facts"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/parsing"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/proposals"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/rules/builtin"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/templates"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

const RulesVersion = 1
const MaxCaptureBytes = 16 * 1024

var ErrInvalidInput = errors.New("invalid capture intelligence input")

type Source struct {
	ID             string         `json:"id"`
	RawText        string         `json:"raw_text"`
	Kind           capture.Source `json:"source"`
	Status         capture.Status `json:"status"`
	CapturedAt     time.Time      `json:"captured_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	RevisionMarker int64          `json:"revision_marker_ms"`
	Digest         string         `json:"sha256"`
}

type Candidate struct {
	Kind       string `json:"kind"`
	Confidence string `json:"confidence"`
	ReasonCode string `json:"reason_code"`
	Title      string `json:"title,omitempty"`
}

type ExtractedFact struct {
	ID             string           `json:"id"`
	Key            string           `json:"key"`
	Type           facts.ValueType  `json:"type"`
	Status         facts.FactStatus `json:"status"`
	Value          any              `json:"value"`
	Expression     string           `json:"expression"`
	RuleID         string           `json:"rule_id"`
	RuleVersion    int              `json:"rule_version"`
	SourceRevision int64            `json:"source_revision_ms"`
}

type PlaybookMatch struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Version  templates.Version `json:"version"`
	Evidence string            `json:"evidence"`
}

type Preview struct {
	RulesVersion        int                         `json:"rules_version"`
	ReadOnly            bool                        `json:"read_only"`
	CommitAllowed       bool                        `json:"commit_allowed"`
	Source              Source                      `json:"source"`
	TimeZone            string                      `json:"timezone"`
	Candidate           Candidate                   `json:"candidate"`
	Facts               []ExtractedFact             `json:"facts"`
	DeadlineAt          *time.Time                  `json:"deadline_at,omitempty"`
	EffortMinutes       *int                        `json:"effort_minutes,omitempty"`
	Priority            *int                        `json:"priority,omitempty"`
	Playbooks           []PlaybookMatch             `json:"playbook_matches"`
	SelectedPlaybook    string                      `json:"selected_playbook,omitempty"`
	Questions           []clarification.Question    `json:"questions"`
	Issues              []string                    `json:"issues"`
	Proposal            *proposals.ProposalDocument `json:"proposal,omitempty"`
	Graph               *GraphPreview               `json:"graph,omitempty"`
	EstimateSuggestions []EstimateSuggestion        `json:"estimate_suggestions,omitempty"`
}

type matchRule struct {
	template string
	phrases  []string
	natural  *regexp.Regexp
}

var matchRules = []matchRule{
	{"thesis-project", []string{"research paper", "thesis", "dissertation"}, regexp.MustCompile(`(?i)^(?:i (?:need|want) to )?(?:finish|write|complete|submit|prepare) (?:my |the |a )?(?:research paper|thesis|dissertation)$`)},
	{"software-project", []string{"software mvp", "software project", "web application", "mobile application", "flutter app", "software product"}, regexp.MustCompile(`(?i)^(?:i (?:need|want) to )?(?:build|develop|create|launch) (?:my |the |a |an )?(?:software mvp|software project|web application|mobile application|flutter app|software product)$`)},
	{"job-search", []string{"job search", "new job", "new role"}, regexp.MustCompile(`(?i)^(?:i (?:need|want) to )?(?:find|get|search for) (?:my |the |a )?(?:new job|new role|job)$`)},
}

var naturalDate = regexp.MustCompile(`(?i)^(.+) (in [1-9][0-9]{0,3} (?:days?|weeks?)|by [0-9]{4}-[0-9]{2}-[0-9]{2}|by tomorrow|by today)$`)

func naturalMatch(text string) string {
	for _, r := range matchRules {
		if r.natural.MatchString(text) {
			return r.template
		}
	}
	return ""
}

func normalizedWords(text string) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	return " " + strings.Join(words, " ") + " "
}

func textValue(value string) (facts.Value, error) { return facts.NewStringValue(value) }

func Compile(item *capture.CaptureItem, zone string, at time.Time) (Preview, error) {
	if item == nil || item.ID().IsZero() || item.UpdatedAt().UnixMilli() < 1 || at.IsZero() || zone == "" || zone == "Local" ||
		!utf8.ValidString(item.RawText()) || strings.ContainsRune(item.RawText(), 0) || len(item.RawText()) > MaxCaptureBytes {
		return Preview{}, ErrInvalidInput
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return Preview{}, err
	}
	raw := item.RawText()
	sum := sha256.Sum256([]byte(raw))
	result := Preview{
		RulesVersion: RulesVersion, ReadOnly: true, CommitAllowed: false, TimeZone: zone,
		Source: Source{ID: item.ID().String(), RawText: raw, Kind: item.Source(), Status: item.Status(),
			CapturedAt: item.CapturedAt(), UpdatedAt: item.UpdatedAt(), RevisionMarker: item.UpdatedAt().UnixMilli(), Digest: hex.EncodeToString(sum[:])},
		Candidate: Candidate{Kind: "unknown", Confidence: "unknown", ReasonCode: "unsupported_or_ambiguous_input"},
		Facts:     []ExtractedFact{}, Playbooks: []PlaybookMatch{}, Questions: []clarification.Question{}, Issues: []string{},
	}
	// Only an explicit structured command can interpret semicolon fields.
	// Ordinary prose remains intact, including semicolons and newlines.
	title := strings.TrimSpace(raw)
	parts := strings.Split(title, ";")
	fields := map[string]string{}
	seen := map[string]bool{}
	explicit := false
	if prefix, value, ok := strings.Cut(parts[0], ":"); ok {
		prefix = strings.ToLower(strings.TrimSpace(prefix))
		switch prefix {
		case "task", "goal", "project", "note", "reference", "question":
			title = strings.TrimSpace(value)
			if title == "" {
				return Preview{}, ErrInvalidInput
			}
			result.Candidate = Candidate{Kind: prefix, Confidence: "explicit", ReasonCode: "explicit_intent", Title: title}
			explicit = true
		}
	}
	if explicit {
		if len(parts) > 16 {
			return Preview{}, ErrInvalidInput
		}
		for _, part := range parts[1:] {
			key, value, ok := strings.Cut(part, ":")
			key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
			if !ok || value == "" {
				result.Issues = append(result.Issues, "unrecognized_or_empty_field")
				continue
			}
			switch key {
			case "deadline", "effort", "priority", "scope", "done", "progress", "constraints":
				if seen[key] {
					delete(fields, key)
					result.Issues = append(result.Issues, "duplicate_field:"+key)
					continue
				}
				seen[key], fields[key] = true, value
			default:
				result.Issues = append(result.Issues, "unrecognized_field")
			}
		}
	} else {
		var template string
		// Interpret natural phrases only on a single complete matching sentence.
		// Never guess the meaning of arbitrary prose, negation or quoted text.
		if item.Source() == capture.SourceManual || item.Source() == capture.SourceVoice {
			if match := naturalDate.FindStringSubmatch(title); match != nil {
				if template = naturalMatch(match[1]); template != "" {
					title = match[1]
					fields["deadline"] = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(match[2]), "by "))
				}
			}
			if template == "" {
				template = naturalMatch(title)
			}
		}
		switch {
		case item.Source() == capture.SourceLink || item.Source() == capture.SourceFile:
			result.Candidate = Candidate{Kind: "reference", Confidence: "suggested", ReasonCode: "reference_capture_source", Title: title}
		case item.Source() == capture.SourceQuickTask:
			result.Candidate = Candidate{Kind: "task", Confidence: "suggested", ReasonCode: "quick_task_capture_source", Title: title}
		case template != "":
			result.Candidate = Candidate{Kind: "project", Confidence: "suggested", ReasonCode: "supported_project_expression", Title: title}
		case strings.HasSuffix(title, "?"):
			result.Candidate = Candidate{Kind: "question", Confidence: "suggested", ReasonCode: "question_punctuation", Title: title}
		}
	}
	planning := result.Candidate.Kind == "task" || result.Candidate.Kind == "project" || result.Candidate.Kind == "goal"
	inputFacts := []*facts.Fact{}
	values := map[string]facts.Value{}
	statuses := map[string]facts.FactStatus{}
	expressions := map[string]string{}
	add := func(key string, value facts.Value, display any, expression string, status facts.FactStatus, rule string) error {
		ref, err := facts.NewEvidence(facts.EvidenceParams{Source: facts.EvidenceSourceCanonicalRecord, Reference: result.Source.ID,
			EntityType: "capture_item", Field: "raw_text", SourceRevision: item.UpdatedAt().UnixMilli(), ObservedAt: item.CapturedAt()})
		if err != nil {
			return err
		}
		ruleEvidence, err := facts.NewEvidence(facts.EvidenceParams{Source: facts.EvidenceSourceDeterministicRule, RuleID: rule, RuleVersion: RulesVersion})
		if err != nil {
			return err
		}
		keyID := localID(result.Source.ID + "|" + result.Source.Digest + "|" + zone + "|" + key)
		f, err := facts.NewFact(keyID, facts.FactParams{Key: key, ValueType: value.Type(), Status: status,
			Value: value, Evidence: []facts.Evidence{ref, ruleEvidence}}, item.CapturedAt())
		if err != nil {
			return err
		}
		inputFacts = append(inputFacts, f)
		values[key], statuses[key], expressions[key] = value, status, expression
		result.Facts = append(result.Facts, ExtractedFact{ID: keyID.String(), Key: key, Type: value.Type(), Status: status,
			Value: display, Expression: expression, RuleID: rule, RuleVersion: RulesVersion, SourceRevision: result.Source.RevisionMarker})
		return nil
	}
	status := facts.FactStatusEstimated
	if explicit {
		status = facts.FactStatusConfirmed
	} // Confirmed means explicitly stated in this capture, not independently verified.
	if planning {
		if value, ok := fields["deadline"]; ok {
			parsed, err := parsing.ParseDateTime(value, parsing.Context{ReferenceTime: item.CapturedAt(), Location: loc})
			if err != nil {
				result.Issues = append(result.Issues, "unsupported_deadline")
			} else {
				var target time.Time
				var display string
				if date, ok := parsed.CalendarDate(); ok {
					display = date.String()
					// Date-only deadlines include the entire local date.
					target = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, 1).UTC()
					if err := add("deadline.date", parsed.Value(), display, value, status, "intake.deadline"); err != nil {
						return Preview{}, err
					}
				} else if instant, ok := parsed.Timestamp(); ok {
					target, display = instant, instant.Format(time.RFC3339Nano)
					if err := add("deadline.timestamp", parsed.Value(), display, value, status, "intake.deadline"); err != nil {
						return Preview{}, err
					}
				}
				if target.IsZero() {
					return Preview{}, ErrInvalidInput
				}
				result.DeadlineAt = &target
				v, err := textValue(display)
				if err != nil {
					return Preview{}, err
				}
				if err := add("objective.deadline", v, display, value, status, "intake.deadline"); err != nil {
					return Preview{}, err
				}
			}
		}
		if value, ok := fields["effort"]; ok {
			minutes, err := parsing.ParseDurationMinutes(value)
			if err != nil || minutes <= 0 || minutes > 525600 {
				result.Issues = append(result.Issues, "unsupported_effort")
			} else {
				result.EffortMinutes = &minutes
				if err := add("objective.effort_minutes", facts.NewIntegerValue(int64(minutes)), minutes, value, facts.FactStatusEstimated, "intake.effort"); err != nil {
					return Preview{}, err
				}
			}
		}
		if value, ok := fields["priority"]; ok {
			priority, err := parsing.ParsePriority(value)
			if err != nil {
				result.Issues = append(result.Issues, "unsupported_priority")
			} else {
				n := int(priority)
				result.Priority = &n
				if err := add("objective.priority", facts.NewIntegerValue(int64(n)), n, value, status, "intake.priority"); err != nil {
					return Preview{}, err
				}
			}
		}
		for _, key := range []string{"scope", "done", "progress", "constraints"} {
			if value, ok := fields[key]; ok {
				v, err := textValue(value)
				if err != nil {
					return Preview{}, err
				}
				if err := add("objective."+key, v, value, value, status, "intake.explicit_field"); err != nil {
					return Preview{}, err
				}
			}
		}
	} else if len(fields) > 0 {
		result.Issues = append(result.Issues, "planning_fields_not_applicable")
	}

	needs := []clarification.FactNeed{}
	need := func(key string, typ facts.ValueType, prompt, reason string, importance clarification.Importance) {
		n := clarification.FactNeed{ID: key, FactKey: key, ValueType: typ, Prompt: prompt, Reason: reason, Importance: importance}
		if importance == clarification.ImportanceRequired {
			n.ScopeID = "intake.review"
			n.ScopeDescription = "Confirming the interpretation before creating work"
		}
		needs = append(needs, n)
	}
	var selected *templates.ProjectTemplate
	if result.Candidate.Kind == "unknown" || result.Candidate.Confidence == "suggested" {
		need("capture.intent", facts.ValueTypeString, "Is this a task, goal, project, note, reference, or question?", "The capture does not establish an explicitly confirmed intent.", clarification.ImportanceRequired)
	}
	if planning {
		need("objective.done", facts.ValueTypeString, "What result would count as finished?", "Completion evidence prevents an invented definition of done.", clarification.ImportanceRequired)
		need("objective.deadline", facts.ValueTypeString, "What is the confirmed deadline, if any?", "Calendar feasibility needs a verified target.", clarification.ImportanceHelpful)
		need("objective.effort_minutes", facts.ValueTypeInteger, "How much active work remains, in minutes?", "A calendar deadline is not a work estimate.", clarification.ImportanceHelpful)
		// User-provided estimates are useful without treating them as known actual effort.
		needs[len(needs)-1].AcceptedStatuses = []facts.FactStatus{facts.FactStatusConfirmed, facts.FactStatusEstimated}
	}
	if result.Candidate.Kind == "project" {
		need("objective.scope", facts.ValueTypeString, "What work is in scope?", "A matching playbook is only a suggested starting structure.", clarification.ImportanceHelpful)
		need("objective.progress", facts.ValueTypeString, "Which parts are already complete?", "Avoid proposing work the user has already completed.", clarification.ImportanceHelpful)
		need("objective.constraints", facts.ValueTypeString, "What constraints should the plan respect?", "Resources, dependencies and external obligations may affect feasibility.", clarification.ImportanceHelpful)
		examples, err := templates.LoadBuiltInExamples()
		if err != nil {
			return Preview{}, err
		}
		normalized := normalizedWords(title)
		for _, rule := range matchRules {
			evidence := ""
			if naturalMatch(title) == rule.template {
				evidence = title
			}
			for _, phrase := range rule.phrases {
				if evidence == "" && strings.Contains(normalized, " "+phrase+" ") {
					evidence = phrase
				}
			}
			if evidence == "" {
				continue
			}
			for _, template := range examples {
				if template.ID() != rule.template {
					continue
				}
				result.Playbooks = append(result.Playbooks, PlaybookMatch{ID: template.ID(), Name: template.Name(), Version: template.Version(), Evidence: evidence})
				selected = template
			}
		}
		if len(result.Playbooks) != 1 {
			selected = nil
			need("objective.playbook", facts.ValueTypeString, "Which planning outline should be used, or should we use a custom one?", "No single supported playbook was established.", clarification.ImportanceRequired)
		} else if item.Status() == capture.StatusInbox && len([]rune(title)) <= 200 {
			result.SelectedPlaybook = selected.ID()
			// A date-only target can also satisfy a known playbook's date slot.
			for _, r := range selected.Document().FactRequirements {
				if r.ValueType == facts.ValueTypeDate && strings.HasSuffix(r.Key, ".target_date") {
					if v, ok := values["deadline.date"]; ok {
						date, _ := v.DateValue()
						if err := add(r.Key, v, date.String(), expressions["deadline.date"], statuses["deadline.date"], "intake.playbook_date"); err != nil {
							return Preview{}, err
						}
					}
					if !r.RequiredForInstantiation {
						continue
					}
				}
				prompt := r.Prompt
				if prompt == "" {
					prompt = "What is the value for " + strings.ReplaceAll(r.Key, "_", " ") + "?"
				}
				reason := r.Description
				if reason == "" {
					reason = "This playbook input has not been established."
				}
				importance := clarification.ImportanceHelpful
				if r.RequiredForInstantiation {
					importance = clarification.ImportanceRequired
				}
				need(r.Key, r.ValueType, prompt, reason, importance)
			}
		} else {
			selected = nil
			result.Issues = append(result.Issues, "capture_not_inbox_or_title_too_long")
		}
	}
	generator, err := clarification.NewGenerator(needs)
	if err != nil {
		return Preview{}, err
	}
	input, err := rules.NewRuleInput(inputFacts...)
	if err != nil {
		return Preview{}, err
	}
	questions, err := generator.Generate(input, clarification.Options{IncludeHelpful: true})
	if err != nil {
		return Preview{}, err
	}
	result.Questions = questions.Questions
	if selected != nil {
		draft, err := decomposition.NewDecomposer().DecomposeFromTemplate(decomposition.Objective{Title: title}, selected, inputFacts)
		if err != nil {
			return Preview{}, err
		}
		proposalID, err := id.NewUUIDv7At(at)
		if err != nil {
			return Preview{}, err
		}
		required := []builtin.RequiredFact{
			{Key: "objective.done", ValueType: facts.ValueTypeString, AcceptedStatuses: []facts.FactStatus{facts.FactStatusConfirmed}},
			{Key: "objective.scope", ValueType: facts.ValueTypeString, AcceptedStatuses: []facts.FactStatus{facts.FactStatusConfirmed}},
		}
		r, err := builtin.NewFactCompletenessRule("intake.project_definition", rules.Version{Major: 1}, required)
		if err != nil {
			return Preview{}, err
		}
		var definitionFacts []*facts.Fact
		for _, req := range required {
			if f, ok := input.Fact(req.Key); ok {
				definitionFacts = append(definitionFacts, f)
			}
		}
		filtered, err := rules.NewRuleInput(definitionFacts...)
		if err != nil {
			return Preview{}, err
		}
		ev, err := r.Evaluate(filtered)
		if err != nil {
			return Preview{}, err
		}
		evaluations := []rules.Result{ev}

		proposal, err := proposals.NewProposal(proposals.ProposalParams{ID: proposalID, CreatedAt: at, Draft: draft, Clarification: questions,
			RuleEvaluations: evaluations, SourceRevisions: []proposals.SourceRevision{{EntityType: "capture_item", EntityID: result.Source.ID, Revision: item.UpdatedAt().UnixMilli(), Fields: []string{"raw_text", "status"}}},
			ReasonCodes: []string{"capture_playbook_preview"}})
		if err != nil {
			return Preview{}, fmt.Errorf("build capture proposal: %w", err)
		}
		document := proposal.Document()
		result.Proposal = &document
		result.EstimateSuggestions = PlaybookEstimateSuggestions(document)
		result.Graph, err = buildGraph(draft)
		if err != nil {
			return Preview{}, err
		}
	}
	return result, nil
}

func localID(key string) id.UUID {
	sum := sha256.Sum256([]byte(key))
	var result id.UUID
	copy(result[:], sum[:16])
	// Synthetic, stable local UUID; never used as a canonical entity ID.
	result[6] = (result[6] & 0x0f) | 0x80
	result[8] = (result[8] & 0x3f) | 0x80
	return result
}
