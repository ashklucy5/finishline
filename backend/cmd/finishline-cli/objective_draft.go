package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bootstrap"
	"github.com/ashklucy5/finishline/backend/internal/config"
	"github.com/ashklucy5/finishline/backend/internal/intelligence/objective/drafts"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func executeObjectiveDraft(args []string, options cliOptions, stdout, stderr io.Writer) (runErr error) {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Fprintln(stdout, `FINISHLINE durable objective planning
  objective-draft create --input FILE --timezone IANA
  objective-draft list
  objective-draft show --id UUID
  objective-draft edit --id UUID --revision N --input FILE
  objective-draft eligibility --id UUID
  objective-draft evaluate --id UUID --revision N --policy FILE --confirm-api-request
  objective-draft reassess --id UUID --revision N --policy FILE --confirm-api-request
  objective-draft deadline --id UUID --revision N --policy FILE --confirm-api-request
  objective-draft approve --id UUID --revision N --digest HEX --route ROUTE --confirm-approval
  objective-draft reject --id UUID --revision N --reason TEXT
  objective-draft daily
The policy file must contain verified current free-account allowances.
No AI calls occur for create, edit, show, eligibility, reject or approval.`)
		return nil
	}
	command := args[0]
	switch command {
	case "create", "list", "show", "edit", "eligibility", "evaluate", "reassess", "deadline", "approve", "reject", "daily":
	default:
		return errors.New("unknown objective-draft command")
	}
	flags := flag.NewFlagSet("objective-draft "+command, flag.ContinueOnError)
	flags.SetOutput(stderr)
	var draftText, zone, actor, inputPath, policyPath, digestText, route, reason string
	var revision int64
	var confirmAPI, confirmApproval bool
	flags.StringVar(&draftText, "id", "", "objective draft UUID")
	flags.StringVar(&zone, "timezone", "", "confirmed IANA timezone")
	flags.StringVar(&actor, "actor", "user", "local actor")
	flags.StringVar(&inputPath, "input", "", "local objective intake JSON")
	flags.StringVar(&policyPath, "policy", "", "verified free-allocation JSON")
	flags.StringVar(&digestText, "digest", "", "exact proposal SHA-256")
	flags.StringVar(&route, "route", "", "selected route alias")
	flags.StringVar(&reason, "reason", "", "rejection reason")
	flags.Int64Var(&revision, "revision", 0, "expected current revision")
	flags.BoolVar(&confirmAPI, "confirm-api-request", false, "explicitly permit a budgeted free request")
	flags.BoolVar(&confirmApproval, "confirm-approval", false, "explicitly approve exact proposal and selected route")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected objective-draft arguments")
	}
	var draftID id.UUID
	if command != "create" && command != "list" && command != "daily" {
		var err error
		draftID, err = id.Parse(draftText)
		if err != nil {
			return err
		}
	}
	requiresRevision := command == "edit" || command == "evaluate" || command == "reassess" ||
		command == "deadline" || command == "approve" || command == "reject"
	if requiresRevision && revision < 1 {
		return errors.New("positive --revision required")
	}
	var intake app.ObjectiveIntake
	if command == "create" || command == "edit" {
		if inputPath == "" {
			return errors.New("--input required")
		}
		f, err := os.Open(inputPath)
		if err != nil {
			return err
		}
		d := json.NewDecoder(io.LimitReader(f, drafts.MaxInputBytes+1))
		d.DisallowUnknownFields()
		err = d.Decode(&intake)
		if err == nil {
			var extra any
			if d.Decode(&extra) != io.EOF {
				err = errors.New("invalid intake JSON")
			}
		}
		_ = f.Close()
		if err != nil {
			return err
		}
	}
	if command == "create" && zone == "" {
		return errors.New("--timezone required")
	}
	var policy app.ObjectiveFreePolicy
	if command == "evaluate" || command == "reassess" || command == "deadline" {
		if !confirmAPI || policyPath == "" {
			return errors.New("explicit --confirm-api-request and --policy required")
		}
		var err error
		policy, err = app.ReadObjectiveFreePolicy(policyPath)
		if err != nil {
			return err
		}
	}
	var proposalDigest drafts.Digest
	if command == "approve" {
		if !confirmApproval || route == "" {
			return errors.New("explicit --confirm-approval and --route required")
		}
		raw, err := hex.DecodeString(digestText)
		if err != nil || len(raw) != 32 {
			return errors.New("valid SHA-256 --digest required")
		}
		copy(proposalDigest[:], raw)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
	defer cancel()
	application, err := bootstrap.NewWithOptions(ctx, config.Options{DataDir: options.dataDir, LogLevel: options.logLevel})
	if err != nil {
		return err
	}
	defer func() { runErr = errors.Join(runErr, application.Close()) }()
	service, err := application.DurableObjectives()
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	var a drafts.Aggregate
	switch command {
	case "list":
		values, err := service.List(ctx)
		if err != nil {
			return err
		}
		result := make([]string, 0, len(values))
		for _, v := range values {
			result = append(result, v.String())
		}
		return encoder.Encode(result)
	case "show":
		a, err = service.Load(ctx, draftID)
	case "create":
		a, err = service.Create(ctx, intake, zone, actor)
	case "edit":
		a, err = service.Edit(ctx, draftID, revision, actor, intake)
	case "reject":
		a, err = service.Reject(ctx, draftID, revision, actor, reason)
	case "eligibility":
		value, err := service.Eligibility(ctx, draftID)
		if err != nil {
			return err
		}
		return encoder.Encode(value)
	case "daily":
		// The CLI's daily detector is always local-only.
		value, err := service.RunDailyOnce(ctx, app.ObjectiveFreePolicy{})
		if err != nil {
			return err
		}
		return encoder.Encode(value)
	case "evaluate", "reassess", "deadline":
		kind := "initial_evaluation"

		switch command {
		case "reassess":
			kind = "manual_change"
		case "deadline":
			kind = "deadline_suggestion"
		}
		a, err = service.Evaluate(ctx, app.DurableEvaluationCommand{
			DraftID: draftID, ExpectedRevision: revision, Kind: kind, Actor: actor, Grants: policy.Grants,
		})
	case "approve":
		a, err = service.Approve(ctx, app.ObjectiveApprovalCommand{
			DraftID: draftID, ExpectedRevision: revision, RouteID: route, Actor: actor, ProposalDigest: proposalDigest,
		})
	}
	if err != nil {
		return err
	}
	return encoder.Encode(objectiveDraftOutput(a))
}

func objectiveDraftOutput(a drafts.Aggregate) map[string]any {
	revisions := make([]map[string]any, 0, len(a.Revisions))
	for _, r := range a.Revisions {
		item := map[string]any{"revision": r.Number, "parent": r.Parent, "kind": r.Kind,
			"actor": r.Actor, "input": json.RawMessage(r.InputJSON), "created_at": r.CreatedAt,
			"input_digest": hex.EncodeToString(r.InputDigest[:])}
		if r.ProposalDigest != nil {
			item["proposal_digest"] = hex.EncodeToString(r.ProposalDigest[:])
			item["proposal"] = json.RawMessage(r.ProposalJSON)
		}
		revisions = append(revisions, item)
	}
	output := map[string]any{"id": a.Draft.ID.String(), "status": a.Draft.Status,
		"revision": a.Draft.CurrentRevision, "timezone": a.Draft.Timezone, "revisions": revisions}
	if a.Approval != nil {
		output["approval"] = map[string]any{
			"project_id": a.Approval.ProjectID.String(), "root_task_id": a.Draft.ID.String(),
			"approved_revision": a.Approval.ApprovedRevision, "proposal_digest": hex.EncodeToString(a.Approval.ProposalDigest[:]),
		}
	}
	return output
}
