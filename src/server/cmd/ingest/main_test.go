package main

import (
	"encoding/json"
	"strings"
	"testing"

	"littlebird/server/modules/content"
)

func TestApprovedTarget(t *testing.T) {
	for _, tc := range []struct {
		dsn, env, name string
		ok             bool
	}{
		{"postgres://localhost/littlebird_ingestion_test", "test", "littlebird_ingestion_test", true},
		{"postgres://localhost,db.example/littlebird_ingestion_test", "test", "littlebird_ingestion_test", false},
		{"postgres://db.example/littlebird_ingestion_test", "test", "littlebird_ingestion_test", false},
		{"postgres://localhost/production", "test", "production", false},
		{"postgres://localhost/littlebird_ingestion_test", "production", "littlebird_ingestion_test", false},
		{"postgres://localhost/littlebird_ingestion_test", "test", "", false},
	} {
		if got := approvedTarget(tc.dsn, tc.env, tc.name) == nil; got != tc.ok {
			t.Fatalf("approval mismatch for %s/%s", tc.env, tc.name)
		}
	}
}

func TestDraftImportJSONStrictDecodingWithTeachings(t *testing.T) {
	validJSON := `{"lesson":{"slug":"s5-vocab-demo","title":"Vocab","description":"Desc","toeicPart":5,"skill":"reading"},"teachings":[{"kind":"vocabulary","title":"Words","body":"Body","displayPhase":"before","position":1}],"questions":[{"position":1,"type":"single_choice","prompt":"She ____ daily.","options":[{"label":"A","text":"works"},{"label":"B","text":"work"},{"label":"C","text":"working"},{"label":"D","text":"worked"}],"correctOptionLabel":"A","explanation":"3rd person singular."}]}`
	var in content.DraftImport
	dec := json.NewDecoder(strings.NewReader(validJSON))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		t.Fatalf("valid payload rejected: %v", err)
	}
	if len(in.Teachings) != 1 || in.Teachings[0].Kind != "vocabulary" {
		t.Fatalf("unexpected teachings: %+v", in.Teachings)
	}

	unknownJSON := `{"lesson":{"slug":"s5-vocab-demo"},"unknownField":true,"questions":[]}`
	var bad content.DraftImport
	decBad := json.NewDecoder(strings.NewReader(unknownJSON))
	decBad.DisallowUnknownFields()
	if err := decBad.Decode(&bad); err == nil {
		t.Fatal("unknown field accepted")
	}
}
