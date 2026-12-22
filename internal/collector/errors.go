package collector

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
)

// ErrorKind 采集失败的结构化错误分类，供上层与前端给出友好提示与重试策略。
type ErrorKind string

const (
	ErrKindNetwork  ErrorKind = "network"
	ErrKindTimeout  ErrorKind = "timeout"
	ErrKindHTTP     ErrorKind = "http"
	ErrKindParse    ErrorKind = "parse"
	ErrKindCanceled ErrorKind = "canceled"
	ErrKindUnknown  ErrorKind = "unknown"
)

// FetchError 带有结构化分类与状态码的采集错误。
type FetchError struct {
	Kind       ErrorKind
	URL        string
	StatusCode int
	Cause      error
}

func (e *FetchError) Error() string {
	if e == nil {
		return ""
	}
	if e.Kind == ErrKindHTTP && e.StatusCode > 0 {
		return fmt.Sprintf("抓取失败 %s: HTTP %d", e.URL, e.StatusCode)
	}
	if e.Cause != nil {
		return fmt.Sprintf("抓取失败 %s: %v", e.URL, e.Cause)
	}
	return fmt.Sprintf("抓取失败 %s: %s", e.URL, e.Kind)
}

func (e *FetchError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// FriendlyMessage 返回面向用户的中文提示文案。
func (e *FetchError) FriendlyMessage() string {
	if e == nil {
		return ""
	}
	switch e.Kind {
	case ErrKindTimeout:
		return "连接 TrendShift（trendshift.io）超时，请检查网络连接或代理设置后重试"
	case ErrKindNetwork:
		return "无法连接到 TrendShift（trendshift.io），请检查网络连接或代理设置后重试"
	case ErrKindHTTP:
		if e.StatusCode == 403 || e.StatusCode == 429 {
			return fmt.Sprintf("TrendShift 访问暂时受限（HTTP %d），请稍后重试", e.StatusCode)
		}
		if e.StatusCode >= 500 {
			return fmt.Sprintf("TrendShift 服务暂时不可用（HTTP %d），请稍后重试", e.StatusCode)
		}
		return fmt.Sprintf("TrendShift 返回异常状态（HTTP %d），请稍后重试", e.StatusCode)
	case ErrKindParse:
		return "已连接 TrendShift，但榜单数据解析失败（源站页面格式可能已变更）"
	case ErrKindCanceled:
		return "采集已取消"
	default:
		return "获取 TrendShift 榜单失败，请稍后重试"
	}
}

// ClassifyError 将任意采集错误归类为 ErrorKind。
func ClassifyError(err error) ErrorKind {
	if err == nil {
		return ""
	}
	var fe *FetchError
	if errors.As(err, &fe) && fe.Kind != "" {
		return fe.Kind
	}
	if errors.Is(err, context.Canceled) {
		return ErrKindCanceled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrKindTimeout
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return ErrKindTimeout
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline exceeded") {
		return ErrKindTimeout
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return ErrKindNetwork
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return ErrKindNetwork
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return ErrKindNetwork
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return ErrKindNetwork
	}
	for _, token := range []string{
		"tls:", "x509:", "proxyconnect", "no such host",
		"connection refused", "connection reset", "network is unreachable",
		"wsarecv", "wsasend",
	} {
		if strings.Contains(msg, token) {
			return ErrKindNetwork
		}
	}
	return ErrKindUnknown
}

// IsConnectivityError 判断错误是否属于主机级连通性问题（网络不通 / 超时）。
// 遇到这类错误时同一主机（trendshift.io）的其余榜单无需继续重试。
func IsConnectivityError(err error) bool {
	kind := ClassifyError(err)
	return kind == ErrKindNetwork || kind == ErrKindTimeout
}

// FriendlyError 返回错误对应的面向用户友好文案。
func FriendlyError(err error) string {
	if err == nil {
		return ""
	}
	var fe *FetchError
	if errors.As(err, &fe) {
		return fe.FriendlyMessage()
	}
	kind := ClassifyError(err)
	return (&FetchError{Kind: kind, Cause: err}).FriendlyMessage()
}
