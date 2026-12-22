// Package httpx provides a shared HTTP transport pool so domain packages do
// not accumulate dozens of redundant keep-alive connection pools in memory.
package httpx

import (
	"net/http"
	"sync"
	"time"
)

var (
	transportOnce   sync.Once
	sharedTransport *http.Transport
)

// DefaultTransport returns the process-wide shared *http.Transport configured
// with conservative idle connection limits suited for a desktop application.
func DefaultTransport() *http.Transport {
	transportOnce.Do(func() {
		var tr *http.Transport
		if dt, ok := http.DefaultTransport.(*http.Transport); ok && dt != nil {
			tr = dt.Clone()
		} else {
			tr = &http.Transport{}
		}
		tr.Proxy = systemProxyFunc
		tr.MaxIdleConns = 32
		tr.MaxIdleConnsPerHost = 6
		tr.IdleConnTimeout = 30 * time.Second
		sharedTransport = tr
	})
	return sharedTransport
}

// NewClient returns an *http.Client backed by the shared transport pool.
func NewClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: DefaultTransport(),
	}
}

// CloseIdleConnections releases idle keep-alive sockets held by the shared pool.
func CloseIdleConnections() {
	if sharedTransport != nil {
		sharedTransport.CloseIdleConnections()
	}
}
