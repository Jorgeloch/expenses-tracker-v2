package shared_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/presentation/api/shared"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestRespondWrapsDataInTheEnvelope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for status, message := range map[int]string{
		http.StatusOK:       "OK",
		http.StatusCreated:  "Created",
		http.StatusAccepted: "Accepted",
	} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
		before := time.Now().UTC().Truncate(time.Second)
		shared.Respond(c, status, map[string]int{"answer": 42}, nil)

		var got ts.Envelope
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("invalid JSON %s", rec.Body)
		}
		ts.CheckEnvelope(t, rec.Code, got, rec.Body.Bytes())
		if rec.Code != status || got.Status != "success" || got.Message != message || string(got.Data) != `{"answer":42}` {
			t.Errorf("Respond(%d) = %d %s", status, rec.Code, rec.Body)
		}
		if at, _ := time.Parse(time.RFC3339, got.Timestamp); at.Before(before) || at.After(time.Now().UTC()) {
			t.Errorf("timestamp %s isn't now", got.Timestamp)
		}
	}
}

func TestRespondErrorsAndNoContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	shared.Respond(c, http.StatusOK, "ignored", domainerr.Validation("nope"))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("an error wins over the data: %d %s", rec.Code, rec.Body)
	}

	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	shared.RespondNoContent(c, nil)
	c.Writer.WriteHeaderNow()
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("204 has no body, got %d %q", rec.Code, rec.Body)
	}
}
