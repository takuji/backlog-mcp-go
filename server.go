package backlogmcp

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	b "github.com/takuji/backlog-api-client-go"
	"net/http"
	"strings"
)

//go:embed schemas.json
var schemas []byte

func New(c *b.Client) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "backlog-mcp", Version: "0.3.0"}, nil)
	var defs map[string]*jsonschema.Schema
	if err := json.Unmarshal(schemas, &defs); err != nil {
		panic(err)
	}
	for name, def := range defs {
		valid, err := def.Resolve(nil)
		if err != nil {
			panic(err)
		}
		s.AddTool(&mcp.Tool{Name: name, Description: def.Description, InputSchema: def}, func(ctx context.Context, r *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			a := map[string]any{}
			if len(r.Params.Arguments) > 0 {
				if err := json.Unmarshal(r.Params.Arguments, &a); err != nil {
					return nil, err
				}
			}
			if err := valid.Validate(a); err != nil {
				return nil, err
			}
			data, err := call(ctx, c, name, a)
			if err != nil {
				return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "Backlog request failed. Check permissions and arguments."}}}, nil
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil
		})
	}
	return s
}

func Handler(s *mcp.Server, port int) http.Handler {
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, nil)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := fmt.Sprintf("127.0.0.1:%d", port)
		if (r.Host != host && r.Host != strings.Replace(host, "127.0.0.1", "localhost", 1)) || r.URL.IsAbs() || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+r.Host {
			http.Error(w, "Forbidden", 403)
			return
		}
		if r.URL.Path != "/mcp" {
			http.NotFound(w, r)
			return
		}
		h.ServeHTTP(w, r)
	})
}
