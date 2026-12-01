package persistence_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/persistence"
	"littlebird/server/modules/lessons/testsupport"
)

func TestTeachingCodecUsesVersionTwoAndKeepsOrderedFields(t *testing.T) {
	lesson := attempts.Lesson{VersionRef: attempts.VersionRef{ID: "teaching-id", Version: 3}, Title: "Grammar", Published: true, Kind: "teaching", Teachings: []attempts.Teaching{{ID: "t1", Kind: "grammar", Title: "Rule", Body: "Use the present tense.", Position: 1, DisplayPhase: "before"}, {ID: "t2", Kind: "examples", Title: "Example", Body: "She works.", Position: 2, DisplayPhase: "after"}}}
	raw, err := persistence.EncodeLesson(lesson)
	if err != nil || !strings.Contains(string(raw), `"schemaVersion":2`) {
		t.Fatalf("versioned teaching envelope: %s %v", raw, err)
	}
	got, err := persistence.DecodeLesson(raw)
	if err != nil || got.Kind != lesson.Kind || len(got.Teachings) != 2 || got.Teachings[1].Position != 2 || got.Teachings[1].DisplayPhase != "after" || len(got.Groups) != 0 {
		t.Fatalf("teaching round trip: %+v %v", got, err)
	}
}

func TestDraftCodecKeepsOrderedDefinitionsAndRejectsUnknownVersion(t *testing.T) {
	group := testsupport.ExpandedLesson().Groups[2]
	raw, err := persistence.EncodeDraft(persistence.DraftDefinition{LessonID: "draft-1", Revision: 3, Groups: []attempts.Group{group}})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte(group.Questions[0].CorrectOptionID)) {
		t.Fatal("draft exposed an answer key")
	}
	got, err := persistence.DecodeDraft(raw)
	if err != nil || got.Revision != 3 || len(got.Groups) != 1 || got.Groups[0].ID != group.ID ||
		got.Groups[0].Resources[0].Version != group.Resources[0].Version ||
		got.Groups[0].Resources[0].Body != group.Resources[0].Body ||
		got.Groups[0].Questions[0].ID != group.Questions[0].ID {
		t.Fatalf("ordered draft identity/resource lost: %+v %v", got, err)
	}
	var envelope map[string]any
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	envelope["schemaVersion"] = float64(99)
	unsupported, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := persistence.DecodeDraft(unsupported); err == nil {
		t.Fatal("unknown draft version accepted")
	}
	if _, err := persistence.DecodeDraft([]byte(`{"schemaVersion":1,"draft":`)); err == nil {
		t.Fatal("malformed draft accepted")
	}
}

// Reconstructed legacy-format fixture: no persisted historical Mixed payload was available.
func TestReconstructedLegacyMixedEnvelopeRestoresSecrets(t *testing.T) {
	fixture := testsupport.ExpandedLesson()
	fixture.Groups = fixture.Groups[2:3]
	fixture.Teachings = []attempts.Teaching{{ID: "legacy-tip", Kind: "tips_tricks", Title: "Tip", Body: "Read the prompt.", Position: 1, DisplayPhase: "before"}}
	current, err := persistence.EncodeLesson(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(current, &envelope); err != nil {
		t.Fatal(err)
	}
	delete(envelope, "schemaVersion")
	legacy, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := persistence.DecodeLesson(legacy)
	if err != nil || len(decoded.Teachings) != 1 || decoded.Teachings[0].Body != fixture.Teachings[0].Body ||
		len(decoded.Groups) != 1 || decoded.Groups[0].ID != fixture.Groups[0].ID ||
		decoded.Groups[0].Resources[0].Body != fixture.Groups[0].Resources[0].Body ||
		decoded.Groups[0].Questions[0].CorrectOptionID != fixture.Groups[0].Questions[0].CorrectOptionID {
		t.Fatalf("reconstructed legacy Mixed decode lost content: %+v %v", decoded, err)
	}
	if _, err := persistence.DecodeLesson([]byte(`{"schemaVersion":99,"lesson":{}}`)); err == nil {
		t.Fatal("unknown lesson version accepted")
	}
}

func TestLessonCodecPreservesHistoricalEnvelopeAndSecrets(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	raw, err := persistence.EncodeLesson(lesson)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := persistence.DecodeLesson(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(decoded.Groups) != len(lesson.Groups) {
		t.Fatal("historical groups lost")
	}
	for i, group := range lesson.Groups {
		if len(decoded.Groups[i].Questions) != len(group.Questions) {
			t.Fatalf("group %d questions lost", i)
		}
		for j, q := range group.Questions {
			if decoded.Groups[i].Questions[j].CorrectOptionID != q.CorrectOptionID {
				t.Fatalf("group %d question %d key lost", i, j)
			}
		}
	}
	reencoded, err := persistence.EncodeLesson(decoded)
	if err != nil || !bytes.Equal(raw, reencoded) {
		t.Fatalf("historical envelope changed: %v", err)
	}
}
