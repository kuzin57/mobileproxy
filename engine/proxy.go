package engine

import (
	"fmt"
	"sync"

	"github.com/kuzin57/mobileproxy/internal/vless"
	"github.com/xtls/xray-core/core"
	_ "github.com/xtls/xray-core/main/distro/all"
)

const DefaultPort = 10808

// Proxy runs a local SOCKS5 inbound and forwards traffic to a VLESS server.
type Proxy struct {
	mu       sync.Mutex
	instance *core.Instance
	addr     string
}

func New() *Proxy {
	return &Proxy{}
}

// Start parses a vless:// link and listens on 127.0.0.1:socksPort.
func (p *Proxy) Start(link string, socksPort int) error {
	if socksPort <= 0 {
		socksPort = DefaultPort
	}
	parsed, err := vless.Parse(link)
	if err != nil {
		return err
	}
	cfg, err := vless.XrayConfig(parsed, socksPort)
	if err != nil {
		return err
	}

	p.mu.Lock()
	if p.instance != nil {
		_ = p.instance.Close()
		p.instance = nil
		p.addr = ""
	}
	p.mu.Unlock()

	instance, err := core.StartInstance("json", cfg)
	if err != nil {
		return fmt.Errorf("не удалось запустить прокси: %w", err)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	p.instance = instance
	p.addr = fmt.Sprintf("127.0.0.1:%d", socksPort)
	return nil
}

func (p *Proxy) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.instance == nil {
		return nil
	}
	err := p.instance.Close()
	p.instance = nil
	p.addr = ""
	return err
}

func (p *Proxy) IsRunning() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.instance != nil
}

func (p *Proxy) SocksAddress() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.addr
}

// ValidateLink checks that a vless:// URL can be parsed.
func ValidateLink(link string) error {
	_, err := vless.Parse(link)
	return err
}
