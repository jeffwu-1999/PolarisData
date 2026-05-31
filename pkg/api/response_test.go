package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOK(t *testing.T) {
	resp := OK(map[string]string{"key": "value"})
	if !resp.Success {
		t.Error("OK response should have Success=true")
	}
	if resp.Data == nil {
		t.Error("OK response should have Data")
	}
	if resp.Error != "" {
		t.Error("OK response should not have Error")
	}
	if resp.Timestamp == 0 {
		t.Error("OK response should have Timestamp")
	}
}

func TestFail(t *testing.T) {
	resp := Fail("something went wrong")
	if resp.Success {
		t.Error("Fail response should have Success=false")
	}
	if resp.Error != "something went wrong" {
		t.Errorf("Fail response Error = %q, want 'something went wrong'", resp.Error)
	}
	if resp.ErrorCode != ErrInternal {
		t.Errorf("Fail response ErrorCode = %q, want %q", resp.ErrorCode, ErrInternal)
	}
}

func TestFailBadRequest(t *testing.T) {
	resp := FailBadRequest("invalid input")
	if resp.ErrorCode != ErrBadRequest {
		t.Errorf("ErrorCode = %q, want %q", resp.ErrorCode, ErrBadRequest)
	}
}

func TestFailNotFound(t *testing.T) {
	resp := FailNotFound("not found")
	if resp.ErrorCode != ErrNotFound {
		t.Errorf("ErrorCode = %q, want %q", resp.ErrorCode, ErrNotFound)
	}
}

func TestFailValidation(t *testing.T) {
	resp := FailValidation("bad yaml")
	if resp.ErrorCode != ErrValidation {
		t.Errorf("ErrorCode = %q, want %q", resp.ErrorCode, ErrValidation)
	}
}

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	resp := OK("test data")
	WriteJSON(w, http.StatusOK, resp)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
	ct := w.Header().Get("Content-Type")
	if ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json; charset=utf-8", ct)
	}
}

func TestParsePagination(t *testing.T) {
	r := httptest.NewRequest("GET", "/?page=3&page_size=50", nil)
	pag := ParsePagination(r)
	if pag.Page != 3 {
		t.Errorf("Page = %d, want 3", pag.Page)
	}
	if pag.PageSize != 50 {
		t.Errorf("PageSize = %d, want 50", pag.PageSize)
	}

	r2 := httptest.NewRequest("GET", "/", nil)
	pag2 := ParsePagination(r2)
	if pag2.Page != 1 {
		t.Errorf("default Page = %d, want 1", pag2.Page)
	}
	if pag2.PageSize != 20 {
		t.Errorf("default PageSize = %d, want 20", pag2.PageSize)
	}

	r3 := httptest.NewRequest("GET", "/?page_size=200", nil)
	pag3 := ParsePagination(r3)
	if pag3.PageSize != 20 {
		t.Errorf("PageSize overflow = %d, want 20 (max=100)", pag3.PageSize)
	}
}