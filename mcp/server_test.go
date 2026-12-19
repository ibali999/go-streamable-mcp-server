package mcp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStreamableHTTPMCPHandshakeAndCall(t *testing.T) {
	srv := NewServer("alsaeedisoft-mcp", "Al-Saeedi Knowledge MCP", "2.0.0")
	srv.RegisterReadOnlyTool(Tool{
		Name:        "get_architect_profile",
		Title:       "Get Principal Architect Profile",
		Description: "Returns canonical architect metadata",
		Handler: func(args map[string]any) (string, error) {
			return "Eng. Ibrahim Ali Al-Saeedi — Principal Distributed Systems Architect", nil
		},
	})

	// 1. Initialize
	initBody := []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(initBody)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), ProtocolVersion) {
		t.Fatalf("initialize failed: %d %s", rec.Code, rec.Body.String())
	}

	// 2. Call Tool
	callBody := []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"get_architect_profile"}}`)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(callBody)))
	var resp map[string]any
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rec2.Body.String(), "Principal Distributed Systems Architect") {
		t.Fatalf("unexpected tool response: %s", rec2.Body.String())
	}
}
