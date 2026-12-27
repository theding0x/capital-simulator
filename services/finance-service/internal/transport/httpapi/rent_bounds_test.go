package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRejectOversize(t *testing.T) {
	t.Parallel()

	if rejectOversize(httptest.NewRecorder(), maxRentFigure, -maxRentFigure, 0) {
		t.Fatal("figures at the bound were rejected")
	}
	rec := httptest.NewRecorder()
	if !rejectOversize(rec, 1, maxRentFigure+1) || rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("oversize figure: status %d, want 422", rec.Code)
	}
}
