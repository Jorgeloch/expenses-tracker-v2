package v1_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	vo "github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

// upload posts a multipart form with the file (when content isn't empty) and the fields.
func upload(t *testing.T, srv http.Handler, token, accountID, content string, fields map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if content != "" {
		part, _ := w.CreateFormFile("file", "Nubank_2026-11.pdf")
		_, _ = io.WriteString(part, content)
	}
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/bank-accounts/"+accountID+"/invoices", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

type sseEvent struct {
	Name string
	Data map[string]any
}

// readEvents reads the SSE stream until it ends, skipping comments.
func readEvents(t *testing.T, body io.Reader) []sseEvent {
	t.Helper()
	var (
		events []sseEvent
		cur    sseEvent
	)
	sc := bufio.NewScanner(body)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			cur.Name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &cur.Data); err != nil {
				t.Fatalf("bad event data %q", line)
			}
		case line == "" && cur.Name != "":
			events = append(events, cur)
			cur = sseEvent{}
		}
	}
	return events
}

func invoiceLines(t *testing.T) []vo.InvoiceLine {
	return []vo.InvoiceLine{
		ts.Line(t, "nubank", "2026-10-05", "50.10", "Market", "9420", vo.Purchase, nil),
		ts.Line(t, "nubank", "2026-08-20", "100.00", "Notebook", "2265", vo.Purchase, &vo.InstallmentRef{Number: 3, Total: 12}),
		ts.Line(t, "nubank", "2026-10-31", "1.23", "IOF", "", vo.Fee, nil),
	}
}

func TestInvoiceImportFlow(t *testing.T) {
	kit := ts.NewImportKit(t)
	kit.Parser.Lines = invoiceLines(t)
	handler := ts.NewServer(t, ts.ServerOptions{Imports: kit})
	srv := httptest.NewServer(handler)
	defer srv.Close()

	token := ts.RegisterAndLogin(t, handler)
	a := ts.MustCall(t, handler, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token, `{"bankCode":"nubank","closingDay":1,"dueDay":9}`)
	accountID := a["id"].(string)
	ts.MustCall(t, handler, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts/"+accountID+"/cards", token, `{"lastDigits":"9420"}`)

	// Upload: 202 with the execution ID; nothing processed yet.
	rec := upload(t, handler, token, accountID, ts.FakePDF, nil)
	var receipt struct {
		Data map[string]string `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &receipt)
	id, status := receipt.Data["executionId"], receipt.Data["status"]
	if rec.Code != http.StatusAccepted || status != "QUEUED" || rec.Header().Get("Location") != "/api/v1/imports/"+id {
		t.Fatalf("upload = %d %s (Location %q)", rec.Code, rec.Body, rec.Header().Get("Location"))
	}

	// Subscribe, then let the worker run.
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/imports/"+id+"/events", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("events = %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	go func() {
		ts.Eventually(t, func() bool { return kit.Hub.Subscribers(ts.MustID(t, id)) > 0 })
		kit.Queue.RunAll(context.Background())
	}()

	done := make(chan []sseEvent)
	go func() { done <- readEvents(t, resp.Body) }()
	var events []sseEvent
	select {
	case events = <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("the stream didn't end after the final event")
	}
	var statuses []string
	for _, e := range events {
		if e.Name != "status" || e.Data["executionId"] != id {
			t.Errorf("unexpected event %+v", e)
		}
		statuses = append(statuses, e.Data["status"].(string))
	}
	if strings.Join(statuses, ",") != "QUEUED,EXTRACTING,PROCESSING,CONCLUDED" || events[len(events)-1].Data["final"] != true {
		t.Errorf("statuses = %v", statuses)
	}

	// The preview.
	preview := ts.MustCall(t, handler, http.StatusOK, http.MethodGet, "/api/v1/imports/"+id, token, "")
	rows := preview["rows"].([]any)
	summary := preview["summary"].(map[string]any)
	if preview["competence"] != "2026-11" || len(rows) != 3 || summary["missing"] != float64(2) || summary["unknownCard"] != float64(1) {
		t.Fatalf("preview = %v", preview)
	}

	// Watching a finished import sends its status and ends at once.
	again := httptest.NewRequest(http.MethodGet, "/api/v1/imports/"+id+"/events", nil)
	again.Header.Set("Authorization", "Bearer "+token)
	againRec := httptest.NewRecorder()
	handler.ServeHTTP(againRec, again) // returns: the stream ends after the final status
	if got := readEvents(t, againRec.Body); againRec.Code != http.StatusOK || len(got) != 1 || got[0].Data["status"] != "CONCLUDED" {
		t.Errorf("events of a finished import = %d %v", againRec.Code, got)
	}

	// Confirm two rows; the second confirmation conflicts.
	confirmed := ts.MustCall(t, handler, http.StatusOK, http.MethodPost, "/api/v1/imports/"+id+"/confirm", token, `{"rows":[1,2]}`)
	if confirmed["status"] != "CONFIRMED" {
		t.Errorf("confirmed = %v", confirmed)
	}
	if status, body := ts.Call(t, handler, http.MethodPost, "/api/v1/imports/"+id+"/confirm", token, `{"rows":[0]}`); status != http.StatusConflict {
		t.Errorf("second confirm = %d %v", status, body)
	}

	_, expenses := ts.CallList(t, handler, http.MethodGet, "/api/v1/expenses", token, "")
	if len(expenses) != 2 || expenses[0]["source"] != "INVOICE" || expenses[0]["sourceImportId"] != id {
		t.Errorf("expenses = %v", expenses)
	}
	if _, cards := ts.CallList(t, handler, http.MethodGet, "/api/v1/bank-accounts/"+accountID+"/cards", token, ""); len(cards) != 2 {
		t.Errorf("card 2265 should be created, cards = %v", cards)
	}
	if _, list := ts.CallList(t, handler, http.MethodGet, "/api/v1/imports", token, ""); len(list) != 1 || list[0]["rows"] != nil {
		t.Errorf("imports = %v", list)
	}
}

func TestInvoiceUploadErrors(t *testing.T) {
	kit := ts.NewImportKit(t)
	srv := ts.NewServer(t, ts.ServerOptions{Imports: kit, MaxUploadBytes: 1 << 10})
	token := ts.RegisterAndLogin(t, srv)
	a := ts.MustCall(t, srv, http.StatusCreated, http.MethodPost, "/api/v1/bank-accounts", token, `{"bankCode":"nubank","closingDay":1,"dueDay":9}`)
	accountID := a["id"].(string)

	for name, tt := range map[string]struct {
		content string
		fields  map[string]string
		account string
		status  int
	}{
		"no file":         {"", nil, accountID, http.StatusUnprocessableEntity},
		"not a PDF":       {"hello", nil, accountID, http.StatusUnprocessableEntity},
		"too large":       {ts.FakePDF + strings.Repeat("x", 4<<20), nil, accountID, http.StatusUnprocessableEntity},
		"bad competence":  {ts.FakePDF, map[string]string{"competence": "nov"}, accountID, http.StatusUnprocessableEntity},
		"unknown account": {ts.FakePDF, nil, "nope", http.StatusNotFound},
	} {
		if rec := upload(t, srv, token, tt.account, tt.content, tt.fields); rec.Code != tt.status {
			t.Errorf("%s = %d %s, want %d", name, rec.Code, rec.Body, tt.status)
		}
	}

	kit.Queue.Full = true
	rec := upload(t, srv, token, accountID, ts.FakePDF, nil)
	if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Retry-After") == "" {
		t.Errorf("full queue = %d %s (Retry-After %q)", rec.Code, rec.Body, rec.Header().Get("Retry-After"))
	}

	for _, path := range []string{"/api/v1/imports/nope", "/api/v1/imports/nope/events"} {
		if status, _ := ts.Call(t, srv, http.MethodGet, path, token, ""); status != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, status)
		}
		if status, _ := ts.Call(t, srv, http.MethodGet, path, "", ""); status != http.StatusUnauthorized {
			t.Errorf("GET %s without a token = %d, want 401", path, status)
		}
	}
}
