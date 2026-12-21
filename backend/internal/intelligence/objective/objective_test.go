package objective

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var testTime = time.Date(
	2026,
	12,
	9,
	12,
	0,
	0,
	0,
	time.UTC,
)

func newTestDraft(t *testing.T) Draft {
	t.Helper()

	d, err := NewDraft(
		id.UUID{1},
		testTime,
	)

	if err != nil {
		t.Fatal(err)
	}

	return d
}

func submit(
	t *testing.T,
	d Draft,
	q Question,
	text string,
) Draft {
	t.Helper()

	next, err := d.Submit(
		d.Snapshot().Revision,
		q,
		text,
		testTime,
	)

	if err != nil {
		t.Fatal(err)
	}

	return next
}

func complete(
	t *testing.T,
	what, why, how string,
) Draft {
	t.Helper()

	return submit(
		t,
		submit(
			t,
			submit(
				t,
				newTestDraft(t),
				What,
				what,
			),
			Why,
			why,
		),
		How,
		how,
	)
}

func reviewed(
	t *testing.T,
	d Draft,
) Review {
	t.Helper()

	stamp, err := d.Source()

	if err != nil {
		t.Fatal(err)
	}

	r := Review{
		Source: stamp,
	}

	for _, rule := range Rubric() {
		r.Findings = append(
			r.Findings,
			Finding{
				Criterion: rule.Criterion,
				Coverage:  Resolved,
				Reason:    "Reviewed fixture",
				EvidenceRef: "fixture." +
					string(rule.Criterion),
			},
		)
	}

	return r
}

func assess(
	t *testing.T,
	d Draft,
	r Review,
) Assessment {
	t.Helper()

	a, err := Assess(d, r)

	if err != nil {
		t.Fatal(err)
	}

	return a
}

func TestHumanFirstLifecycle(t *testing.T) {
	d := newTestDraft(t)

	if _, err := d.Submit(
		1,
		How,
		"method",
		testTime,
	); !errors.Is(err, ErrAnswerOrder) {
		t.Fatal(err)
	}

	for _, q := range []Question{
		What,
		Why,
		How,
	} {
		if got, ok := d.NextQuestion(); !ok || got != q {
			t.Fatalf(
				"next = %s, %v",
				got,
				ok,
			)
		}

		if _, err := Assess(
			d,
			Review{},
		); !errors.Is(err, ErrIncompleteObjective) {

			t.Fatalf(
				"assessment before HOW: %v",
				err,
			)
		}

		previous := d

		d = submit(
			t,
			d,
			q,
			"  user answer "+string(q)+"  ",
		)

		if previous.Snapshot().Revision+1 !=
			d.Snapshot().Revision {

			t.Fatal("revision not advanced")
		}
	}

	if !d.Complete() ||
		d.Snapshot().How != "  user answer how  " {

		t.Fatal("original text lost")
	}

	if _, ok := d.NextQuestion(); ok {
		t.Fatal("unexpected question")
	}

	before := d

	d = submit(
		t,
		d,
		Why,
		"new purpose",
	)

	if d.Complete() ||
		d.Snapshot().How != "" ||
		before.Snapshot().How == "" {

		t.Fatal(
			"prior HOW not invalidated or prior snapshot mutated",
		)
	}

	d = submit(
		t,
		d,
		What,
		"new goal",
	)

	if d.Snapshot().Why != "" ||
		d.Snapshot().How != "" {

		t.Fatal(
			"changed WHAT did not invalidate downstream answers",
		)
	}
}

func TestDraftValidation(t *testing.T) {
	d := newTestDraft(t)

	for _, text := range []string{
		"",
		" \n",
		"a\x00b",
		string([]byte{0xff}),
		strings.Repeat("x", MaxAnswerBytes+1),
	} {
		if _, err := d.Submit(
			1,
			What,
			text,
			testTime,
		); !errors.Is(err, ErrInvalidAnswer) {

			t.Fatal("invalid answer accepted")
		}
	}

	if _, err := d.Submit(
		2,
		What,
		"goal",
		testTime,
	); !errors.Is(err, ErrStaleRevision) {

		t.Fatal(err)
	}

	if _, err := d.Submit(
		1,
		What,
		"goal",
		testTime.Add(-time.Second),
	); !errors.Is(err, ErrInvalidObjective) {

		t.Fatal(err)
	}

	d = submit(
		t,
		d,
		What,
		"goal",
	)

	same := submit(
		t,
		d,
		What,
		"goal",
	)

	if same.Snapshot() != d.Snapshot() {
		t.Fatal("identical answer changed revision")
	}

	s := d.Snapshot()

	s.Revision = math.MaxInt64

	exhausted, err := RestoreDraft(s)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := exhausted.Submit(
		s.Revision,
		Why,
		"purpose",
		testTime,
	); !errors.Is(err, ErrRevisionExhausted) {

		t.Fatal(err)
	}

	s = d.Snapshot()
	s.What = ""
	s.How = "method"

	if _, err := RestoreDraft(
		s,
	); !errors.Is(err, ErrInvalidObjective) {

		t.Fatal(err)
	}

	restored, err := RestoreDraft(
		d.Snapshot(),
	)

	if err != nil ||
		restored.Snapshot() != d.Snapshot() {

		t.Fatal(
			"snapshot round trip failed",
			err,
		)
	}
}

func TestMilkAndWebsitePolicy(t *testing.T) {
	// These are explicitly reviewed fixtures, not claims that this package
	// understands free text. Semantic assessment is a separate later batch.
	milk := complete(
		t,
		"Drink two glasses of milk at 10 PM",
		"My mother asked me to",
		"Warm the milk, pour it into a glass and drink it",
	)

	r := reviewed(t, milk)

	r.Findings[4].Coverage = NotApplicable
	r.Findings[4].Reason =
		"No independent execution dependency to model"

	a := assess(t, milk, r)

	if !a.ScoreKnown ||
		a.ScoreBasisPoints != 10000 ||
		a.Decision != Dormant {

		t.Fatalf(
			"milk: %+v",
			a,
		)
	}

	website := complete(
		t,
		"Finish a website by noon tomorrow",
		"Earn money or build a hobby project",
		"Build structure, backend, frontend, APIs and hosting",
	)

	r = reviewed(t, website)

	r.Findings[0].Coverage = Partial
	r.Findings[0].CriticalGap = true
	r.Findings[1].Coverage = Partial
	r.Findings[2].Coverage = Unresolved
	r.Findings[3].Coverage = Unresolved
	r.Findings[4].Coverage = Partial
	r.Findings[5].Coverage = Unresolved

	a = assess(
		t,
		website,
		r,
	)

	if !a.ScoreKnown ||
		a.ScoreBasisPoints != 3000 ||
		a.Decision != Clarify ||
		!a.HasCriticalGap {

		t.Fatalf(
			"website: %+v",
			a,
		)
	}
}

func TestUnknownMethodIsValidHumanAnswer(t *testing.T) {
	d := complete(
		t,
		"goal",
		"purpose",
		"I don't know yet",
	)

	r := reviewed(t, d)

	r.Findings[1].Coverage = Unresolved
	r.Findings[1].CriticalGap = true

	a := assess(t, d, r)

	if a.Decision != Clarify ||
		a.ScoreBasisPoints != 7000 {

		t.Fatal(a)
	}
}

func TestThresholdAndUnknown(t *testing.T) {
	d := complete(
		t,
		"goal",
		"purpose",
		"my method",
	)

	r := reviewed(t, d)

	r.Findings[5].Coverage = Unresolved

	a := assess(t, d, r)

	if a.ScoreBasisPoints != 9500 ||
		a.Decision != Dormant {

		t.Fatal(a)
	}

	r.Findings[5].CriticalGap = true

	if a := assess(t, d, r); a.Decision != Clarify ||
		a.ScoreBasisPoints != 9500 {

		t.Fatal(a)
	}

	r.Findings[5].CriticalGap = false
	r.Findings[4].Coverage = Partial

	if a := assess(t, d, r); a.ScoreBasisPoints != 9000 ||
		a.Decision != Clarify {

		t.Fatal(a)
	}

	r.Findings = r.Findings[:5]

	if a := assess(t, d, r); a.ScoreKnown ||
		a.Decision != AwaitAssessment ||
		len(a.Findings) != 6 {

		t.Fatal(a)
	}

	r = reviewed(t, d)

	r.Findings[5].Coverage = Unassessed
	r.Findings[5].EvidenceRef = ""

	if a := assess(t, d, r); a.ScoreKnown ||
		a.Decision != AwaitAssessment {

		t.Fatal(a)
	}
}

func TestReviewValidationAndStaleness(t *testing.T) {
	d := complete(
		t,
		"goal",
		"purpose",
		"my original method",
	)

	r := reviewed(t, d)

	changed := submit(
		t,
		d,
		How,
		"a different method",
	)

	if _, err := Assess(
		changed,
		r,
	); !errors.Is(err, ErrStaleReview) {

		t.Fatal(err)
	}

	// A divergent draft with the same Task ID and revision
	// still differs by digest.
	divergent := complete(
		t,
		"goal",
		"purpose",
		"another method",
	)

	if _, err := Assess(
		divergent,
		r,
	); !errors.Is(err, ErrStaleReview) {

		t.Fatal(err)
	}

	for _, mutate := range []func(*Review){
		func(r *Review) {
			r.Findings[0].Coverage = NotApplicable
		},
		func(r *Review) {
			r.Findings[0].EvidenceRef = ""
		},
		func(r *Review) {
			r.Findings[0].CriticalGap = true
		},
		func(r *Review) {
			r.Findings[1].Criterion =
				r.Findings[0].Criterion
		},
		func(r *Review) {
			r.Findings[0].Coverage = "fabricated"
		},
	} {
		invalid := reviewed(t, d)

		mutate(&invalid)

		if _, err := Assess(
			d,
			invalid,
		); !errors.Is(err, ErrInvalidReview) {

			t.Fatal(err)
		}
	}

	a := assess(t, d, r)

	a.Findings[0].Coverage = Unresolved

	if r.Findings[0].Coverage != Resolved {
		t.Fatal("review mutated")
	}

	rules := Rubric()
	rules[0].Weight = 99

	if Rubric()[0].Weight != 20 {
		t.Fatal("rubric mutated")
	}
}
