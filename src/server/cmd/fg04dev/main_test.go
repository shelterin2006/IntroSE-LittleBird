package main

import (
	"os"
	"strings"
	"testing"
)

func TestProductionEntrypointHasNoFG04TestPersonaSelector(t *testing.T) {
	data, err := os.ReadFile("../api/main.go")
	if err != nil {
		t.Fatal(err)
	}
	source := string(data)
	for _, forbidden := range []string{"X-FG04-Test-Persona", "lessons/testsupport", "SwitchTestIdentity"} {
		if strings.Contains(source, forbidden) {
			t.Fatalf("production entrypoint contains test selector %q", forbidden)
		}
	}
}
