package checker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultAPIURL         = "http://localhost:8080"
	defaultRabbitURL      = "http://localhost:15672"
	defaultRabbitExchange = "search.events"
	defaultRoutingKey     = "search.query.created"
	defaultTimeout        = 5 * time.Second
	pollInterval          = 200 * time.Millisecond
)

type Config struct {
	APIURL         string
	RabbitURL      string
	RabbitUser     string
	RabbitPassword string
	RabbitExchange string
	RoutingKey     string
	Query          string
	Timeout        time.Duration
}

type LoadConfig struct {
	Events      int
	Concurrency int
	QueryPrefix string
	QueryCount  int
}

type LoadEvent struct {
	EventID    string
	Query      string
	UserIDHash string
}

type LoadResult struct {
	Sent     int64
	Failed   int64
	Duration time.Duration
}

func (c Config) WithDefaults() Config {
	if c.APIURL == "" {
		c.APIURL = defaultAPIURL
	}
	if c.RabbitURL == "" {
		c.RabbitURL = defaultRabbitURL
	}
	if c.RabbitExchange == "" {
		c.RabbitExchange = defaultRabbitExchange
	}
	if c.RoutingKey == "" {
		c.RoutingKey = defaultRoutingKey
	}
	if c.Query == "" {
		c.Query = fmt.Sprintf("top-check-%d", time.Now().UnixNano())
	}
	if c.Timeout <= 0 {
		c.Timeout = defaultTimeout
	}
	return c
}

func (c LoadConfig) WithDefaults() LoadConfig {
	if c.Events <= 0 {
		c.Events = 1000
	}
	if c.Concurrency <= 0 {
		c.Concurrency = 10
	}
	if c.QueryPrefix == "" {
		c.QueryPrefix = "load-query"
	}
	if c.QueryCount <= 0 {
		c.QueryCount = 100
	}
	if c.Concurrency > c.Events {
		c.Concurrency = c.Events
	}
	return c
}

type Runner struct {
	cfg    Config
	client *http.Client
	out    io.Writer
}

func NewRunner(cfg Config, out io.Writer) *Runner {
	cfg = cfg.WithDefaults()
	if out == nil {
		out = io.Discard
	}

	return &Runner{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
		out: out,
	}
}

func (r *Runner) Run(ctx context.Context) error {
	if err := r.checkHealth(ctx); err != nil {
		return err
	}
	r.ok("health endpoint")

	eventID := fmt.Sprintf("check-%d", time.Now().UnixNano())
	occurredAt := time.Now().UTC()
	if err := r.publishSearchEvent(ctx, eventID, occurredAt); err != nil {
		return err
	}
	r.ok("published search event")

	if err := r.waitForTopState(ctx, true); err != nil {
		return err
	}
	r.ok("query appeared in top")

	addedStopList := false
	if err := r.addStopListQuery(ctx); err != nil {
		return err
	}
	addedStopList = true
	defer func() {
		if addedStopList {
			_ = r.removeStopListQuery(context.Background())
		}
	}()
	r.ok("added query to stop-list")

	if err := r.waitForTopState(ctx, false); err != nil {
		return err
	}
	r.ok("query hidden by stop-list")

	if err := r.removeStopListQuery(ctx); err != nil {
		return err
	}
	addedStopList = false
	r.ok("removed query from stop-list")

	if err := r.waitForTopState(ctx, true); err != nil {
		return err
	}
	r.ok("query returned to top")

	return nil
}

func (r *Runner) SendLoad(ctx context.Context, loadCfg LoadConfig) (LoadResult, error) {
	loadCfg = loadCfg.WithDefaults()
	startedAt := time.Now()

	jobs := make(chan int)
	var sent atomic.Int64
	var failed atomic.Int64
	var firstErr atomic.Value

	var wg sync.WaitGroup
	wg.Add(loadCfg.Concurrency)
	for workerID := 0; workerID < loadCfg.Concurrency; workerID++ {
		go func() {
			defer wg.Done()
			for index := range jobs {
				event := LoadEventForIndex(index, loadCfg.QueryPrefix, loadCfg.QueryCount)
				if err := r.publishLoadEvent(ctx, event); err != nil {
					failed.Add(1)
					if firstErr.Load() == nil {
						firstErr.Store(err)
					}
					continue
				}

				currentSent := sent.Add(1)
				if currentSent%1000 == 0 || currentSent == int64(loadCfg.Events) {
					fmt.Fprintf(r.out, "[progress] sent %d/%d\n", currentSent, loadCfg.Events)
				}
			}
		}()
	}

	for i := 0; i < loadCfg.Events; i++ {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return LoadResult{Sent: sent.Load(), Failed: failed.Load(), Duration: time.Since(startedAt)}, ctx.Err()
		case jobs <- i:
		}
	}
	close(jobs)
	wg.Wait()

	result := LoadResult{
		Sent:     sent.Load(),
		Failed:   failed.Load(),
		Duration: time.Since(startedAt),
	}
	if loadedErr := firstErr.Load(); loadedErr != nil {
		return result, loadedErr.(error)
	}
	return result, nil
}

func (r *Runner) checkHealth(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, joinURL(r.cfg.APIURL, "/healthz"), nil)
	if err != nil {
		return err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("health request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return responseError("health request", resp)
	}
	return nil
}

func (r *Runner) publishSearchEvent(ctx context.Context, eventID string, occurredAt time.Time) error {
	payload, err := BuildSearchEventPayload(eventID, r.cfg.Query, occurredAt)
	if err != nil {
		return err
	}

	return r.publishPayload(ctx, payload)
}

func (r *Runner) publishLoadEvent(ctx context.Context, event LoadEvent) error {
	payload, err := BuildLoadEventPayload(event, time.Now().UTC())
	if err != nil {
		return err
	}

	return r.publishPayload(ctx, payload)
}

func (r *Runner) publishPayload(ctx context.Context, payload string) error {
	requestBody, err := json.Marshal(rabbitPublishRequest{
		Properties:      map[string]any{},
		RoutingKey:      r.cfg.RoutingKey,
		Payload:         payload,
		PayloadEncoding: "string",
	})
	if err != nil {
		return err
	}

	publishURL := joinURL(
		r.cfg.RabbitURL,
		"/api/exchanges/%2f/"+url.PathEscape(r.cfg.RabbitExchange)+"/publish",
	)

	deadline := time.Now().Add(r.cfg.Timeout)
	var lastErr error
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, publishURL, bytes.NewReader(requestBody))
		if err != nil {
			return err
		}
		req.SetBasicAuth(r.cfg.RabbitUser, r.cfg.RabbitPassword)
		req.Header.Set("Content-Type", "application/json")

		resp, err := r.client.Do(req)
		if err == nil {
			lastErr = r.checkPublishResponse(resp)
			if lastErr == nil {
				return nil
			}
		} else {
			lastErr = fmt.Errorf("publish request failed: %w", err)
		}

		if time.Now().After(deadline) {
			return lastErr
		}
		if err := sleep(ctx, pollInterval); err != nil {
			return err
		}
	}
}

func (r *Runner) checkPublishResponse(resp *http.Response) error {
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return responseError("publish request", resp)
	}

	var result rabbitPublishResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode publish response: %w", err)
	}
	if !result.Routed {
		return errors.New("publish request was accepted but not routed")
	}
	return nil
}

func (r *Runner) waitForTopState(ctx context.Context, wantPresent bool) error {
	deadline := time.Now().Add(r.cfg.Timeout)
	var lastBody []byte

	for {
		body, err := r.getTop(ctx)
		if err != nil {
			return err
		}
		lastBody = body

		found, err := TopContainsQuery(body, r.cfg.Query)
		if err != nil {
			return err
		}
		if found == wantPresent {
			return nil
		}

		if time.Now().After(deadline) {
			if wantPresent {
				return fmt.Errorf("query %q did not appear in top before timeout; last response: %s", r.cfg.Query, string(lastBody))
			}
			return fmt.Errorf("query %q was still visible before timeout; last response: %s", r.cfg.Query, string(lastBody))
		}
		if err := sleep(ctx, pollInterval); err != nil {
			return err
		}
	}
}

func (r *Runner) getTop(ctx context.Context) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, joinURL(r.cfg.APIURL, "/v1/top-searches?limit=10"), nil)
	if err != nil {
		return nil, err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("top request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, responseError("top request", resp)
	}

	return io.ReadAll(resp.Body)
}

func (r *Runner) addStopListQuery(ctx context.Context) error {
	body, err := json.Marshal(stopListRequest{Query: r.cfg.Query})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, joinURL(r.cfg.APIURL, "/v1/stop-list"), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("stop-list add request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return responseError("stop-list add request", resp)
	}
	return nil
}

func (r *Runner) removeStopListQuery(ctx context.Context) error {
	endpoint := "/v1/stop-list?query=" + url.QueryEscape(r.cfg.Query)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, joinURL(r.cfg.APIURL, endpoint), nil)
	if err != nil {
		return err
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("stop-list delete request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return responseError("stop-list delete request", resp)
	}
	return nil
}

func (r *Runner) ok(message string) {
	fmt.Fprintf(r.out, "[ok] %s\n", message)
}

func BuildSearchEventPayload(eventID, query string, occurredAt time.Time) (string, error) {
	payload := searchEventPayload{
		SchemaVersion: 1,
		EventID:       eventID,
		Query:         query,
		OccurredAt:    occurredAt.UTC().Format(time.RFC3339),
		Actor: actorPayload{
			UserIDHash: "top-req-check-user",
		},
		Source: "top-req-check",
		IsBot:  false,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func BuildLoadEventPayload(event LoadEvent, occurredAt time.Time) (string, error) {
	payload := searchEventPayload{
		SchemaVersion: 1,
		EventID:       event.EventID,
		Query:         event.Query,
		OccurredAt:    occurredAt.UTC().Format(time.RFC3339),
		Actor: actorPayload{
			UserIDHash: event.UserIDHash,
		},
		Source: "top-req-check-load",
		IsBot:  false,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func LoadEventForIndex(index int, queryPrefix string, queryCount int) LoadEvent {
	if queryPrefix == "" {
		queryPrefix = "load-query"
	}
	if queryCount <= 0 {
		queryCount = 100
	}

	return LoadEvent{
		EventID:    fmt.Sprintf("load-%d", index),
		Query:      fmt.Sprintf("%s-%d", queryPrefix, index%queryCount),
		UserIDHash: fmt.Sprintf("load-user-%d", index),
	}
}

func TopContainsQuery(body []byte, query string) (bool, error) {
	var response topSearchesResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return false, fmt.Errorf("decode top response: %w", err)
	}
	for _, item := range response.Items {
		if item.Query == query {
			return true, nil
		}
	}
	return false, nil
}

func responseError(action string, resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("%s returned status %d: %s", action, resp.StatusCode, strings.TrimSpace(string(body)))
}

func sleep(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func joinURL(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + path
}

type rabbitPublishRequest struct {
	Properties      map[string]any `json:"properties"`
	RoutingKey      string         `json:"routing_key"`
	Payload         string         `json:"payload"`
	PayloadEncoding string         `json:"payload_encoding"`
}

type rabbitPublishResponse struct {
	Routed bool `json:"routed"`
}

type searchEventPayload struct {
	SchemaVersion int          `json:"schema_version"`
	EventID       string       `json:"event_id"`
	Query         string       `json:"query"`
	OccurredAt    string       `json:"occurred_at"`
	Actor         actorPayload `json:"actor"`
	Source        string       `json:"source"`
	IsBot         bool         `json:"is_bot"`
}

type actorPayload struct {
	UserIDHash    string `json:"user_id_hash"`
	SessionIDHash string `json:"session_id_hash,omitempty"`
	IPHash        string `json:"ip_hash,omitempty"`
}

type stopListRequest struct {
	Query string `json:"query"`
}

type topSearchesResponse struct {
	Items []topItem `json:"items"`
}

type topItem struct {
	Query string `json:"query"`
	Count int64  `json:"count"`
}
