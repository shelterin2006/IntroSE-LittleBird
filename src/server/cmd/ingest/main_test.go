package main

import "testing"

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
