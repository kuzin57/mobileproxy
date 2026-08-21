package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/kuzin57/mobileproxy/engine"
)

func main() {
	link := flag.String("link", "", "vless:// ссылка")
	port := flag.Int("port", engine.DefaultPort, "локальный SOCKS-порт")
	flag.Parse()

	if *link == "" {
		*link = os.Getenv("VLESS_LINK")
	}
	if *link == "" {
		fmt.Fprintln(os.Stderr, "укажите -link 'vless://...' или переменную VLESS_LINK")
		os.Exit(2)
	}

	p := engine.New()
	if err := p.Start(*link, *port); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("SOCKS5 слушает %s\n", p.SocksAddress())
	fmt.Println("Направьте клиент на этот адрес. Ctrl+C — остановить.")

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch
	_ = p.Stop()
}
