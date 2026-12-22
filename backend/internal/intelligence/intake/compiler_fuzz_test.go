package intake

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	capture "github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func FuzzCaptureCompilerSafety(f *testing.F) {
	for _, raw := range []string{
		"I need to finish my research paper in 30 days",
		"project: Build a software MVP; deadline: 2027-01-10; effort: 20h",
		"note: private text; priority: P1",
		"project: thesis; deadline: 2027-02-30",
		"task: example; effort: 1h; effort: 2h",
		"不要自动创建项目",
		"\x00",
		"",
	} {
		f.Add(raw, uint8(0))
	}

	f.Fuzz(
		func(
			t *testing.T,
			raw string,
			zoneIndex uint8,
		) {
			if len(raw) > MaxCaptureBytes+1 {
				return
			}

			zones := []string{
				"UTC",
				"Asia/Tokyo",
				"America/New_York",
				"Europe/Berlin",
			}

			zone := zones[int(zoneIndex)%len(zones)]

			at := time.Date(
				2026,
				11,
				1,
				5,
				30,
				0,
				0,
				time.UTC,
			)

			item, err := capture.NewCaptureItem(
				id.UUID{1},
				capture.CreateParams{
					RawText: raw,
					Source:  capture.SourceManual,
				},
				at,
			)
			if err != nil {
				return
			}

			before := item.Snapshot()

			preview, err := Compile(
				item,
				zone,
				at,
			)

			if item.RawText() != before.RawText ||
				item.Status() != before.Status ||
				!item.UpdatedAt().Equal(before.UpdatedAt) {
				t.Fatal(
					"compiler modified canonical capture data",
				)
			}

			if err != nil {
				return
			}

			sum := sha256.Sum256([]byte(raw))

			if !preview.ReadOnly ||
				preview.CommitAllowed ||
				preview.Source.RawText != raw ||
				preview.Source.Digest != hex.EncodeToString(sum[:]) ||
				preview.Source.RevisionMarker != before.UpdatedAt.UnixMilli() {
				t.Fatal(
					"compiler violated read-only evidence contract",
				)
			}

			if preview.EffortMinutes != nil &&
				(*preview.EffortMinutes <= 0 ||
					*preview.EffortMinutes > 525600) {
				t.Fatal(
					"compiler accepted effort outside supported range",
				)
			}

			if preview.Proposal != nil && preview.Graph == nil {
				t.Fatal(
					"proposal was returned without validated graph",
				)
			}
		},
	)
}
