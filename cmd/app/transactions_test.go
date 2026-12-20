package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"atad-project/internal/store"
)

func post(t *testing.T, h http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rec
}

func TestCreateTransaction(t *testing.T) {
	h := newMux(store.New())
	rec := post(t, h, "/transactions", `{"date":"2026-10-01","amount":"-12.50","description":"coffee"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d; want 201: %s", rec.Code, rec.Body)
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got["id"] != 1.0 || got["amount"] != "-12.50" || got["category"] != "uncategorised" {
		t.Errorf("unexpected body: %s", rec.Body)
	}
}

func TestCreateTransactionRejectsBadInput(t *testing.T) {
	bodies := map[string]string{
		"amount as number": `{"date":"2026-10-01","amount":-12.5,"description":"coffee"}`,
		"bad amount":       `{"date":"2026-10-01","amount":"12,50","description":"coffee"}`,
		"missing amount":   `{"date":"2026-10-01","description":"coffee"}`,
		"impossible date":  `{"date":"2026-13-45","amount":"1.00","description":"coffee"}`,
		"wrong date form":  `{"date":"01.10.2026","amount":"1.00","description":"coffee"}`,
		"no description":   `{"date":"2026-10-01","amount":"1.00","description":"  "}`,
		"not json":         `date=2026-10-01`,
	}
	for name, body := range bodies {
		rec := post(t, newMux(store.New()), "/transactions", body)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"error":"validation"`) {
			t.Errorf("%s: status %d, body %s; want 400 validation", name, rec.Code, rec.Body)
		}
	}
}

func TestResetRestartsIDs(t *testing.T) {
	h := newMux(store.New())
	body := `{"date":"2026-10-01","amount":"1.00","description":"x"}`
	post(t, h, "/transactions", body)
	post(t, h, "/transactions", body)
	if rec := post(t, h, "/reset", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("reset status = %d; want 204", rec.Code)
	}
	if !strings.Contains(post(t, h, "/transactions", body).Body.String(), `"id":1,`) {
		t.Error("first id after reset is not 1")
	}
}

func TestImportCourseExample(t *testing.T) {
	st := store.New()
	rec := post(t, newMux(st), "/transactions/import",
		`{"csv":"date,amount,description\n2026-10-01,-0.10,coffee\n2026-10-01,-0.20,tea\n2026-13-45,xx,broken"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200: %s", rec.Code, rec.Body)
	}
	var got struct {
		Imported int `json:"imported"`
		Rejected []struct {
			Line   int    `json:"line"`
			Reason string `json:"reason"`
		} `json:"rejected"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Imported != 2 || len(got.Rejected) != 1 || got.Rejected[0].Line != 4 || got.Rejected[0].Reason == "" {
		t.Errorf("unexpected body: %s", rec.Body)
	}
	if n := len(st.All()); n != 2 {
		t.Errorf("%d transactions stored; want 2", n)
	}
}

func TestImportWithNothingRejected(t *testing.T) {
	rec := post(t, newMux(store.New()), "/transactions/import", `{"csv":"2026-10-01,-1.00,bread"}`)
	if !strings.Contains(rec.Body.String(), `"rejected":[]`) {
		t.Errorf("rejected should be an empty list, not null: %s", rec.Body)
	}
}

func TestImportRejectsBadBody(t *testing.T) {
	for _, body := range []string{`{}`, `{"csv":42}`, `not json`} {
		rec := post(t, newMux(store.New()), "/transactions/import", body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body %s: status %d; want 400", body, rec.Code)
		}
	}
}

func ids(t *testing.T, rec *httptest.ResponseRecorder) []int {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200: %s", rec.Code, rec.Body)
	}
	var txs []struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &txs); err != nil {
		t.Fatal(err)
	}
	out := []int{}
	for _, tx := range txs {
		out = append(out, tx.ID)
	}
	return out
}

func TestListTransactions(t *testing.T) {
	h := newMux(store.New())
	post(t, h, "/transactions/import", `{"csv":"date,amount,description,category\n`+
		`2026-10-01,-3.00,Coffee Shop,food\n`+
		`2026-10-15,2500.00,Salary,income\n`+
		`2026-10-01,-40.00,Train ticket,transport\n`+
		`2026-11-02,-5.00,coffee to go,food"}`)

	cases := map[string][]int{
		"/transactions":                                           {4, 2, 1, 3},
		"/transactions?from=2026-10-02":                           {4, 2},
		"/transactions?to=2026-10-15":                             {2, 1, 3},
		"/transactions?from=2026-10-01&to=2026-10-01":             {1, 3},
		"/transactions?category=food":                             {4, 1},
		"/transactions?q=COFFEE":                                  {4, 1},
		"/transactions?q=coffee&from=2026-11-01":                  {4},
		"/transactions?category=nothing":                          {},
		"/transactions?q=ticket&category=transport&to=2026-12-31": {3},
	}
	for path, want := range cases {
		if got := ids(t, get(t, h, path)); !slices.Equal(got, want) {
			t.Errorf("%s: ids %v; want %v", path, got, want)
		}
	}
}

func TestListTransactionsRejectsBadDates(t *testing.T) {
	for _, path := range []string{
		"/transactions?from=2026-13-01",
		"/transactions?to=yesterday",
		"/transactions?from=2026-10-10&to=2026-10-01",
	} {
		if rec := get(t, newMux(store.New()), path); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d; want 400", path, rec.Code)
		}
	}
}

func TestImportingTheSameFileTwice(t *testing.T) {
	h := newMux(store.New())
	file := `{"csv":"date,amount,description\n2026-10-01,-0.10,coffee\n2026-10-01,-0.20,tea\n2026-13-45,xx,broken"}`
	post(t, h, "/transactions/import", file)
	rec := post(t, h, "/transactions/import", file)
	want := `{"imported":0,"rejected":[` +
		`{"line":2,"reason":"already imported as transaction 1"},` +
		`{"line":3,"reason":"already imported as transaction 2"},` +
		`{"line":4,"reason":"date \"2026-13-45\" is not a real date (use YYYY-MM-DD)"}]}`
	if strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("second import:\ngot  %s\nwant %s", rec.Body, want)
	}
	if body := get(t, h, "/reports/monthly?month=2026-10").Body.String(); !strings.Contains(body, `"total_out":"-0.30"`) {
		t.Errorf("the second import changed the total: %s", body)
	}
}

func TestOverlappingExports(t *testing.T) {
	h := newMux(store.New())
	post(t, h, "/transactions/import", `{"csv":"2026-10-30,-5.00,bread\n2026-10-31,-3.00,coffee"}`)
	rec := post(t, h, "/transactions/import", `{"csv":"2026-10-31,-3.00,coffee\n2026-10-31,-3.00,coffee\n2026-11-01,-9.00,lunch"}`)
	if !strings.Contains(rec.Body.String(), `"imported":2`) {
		t.Errorf("want the second coffee and the lunch imported: %s", rec.Body)
	}
	if n := len(ids(t, get(t, h, "/transactions"))); n != 4 {
		t.Errorf("%d transactions; want 4", n)
	}
}
