package delivery_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"littlebird/server/modules/lessons/attempts"
	"littlebird/server/modules/lessons/delivery"
	"littlebird/server/modules/lessons/testsupport"
	"littlebird/server/shared/auth"
)

func TestPracticeCatalogWithoutPlacementsFailsClosed(t *testing.T) {
	lesson := testsupport.ExpandedLesson()
	store := testsupport.NewMemory([]attempts.Lesson{lesson}, &testsupport.SequenceIDs{}, testsupport.FixedClock{})
	handler := delivery.NewHandler(delivery.NewService(store)).Routes()
	for _, tc := range []struct {
		role string
		want int
	}{
		{"", http.StatusUnauthorized},
		{auth.RoleAdmin, http.StatusForbidden},
		{auth.RoleLearner, http.StatusNotFound},
	} {
		request := httptest.NewRequest(http.MethodGet, "/map-locations/zone/practice-sets/"+lesson.ID, nil)
		if tc.role != "" {
			request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: "caller", Role: tc.role}))
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != tc.want {
			t.Errorf("role %q = %d, want %d", tc.role, response.Code, tc.want)
		}
	}
}
