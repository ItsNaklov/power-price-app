package energinet

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchLatest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", r.Method)
			}

			if r.URL.Query().Get("limit") != "1" {
				t.Errorf("expected limit 1")
			}

			fmt.Fprintln(w, `{
				"total": 1,
				"records": [
					{
						"TimeUTC": "2026-12-13T10:00:00",
						"TimeDK": "2026-12-13T11:00:00",
						"PriceArea": "DK2",
						"DayAheadPriceEUR": 100.0,
						"DayAheadPriceDKK": 746.0
					}
				]
			}`)
		},
	))
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
	}

	originalURL := baseURL
	_ = originalURL

	records, err := client.FetchLatest(
		context.Background(),
		"DK2",
		1,
	)
	if err != nil {
		t.Fatalf(
			"FetchLatest returned an error: %v", err,
		)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if records[0].PriceArea != "DK2" {
		t.Errorf("expected DK2, got %s", records[0].PriceArea)
	}
}
