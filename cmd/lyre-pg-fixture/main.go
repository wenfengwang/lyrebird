package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/wenfengwang/lyrebird/internal/pgproxy"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:15432", "Postgres fixture listen address")
	flag.Parse()
	server, err := pgproxy.Listen(*listen)
	if err != nil {
		log.Fatal(err)
	}
	defer server.Close()
	fmt.Printf("LYREBIRD_PG=%s\n", server.Addr())
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
}
