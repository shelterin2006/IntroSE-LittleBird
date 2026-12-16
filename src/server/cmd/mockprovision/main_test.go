package main

import (
	"io"
	"reflect"
	"strings"
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

func TestRunRejectsDatabaseMismatchBeforeConnecting(t *testing.T) {
	err := run([]string{"-exams", "ets2024-t06", "-database", "expected", "-cleanup-placeholders"}, "postgres://user@localhost:1/other", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("expected database mismatch, got %v", err)
	}
}

func TestExamPrefixes(t *testing.T) {
	got, err := examPrefixes("ets2024-t07, ets2024-t06")
	if err != nil || !reflect.DeepEqual(got, []string{"ets2024-t06", "ets2024-t07"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, bad := range []string{"", "ets2024-t06,", "ets2024-t06,ets2024-t06", "x/part-1", "HasCaps"} {
		if _, err := examPrefixes(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestConversionValidation(t *testing.T) {
	table := make([]int, 101)
	for i := range table {
		table[i] = 5 + 5*(98*i/100)
	}
	c := conversion{Version: "reviewed-v1", Listening: table, Reading: append([]int(nil), table...)}
	if !validateConversion(c) {
		t.Fatal("valid conversion rejected")
	}
	c.Reading[100] = 490
	c.Reading[99] = 495
	if validateConversion(c) {
		t.Fatal("descending conversion accepted")
	}
	c.Reading = []int{5}
	if validateConversion(c) {
		t.Fatal("incomplete conversion accepted")
	}
}

func TestVerifyPartRejectsMismatchedKeysAndMembership(t *testing.T) {
	lesson := attempts.Lesson{Groups: []attempts.Group{{ToeicPart: 1}}}
	stored := map[string]questionRow{}
	for i := range partCounts[0] {
		id := stableID(string(rune('a' + i)))
		option := attempts.Option{ID: "option", Label: "A", Text: "One"}
		lesson.Groups[0].Questions = append(lesson.Groups[0].Questions, attempts.Question{VersionRef: attempts.VersionRef{ID: id}, CorrectOptionID: option.ID, Options: []attempts.Option{option}, Explanation: "Text"})
		stored[id] = questionRow{key: option.ID, options: []attempts.Option{option}, explanation: "Text"}
	}
	if err := verifyPart(lesson, 1, stored); err != nil {
		t.Fatal(err)
	}
	stored[lesson.Groups[0].Questions[0].ID] = questionRow{key: "other"}
	if err := verifyPart(lesson, 1, stored); err == nil {
		t.Fatal("mismatched key accepted")
	}
	delete(stored, lesson.Groups[0].Questions[0].ID)
	if err := verifyPart(lesson, 1, stored); err == nil {
		t.Fatal("missing question accepted")
	}
}

func TestAppendPartRenumbersGroupsAndRemapsSharedMedia(t *testing.T) {
	ref := attempts.VersionRef{ID: "source-media", Version: 1}
	manifest := attempts.Manifest{}
	for _, id := range []string{"group-one", "group-two"} {
		appendPart(&manifest, attempts.Lesson{Groups: []attempts.Group{{VersionRef: attempts.VersionRef{ID: id, Version: 1}, Position: 1,
			Resources: []attempts.Resource{{VersionRef: ref, Kind: attempts.ResourceAudio, Body: "/media/fixtures/imported.mp3"}},
			Questions: []attempts.Question{{ResourceRefs: []attempts.VersionRef{ref}, ReviewResourceRefs: []attempts.VersionRef{ref}}},
		}}})
	}
	if manifest.Groups[0].Resources[0].ID == manifest.Groups[1].Resources[0].ID {
		t.Fatal("shared resource would have a duplicate attempt ID")
	}
	for i, g := range manifest.Groups {
		r := g.Resources[0]
		q := g.Questions[0]
		if g.Position != i+1 || r.Body != "/media/fixtures/imported.mp3" || q.ResourceRefs[0] != r.VersionRef || q.ReviewResourceRefs[0] != r.VersionRef || !strings.HasSuffix(r.AccessRef, r.ID) {
			t.Fatalf("group %d lost pinned media or ordering", i)
		}
	}
}
