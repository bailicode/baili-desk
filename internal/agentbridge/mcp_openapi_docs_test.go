package agentbridge

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func mcpPost(t *testing.T, url, accept, body string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("new req: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do req: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return resp, raw
}

func TestMCPHandshakeToolsResourcesAndMethods(t *testing.T) {
	_, baseURL, _ := startTestServer(t, false)
	mcpURL := baseURL + "/mcp"

	// GET /mcp -> 405 with Allow: POST, DELETE
	resp, err := http.Get(mcpURL)
	if err != nil {
		t.Fatalf("GET /mcp: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed || resp.Header.Get("Allow") != "POST, DELETE" {
		t.Fatalf("GET /mcp got status=%d Allow=%q", resp.StatusCode, resp.Header.Get("Allow"))
	}

	// DELETE /mcp -> 204
	delReq, _ := http.NewRequest(http.MethodDelete, mcpURL, nil)
	delResp, err := http.DefaultClient.Do(delReq)
	if err != nil {
		t.Fatalf("DELETE /mcp: %v", err)
	}
	_ = delResp.Body.Close()
	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /mcp status=%d, want 204", delResp.StatusCode)
	}

	// initialize (latest 2025-03-26)
	_, raw := mcpPost(t, mcpURL, "application/json", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	var initRes struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &initRes); err != nil || initRes.Result.ProtocolVersion != "2025-03-26" {
		t.Fatalf("init latest failed: %s (err=%v)", raw, err)
	}

	// initialize (compat 2024-11-05)
	_, raw = mcpPost(t, mcpURL, "application/json", `{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`)
	if err := json.Unmarshal(raw, &initRes); err != nil || initRes.Result.ProtocolVersion != "2024-11-05" {
		t.Fatalf("init compat failed: %s (err=%v)", raw, err)
	}

	// notifications/initialized -> 202
	nResp, _ := mcpPost(t, mcpURL, "application/json", `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	if nResp.StatusCode != http.StatusAccepted {
		t.Fatalf("notifications/initialized status=%d, want 202", nResp.StatusCode)
	}

	// ping via SSE
	sseResp, sseRaw := mcpPost(t, mcpURL, "text/event-stream", `{"jsonrpc":"2.0","id":3,"method":"ping"}`)
	if !strings.Contains(sseResp.Header.Get("Content-Type"), "text/event-stream") || !strings.Contains(string(sseRaw), "event: message") {
		t.Fatalf("expected SSE response, ct=%q body=%s", sseResp.Header.Get("Content-Type"), sseRaw)
	}

	// tools/list: default config has invest=false -> 16 visible tools, all readOnlyHint=true
	_, raw = mcpPost(t, mcpURL, "application/json", `{"jsonrpc":"2.0","id":4,"method":"tools/list"}`)
	var listRes struct {
		Result struct {
			Tools []struct {
				Name        string         `json:"name"`
				Annotations map[string]any `json:"annotations"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &listRes); err != nil {
		t.Fatalf("unmarshal tools/list: %v", err)
	}
	if len(listRes.Result.Tools) != 16 {
		t.Fatalf("expected 16 tools with invest off, got %d", len(listRes.Result.Tools))
	}
	for _, tl := range listRes.Result.Tools {
		if tl.Name == "bailidesk_invest_overview" || tl.Name == "bailidesk_stock_research" {
			t.Fatalf("invest tool %q must be hidden when invest expose is false", tl.Name)
		}
		if tl.Annotations["readOnlyHint"] != true || tl.Annotations["destructiveHint"] != false || tl.Annotations["idempotentHint"] != true {
			t.Fatalf("tool %q missing readOnly annotations: %+v", tl.Name, tl.Annotations)
		}
	}

	// tools/call on enabled tool
	_, raw = mcpPost(t, mcpURL, "application/json", `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"bailidesk_overview","arguments":{}}}`)
	var callRes struct {
		Result struct {
			IsError bool `json:"isError"`
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &callRes); err != nil || callRes.Result.IsError || len(callRes.Result.Content) == 0 {
		t.Fatalf("tools/call overview failed: %s (err=%v)", raw, err)
	}

	// tools/call on disabled invest tool -> isError: true
	_, raw = mcpPost(t, mcpURL, "application/json", `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"bailidesk_invest_overview","arguments":{}}}`)
	if err := json.Unmarshal(raw, &callRes); err != nil || !callRes.Result.IsError {
		t.Fatalf("expected isError for disabled invest tool, got: %s", raw)
	}

	// resources/list & resources/read for all 5 URIs
	_, raw = mcpPost(t, mcpURL, "application/json", `{"jsonrpc":"2.0","id":7,"method":"resources/list"}`)
	var resList struct {
		Result struct {
			Resources []struct {
				URI string `json:"uri"`
			} `json:"resources"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &resList); err != nil || len(resList.Result.Resources) != 5 {
		t.Fatalf("expected 5 resources, got %s (err=%v)", raw, err)
	}
	for _, r := range resList.Result.Resources {
		_, rraw := mcpPost(t, mcpURL, "application/json", `{"jsonrpc":"2.0","id":8,"method":"resources/read","params":{"uri":"`+r.URI+`"}}`)
		if !strings.Contains(string(rraw), `"contents"`) {
			t.Fatalf("resources/read %s failed: %s", r.URI, rraw)
		}
	}
}

func TestOpenAPIValidityAndDocsZeroExternalURLs(t *testing.T) {
	_, baseURL, _ := startTestServer(t, false)

	resp, err := http.Get(baseURL + "/openapi.json")
	if err != nil {
		t.Fatalf("GET /openapi.json: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	var spec struct {
		OpenAPI string                    `json:"openapi"`
		Paths   map[string]map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("invalid openapi json: %v", err)
	}
	if spec.OpenAPI != "3.1.0" {
		t.Fatalf("expected openapi 3.1.0, got %q", spec.OpenAPI)
	}
	for _, tl := range AllTools() {
		if _, ok := spec.Paths[tl.RestPath]; !ok {
			t.Fatalf("openapi missing route %s for tool %s", tl.RestPath, tl.Name)
		}
	}

	// /docs must be 100% offline with zero http:// or https:// references anywhere.
	dResp, err := http.Get(baseURL + "/docs")
	if err != nil {
		t.Fatalf("GET /docs: %v", err)
	}
	dRaw, _ := io.ReadAll(dResp.Body)
	_ = dResp.Body.Close()
	html := strings.ToLower(string(dRaw))
	if strings.Contains(html, "http://") || strings.Contains(html, "https://") {
		t.Fatalf("/docs HTML must contain ZERO external http:// or https:// URLs")
	}
	if !strings.Contains(dResp.Header.Get("Content-Security-Policy"), "default-src 'self'") {
		t.Fatalf("missing strict CSP header on /docs: %q", dResp.Header.Get("Content-Security-Policy"))
	}
}
