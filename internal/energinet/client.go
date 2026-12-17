package energinet

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const baseURL = "https://api.energidataservice.dk/dataset/DayAheadPrices"

// Client communicates with the Energinet API.
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// NewClient creates an Energinet API client.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		baseURL: baseURL,
	}
}

// Response represents the API response.
type Response struct {
	Total   int      `json:"total"`
	Records []Record `json:"records"`
}

// Record represents one 15-minute electricity-price interval.
type Record struct {
	TimeUTC          string  `json:"TimeUTC"`
	TimeDK           string  `json:"TimeDK"`
	PriceArea        string  `json:"PriceArea"`
	DayAheadPriceEUR float64 `json:"DayAheadPriceEUR"`
	DayAheadPriceDKK float64 `json:"DayAheadPriceDKK"`
}

// FetchLatest retrieves the latest electricity-price records
// for the requested price area.
func (c *Client) FetchLatest(
	ctx context.Context,
	area string,
	limit int,
) ([]Record, error) {
	if area == "" {
		return nil, fmt.Errorf("price area cannot be empty")
	}

	if limit < 1 || limit > 10000 {
		return nil, fmt.Errorf("limit must be between 1 and 10000")
	}

	filter, err := json.Marshal(map[string][]string{
		"PriceArea": {area},
	})
	if err != nil {
		return nil, fmt.Errorf("encode price area filter: %w", err)
	}

	params := url.Values{}
	params.Set("filter", string(filter))
	params.Set("limit", strconv.Itoa(limit))
	params.Set("sort", "TimeUTC desc")

	requestURL := c.baseURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		requestURL,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create Energinet request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request Energinet: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Energinet returned HTTP status %d", resp.StatusCode)
	}

	var result Response

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode Energinet response: %w", err)
	}

	return result.Records, nil
}

// FetchRange retrieves all electricity-price records for a price area within specified time range.
func (c *Client) FetchRange(
	ctx context.Context,
	area string,
	start time.Time,
	end time.Time,
) ([]Record, error) {
	if area == "" {
		return nil, fmt.Errorf("price area cannot be empty")
	}

	if start.IsZero() || end.IsZero() || !start.Before(end) {
		return nil, fmt.Errorf("invalid date range: start must be before end")
	}

	if start.Second() != 0 || start.Nanosecond() != 0 ||
		end.Second() != 0 || end.Nanosecond() != 0 {
		return nil, fmt.Errorf("start and end must have minute precision")
	}

	location, err := time.LoadLocation("Europe/Copenhagen")
	if err != nil {
		return nil, fmt.Errorf("load Danish timezone %w", err)
	}

	filter, err := json.Marshal(map[string][]string{
		"PriceArea": {area},
	})
	if err != nil {
		return nil, fmt.Errorf("encode price area filter %w", err)
	}

	params := url.Values{}
	params.Set("filter", string(filter))
	params.Set("start", start.In(location).Format("2006-01-02T15:04"))
	params.Set("end", end.In(location).Format("2006-01-02T15:04"))
	params.Set("limit", "0")
	params.Set("sort", "TimeUTC asc")

	requestURL := c.baseURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		requestURL,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create Energinet request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request Energinet: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Energinet returned HTTP status %d", resp.StatusCode)
	}

	var result Response

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode Energinet response: %w", err)
	}

	return result.Records, nil
}
