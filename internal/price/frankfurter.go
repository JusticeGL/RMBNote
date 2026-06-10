package price

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Frankfurter sources ECB reference rates from frankfurter.app (no API key).
type Frankfurter struct{}

// Name identifies the provider in stored rate rows.
func (Frankfurter) Name() string { return "frankfurter" }

// FetchRates returns base-currency units per one unit of each requested code.
// frankfurter's /latest?from=BASE returns foreign units per one base unit, so
// the value is inverted to match our rate-to-base convention.
func (Frankfurter) FetchRates(base string, codes []string) (map[string]float64, error) {
	url := fmt.Sprintf("https://api.frankfurter.app/latest?from=%s", base)
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("frankfurter status %d", resp.StatusCode)
	}
	var payload struct {
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	out := make(map[string]float64)
	for _, code := range codes {
		if perBase, ok := payload.Rates[code]; ok && perBase > 0 {
			out[code] = 1 / perBase
		}
	}
	return out, nil
}
