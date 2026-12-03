package content

import "testing"

func TestSourceMetadataBoundariesAndUnknown(t *testing.T) {
	ptr := func(v int) *int { return &v }
	status := "reviewed"
	for _, n := range []int{1, 200} {
		for _, l := range []int{1, 6} {
			if fe := ValidateQuestionMetadata(ptr(n), ptr(l), &status); len(fe) > 0 {
				t.Fatal(fe)
			}
		}
	}
	if fe := ValidateQuestionMetadata(nil, nil, nil); len(fe) > 0 {
		t.Fatal(fe)
	}
	for _, tc := range []struct {
		n, l *int
		s    *string
	}{{ptr(0), nil, nil}, {ptr(201), nil, nil}, {nil, ptr(0), &status}, {nil, ptr(7), &status}, {nil, ptr(3), nil}, {nil, nil, &status}} {
		if fe := ValidateQuestionMetadata(tc.n, tc.l, tc.s); len(fe) == 0 {
			t.Fatalf("accepted invalid metadata: %+v", tc)
		}
	}
}
