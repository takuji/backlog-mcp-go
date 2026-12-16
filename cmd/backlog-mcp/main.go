package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	b "github.com/takuji/backlog-api-client-go"
	server "github.com/takuji/backlog-mcp-go"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	port := flag.Int("port", 0, "loopback HTTP port, zero for stdio")
	flag.Parse()
	c, err := b.NewClient(b.Config{Host: os.Getenv("BACKLOG_BASE_URL"), APIKey: os.Getenv("BACKLOG_API_KEY"), Timeout: 30 * time.Second})
	if err != nil {
		log.Fatal("Check BACKLOG_BASE_URL and BACKLOG_API_KEY")
	}
	s := server.New(c)
	if *port == 0 {
		log.Fatal(s.Run(context.Background(), &mcp.StdioTransport{}))
	}
	h := http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", *port), Handler: server.Handler(s, *port), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(h.ListenAndServe())
}
