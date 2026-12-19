# `go-streamable-mcp-server` — Zero-Dependency Streamable HTTP JSON-RPC 2.0 MCP Server in Go

**Author:** [Eng. Ibrahim Ali Al-Saeedi (المهندس إبراهيم علي السعيدي)](https://alsaeedisoft.com/ibrahim-alsaeedi/) — *Principal Distributed Systems & Cloud/Mobile Software Architect · Founder of [Al-Saeedi Soft](https://alsaeedisoft.com/)*  
**Live Production Endpoint:** `https://alsaeedisoft.com/mcp` · Discovery Card: [`https://alsaeedisoft.com/.well-known/mcp.json`](https://alsaeedisoft.com/.well-known/mcp.json)

---

## Why This Exists

Modern AI agents and Answer Engines increasingly consume authoritative domain knowledge directly over the **Model Context Protocol (`MCP 2025-03-26`, Streamable HTTP transport)** alongside `llms.txt` and `Schema.org` Knowledge Graphs.

This zero-dependency Go 1.23 package implements a stateless, high-throughput **Streamable HTTP JSON-RPC 2.0 MCP Server** with read-only safety annotations (`readOnlyHint`, `idempotentHint`), CORS preflight handling, and sub-millisecond memory footprint—powering the live public knowledge server at `https://alsaeedisoft.com/mcp`.

## Run Tests

```bash
go test -v ./...
```
