package energinet

import (
	"context"
	"encoding/json"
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

			var filter map[string][]string

			if err := json.Unmarshal(
				[]byte(r.URL.Query().Get("filter")),
				&filter,
			); err != nil {
				t.Fatalf("decode filter: %v", err)
			}

			if len(filter["PriceArea"]) != 1 ||
				filter["PriceArea"][0] != "DK2" {
				t.Errorf("expected PriceArea DK2, got %v", filter)
			}

			w.Header().Set("Content-Type", "application/json")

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
		baseURL:    server.URL,
	}

	records, err := client.FetchLatest(
		context.Background(),
		"DK2",
		1,
	)
	if err != nil {
		t.Fatalf("FetchLatest returned an error: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}

	record := records[0]

	if record.PriceArea != "DK2" {
		t.Errorf("expected DK2, got %s", record.PriceArea)
	}

	if record.DayAheadPriceDKK != 746.0 {
		t.Errorf("expected price 746.0, got %f", record.DayAheadPriceDKK)
	}
}

func TestFetchLatestRejectsInvalidInput(t *testing.T) {
	client := &Client{}

	tests := []struct {
		name  string
		area  string
		limit int
	}{
		{name: "empty price area", area: "", limit: 1},
		{name: "zero limit", area: "DK2", limit: 0},
		{name: "limit too high", area: "DK2", limit: 10001},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.FetchLatest(
				context.Background(),
				tt.area,
				tt.limit,
			)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestFetchLatestHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "internal server error", http.StatusInternalServerError)
		},
	))
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		baseURL:    server.URL,
	}

	_, err := client.FetchLatest(context.Background(), "DK2", 1)

	if err == nil {
		t.Fatal("expected an error for HTTP 500, got nil")
	}
}

func TestFetchLatestInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintln(w, `{"total": 1, "records": [invalid json]}`)
		},
	))
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		baseURL:    server.URL,
	}

	_, err := client.FetchLatest(context.Background(), "DK2", 1)

	if err == nil {
		t.Fatal("expected an error for invalid JSON, got nil")
	}
}

func TestFetchLatestCancelledRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	client := &Client{
		httpClient: server.Client(),
		baseURL:    server.URL,
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.FetchLatest(ctx, "DK2", 1)

	if err == nil {
		t.Fatal("expected an error for cancelled request, got nil")
	}
}
