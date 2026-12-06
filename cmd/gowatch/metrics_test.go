package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestMetricsComputesThirtyDayAvailabilityAndMissingMonitor(t *testing.T) {
	a := monitorTestApp(t)
	r := httptest.NewRequest("GET", "/api/v1/monitors/1/metrics", nil)
	r.SetPathValue("id", "1")
	w := httptest.NewRecorder()
	a.metrics(w, r)
	if w.Code != 200 {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var got struct {
		Checks       int     `json:"checks"`
		Successful   int     `json:"successful_checks"`
		Availability float64 `json:"availability_percent"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Checks != 1 || got.Successful != 1 || got.Availability != 100 {
		t.Fatalf("metrics=%+v", got)
	}

	missing := httptest.NewRequest("GET", "/api/v1/monitors/99/metrics", nil)
	missing.SetPathValue("id", "99")
	mw := httptest.NewRecorder()
	a.metrics(mw, missing)
	if mw.Code != 404 {
		t.Fatalf("missing monitor status=%d body=%s", mw.Code, mw.Body.String())
	}
}
