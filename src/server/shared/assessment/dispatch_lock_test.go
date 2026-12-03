package assessment

import (
	"strings"
	"testing"
)

func TestDispatchKey(t *testing.T) {
	a := "00000000-0000-4000-8000-00000000aaa1"
	b := "00000000-0000-4000-8000-00000000bbb1"
	if dispatchKey(a) != dispatchKey(strings.ToUpper(a)) {
		t.Fatal("the same learner has different lock keys")
	}
	if dispatchKey(a) == dispatchKey(b) {
		t.Fatal("distinct test learners share a lock key")
	}
}
