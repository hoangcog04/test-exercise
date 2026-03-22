package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type RestAdapter struct {
	URL    string
	ver    string
	client *http.Client
}

func NewRestAdapter(hostname string, ver string) *RestAdapter {
	if ver == "" {
		ver = "v1"
	}

	client := &http.Client{}
	ra := &RestAdapter{
		URL:    fmt.Sprintf("https://%s/route/%s/car", hostname, ver),
		client: client,
	}

	return ra
}

// GET /{service}/{version}/{profile}/{coordinates}[.{format}]?option=value&option=value
func (r *RestAdapter) FetchRoute(ctx context.Context, path string, params map[string]string) (map[string]any, error) {
	u, err := url.Parse(r.URL + path)
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}

	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	var out map[string]any
	cfg := DefaultRetryConfig()

	err = Retry(ctx, cfg, func(ctx context.Context) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return NewPermanentError(fmt.Errorf("create request failed: %w", err))
		}

		resp, err := r.client.Do(req)
		if err != nil {
			return NewRetryableError(fmt.Errorf("request failed: %w", err))
		}
		defer resp.Body.Close()

		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return NewPermanentError(fmt.Errorf("read response body: %w", err))
		}

		code := resp.StatusCode
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			return NewRetryableError(fmt.Errorf("upstream error (%d), invalid json: %w", code, err))
		}

		if code == http.StatusTooManyRequests || code >= http.StatusInternalServerError {
			return NewRetryableError(fmt.Errorf("upstream error (%d): %v", code, body))
		}

		if code == http.StatusOK || code == http.StatusBadRequest {
			out = body
			return nil
		}

		return NewPermanentError(fmt.Errorf("unexpected status (%d): %v", code, body))
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
