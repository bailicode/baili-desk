package collector

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestClassifyAndFriendlyError(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		wantKind     ErrorKind
		wantConn     bool
		wantContains string
	}{
		{
			name:         "context canceled",
			err:          context.Canceled,
			wantKind:     ErrKindCanceled,
			wantConn:     false,
			wantContains: "取消",
		},
		{
			name:         "context deadline exceeded",
			err:          context.DeadlineExceeded,
			wantKind:     ErrKindTimeout,
			wantConn:     true,
			wantContains: "超时",
		},
		{
			name:         "dns error",
			err:          &net.DNSError{Err: "no such host", Name: "trendshift.io"},
			wantKind:     ErrKindNetwork,
			wantConn:     true,
			wantContains: "无法连接",
		},
		{
			name:         "url error connection refused",
			err:          &url.Error{Op: "Get", URL: "https://trendshift.io/", Err: errors.New("connection refused")},
			wantKind:     ErrKindNetwork,
			wantConn:     true,
			wantContains: "无法连接",
		},
		{
			name:         "tls error string",
			err:          errors.New("tls: handshake failure"),
			wantKind:     ErrKindNetwork,
			wantConn:     true,
			wantContains: "无法连接",
		},
		{
			name:         "proxyconnect error string",
			err:          errors.New("proxyconnect tcp: dial tcp 127.0.0.1:7890: connectex"),
			wantKind:     ErrKindNetwork,
			wantConn:     true,
			wantContains: "无法连接",
		},
		{
			name:         "http 403",
			err:          &FetchError{Kind: ErrKindHTTP, URL: "https://trendshift.io/", StatusCode: 403},
			wantKind:     ErrKindHTTP,
			wantConn:     false,
			wantContains: "受限",
		},
		{
			name:         "http 429",
			err:          &FetchError{Kind: ErrKindHTTP, URL: "https://trendshift.io/", StatusCode: 429},
			wantKind:     ErrKindHTTP,
			wantConn:     false,
			wantContains: "受限",
		},
		{
			name:         "http 503",
			err:          &FetchError{Kind: ErrKindHTTP, URL: "https://trendshift.io/", StatusCode: 503},
			wantKind:     ErrKindHTTP,
			wantConn:     false,
			wantContains: "暂不可用",
		},
		{
			name:         "parse error",
			err:          &FetchError{Kind: ErrKindParse, URL: "https://trendshift.io/", Cause: errors.New("missing key")},
			wantKind:     ErrKindParse,
			wantConn:     false,
			wantContains: "解析失败",
		},
		{
			name:         "io.EOF",
			err:          io.EOF,
			wantKind:     ErrKindNetwork,
			wantConn:     true,
			wantContains: "无法连接",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyError(tc.err); got != tc.wantKind {
				t.Errorf("ClassifyError = %q, want %q", got, tc.wantKind)
			}
			if got := IsConnectivityError(tc.err); got != tc.wantConn {
				t.Errorf("IsConnectivityError = %v, want %v", got, tc.wantConn)
			}
			msg := FriendlyError(tc.err)
			if tc.name == "http 503" {
				// Accept either "暂时不可用" wording
				if !strings.Contains(msg, "不可用") {
					t.Errorf("FriendlyError = %q, expected to mention 不可用", msg)
				}
			} else if !strings.Contains(msg, tc.wantContains) {
				t.Errorf("FriendlyError = %q, expected substring %q", msg, tc.wantContains)
			}
		})
	}
}

func TestFetchAllShortCircuitsOnConnectivityError(t *testing.T) {
	var calls atomic.Int32
	c := &Client{
		client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls.Add(1)
				return nil, &net.DNSError{Err: "no such host", Name: req.URL.Hostname()}
			}),
		},
		retries:    1,
		retryDelay: time.Millisecond,
		ua:         userAgent,
	}

	var progressCalls int
	results := c.FetchAll(context.Background(), "2026-12-22", "2026-12-22 12:00:00", 0, func(src string, count int, err error) {
		progressCalls++
	})
	if calls.Load() != 1 {
		t.Fatalf("expected FetchAll to stop after 1 connectivity failure, got %d requests", calls.Load())
	}
	if len(results) != 1 || progressCalls != 1 {
		t.Fatalf("expected 1 result and 1 progress callback, got results=%d progress=%d", len(results), progressCalls)
	}
	if ClassifyError(results[0].Err) != ErrKindNetwork {
		t.Fatalf("expected ErrKindNetwork, got %v", results[0].Err)
	}
}

func TestFetchAllContinuesOnPerBoardHTTPError(t *testing.T) {
	var calls atomic.Int32
	c := &Client{
		client: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls.Add(1)
				status := http.StatusOK
				body := `<html></html>`
				if req.URL.Path == "/" {
					status = http.StatusNotFound
				}
				return &http.Response{
					StatusCode: status,
					Body:       io.NopCloser(strings.NewReader(body)),
					Header:     make(http.Header),
				}, nil
			}),
		},
		retries:    2,
		retryDelay: time.Millisecond,
		ua:         userAgent,
	}

	results := c.FetchAll(context.Background(), "2026-12-22", "2026-12-22 12:00:00", 0, nil)
	if len(results) != len(SourceOrder) {
		t.Fatalf("expected all %d boards to be attempted, got %d", len(SourceOrder), len(results))
	}
	if ClassifyError(results[0].Err) != ErrKindHTTP {
		t.Fatalf("expected first board ErrKindHTTP, got %v", results[0].Err)
	}
	// First board returns 404 (no retry -> 1 call), other 5 boards return 200 empty html (parse error -> 5 calls)
	if got := calls.Load(); got != int32(len(SourceOrder)) {
		t.Fatalf("expected 404 not to retry (%d total calls), got %d (%s)", len(SourceOrder), got, fmt.Sprint(results[0].Err))
	}
}
