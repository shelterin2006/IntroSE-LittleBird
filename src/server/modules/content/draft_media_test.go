package content

import (
	"context"
	"errors"
	"testing"

	"littlebird/server/modules/lessons/attempts"
)

func TestRegisteredMediaRoleForPart(t *testing.T) {
	tests := []struct {
		name     string
		kind     string
		part     int
		wantKind attempts.ResourceKind
		wantRole string
		wantOK   bool
	}{
		{name: "part 1 image", kind: "image", part: 1, wantKind: attempts.ResourcePhoto, wantRole: "photo", wantOK: true},
		{name: "part 1 audio", kind: "audio", part: 1, wantKind: attempts.ResourceAudio, wantRole: "audio", wantOK: true},
		{name: "part 2 audio", kind: "audio", part: 2, wantKind: attempts.ResourceAudio, wantRole: "audio", wantOK: true},
		{name: "part 2 image rejected", kind: "image", part: 2, wantOK: false},
		{name: "part 3 graphic", kind: "image", part: 3, wantKind: attempts.ResourceGraphic, wantRole: "graphic", wantOK: true},
		{name: "part 3 audio", kind: "audio", part: 3, wantKind: attempts.ResourceAudio, wantRole: "audio", wantOK: true},
		{name: "part 4 graphic", kind: "image", part: 4, wantKind: attempts.ResourceGraphic, wantRole: "graphic", wantOK: true},
		{name: "part 4 audio", kind: "audio", part: 4, wantKind: attempts.ResourceAudio, wantRole: "audio", wantOK: true},
		{name: "part 5 image rejected", kind: "image", part: 5, wantOK: false},
		{name: "part 5 audio rejected", kind: "audio", part: 5, wantOK: false},
		{name: "unknown kind rejected", kind: "video", part: 1, wantOK: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotKind, gotRole, ok := registeredMediaRoleForPart(tc.kind, tc.part)
			if ok != tc.wantOK || gotKind != tc.wantKind || gotRole != tc.wantRole {
				t.Fatalf("registeredMediaRoleForPart(%q, %d) = (%q, %q, %v), want (%q, %q, %v)",
					tc.kind, tc.part, gotKind, gotRole, ok, tc.wantKind, tc.wantRole, tc.wantOK)
			}
		})
	}
}

func TestRegisteredMediaDescription(t *testing.T) {
	if got := registeredMediaDescription("admin-registered: Street market photo", "photo"); got != "Street market photo" {
		t.Fatalf("got %q, want %q", got, "Street market photo")
	}
	if got := registeredMediaDescription("admin-registered:", "audio"); got != "Uploaded audio" {
		t.Fatalf("got %q, want %q", got, "Uploaded audio")
	}
	if got := registeredMediaDescription("approved", "photo"); got != "Uploaded photo" {
		t.Fatalf("got %q, want %q", got, "Uploaded photo")
	}
}

func TestRegisterDraftMediaGuards(t *testing.T) {
	svc := NewService(nil, AudioPolicy{})
	if _, err := svc.RegisterDraftMedia(context.Background(), "not-a-uuid", []byte("x"), "photo", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("invalid id err = %v, want ErrNotFound", err)
	}
	if _, err := svc.RegisterDraftMedia(context.Background(), "00000000-0000-4000-8000-000000000001", []byte("x"), "photo", ""); !errors.Is(err, ErrMediaUnavailable) {
		t.Fatalf("nil media storage err = %v, want ErrMediaUnavailable", err)
	}
}
