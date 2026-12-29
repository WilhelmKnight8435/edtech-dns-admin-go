package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    apiError        `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type DNSClient struct {
	BaseURL string
	Key     string
	HTTP    *http.Client
}

type zoneResult struct {
	ZoneID string `json:"zone_id"`
}

type record struct {
	RecordID string `json:"record_id"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	Type     string `json:"record_type"`
}

func (c *DNSClient) call(method, path string, query url.Values, body any, out any) error {
	var encoded []byte
	if body != nil {
		var err error
		encoded, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	u := c.BaseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	for attempt := 0; attempt < 3; attempt++ {
		var payload io.Reader
		if encoded != nil {
			payload = bytes.NewReader(encoded)
		}
		req, err := http.NewRequest(method, u, payload)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.Key)
		req.Header.Set("Content-Type", "application/json")
		res, err := c.HTTP.Do(req)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return readErr
		}
		var env envelope
		if err := json.Unmarshal(data, &env); err != nil {
			return fmt.Errorf("decode envelope: %w", err)
		}
		if !env.OK {
			return fmt.Errorf("infrai %s: %s", env.Error.Code, env.Error.Message)
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt < 2 {
			delay := time.Duration(1<<attempt) * 100 * time.Millisecond
			if retryAfter, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil {
				delay = time.Duration(retryAfter) * time.Second
			}
			time.Sleep(delay)
			continue
		}
		if res.StatusCode >= 500 {
			return fmt.Errorf("infrai transport status %d", res.StatusCode)
		}
		if out == nil {
			return nil
		}
		if len(env.Data) == 0 {
			return errors.New("infrai response has no data")
		}
		return json.Unmarshal(env.Data, out)
	}
	return errors.New("request retries exhausted")
}

func (c *DNSClient) domainGet(domain string) (zoneResult, error) {
	var out zoneResult
	err := c.call("GET", "/v1/dns/domain/get", url.Values{"domain": {domain}}, nil, &out)
	return out, err
}

func (c *DNSClient) domainAdd(domain string) (zoneResult, error) {
	var out zoneResult
	err := c.call("POST", "/v1/dns/domain/add", nil, map[string]any{"domain": domain}, &out)
	return out, err
}

func (c *DNSClient) upsert(zoneID, name, content string) error {
	return c.call("PUT", "/v1/dns/record/upsert", nil, map[string]any{
		"zone_id": zoneID, "record_type": "TXT", "name": name, "content": content,
	}, nil)
}

func (c *DNSClient) list(zoneID string) ([]record, error) {
	var out []record
	err := c.call("GET", "/v1/dns/record/list", url.Values{"zone_id": {zoneID}}, nil, &out)
	return out, err
}

// infrai.dns.record.upsert is the write used by the course-domain workflow.
func (c *DNSClient) ensureZone(domain string) (string, error) {
	zone, err := c.domainGet(domain)
	if err == nil && zone.ZoneID != "" {
		return zone.ZoneID, nil
	}
	zone, err = c.domainAdd(domain)
	if err != nil {
		return "", err
	}
	return zone.ZoneID, nil
}

func txtForDeadline(course string, deadline time.Time) string {
	return fmt.Sprintf("course=%s;deadline=%s", strings.ReplaceAll(course, " ", "-"), deadline.UTC().Format("2006-01-02"))
}
