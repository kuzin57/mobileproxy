package engine

import (
	"bytes"
	"net"
	"strconv"
	"testing"

	"github.com/kuzin57/mobileproxy/internal/vless"
	"github.com/xtls/xray-core/core"
	_ "github.com/xtls/xray-core/main/distro/all"
)

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	return port
}

func TestStartStopLocalSOCKS(t *testing.T) {
	p := New()
	link := "vless://11111111-1111-1111-1111-111111111111@127.0.0.1:1?type=tcp&security=none&encryption=none"
	port := freePort(t)
	if err := p.Start(link, port); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Stop() })

	if !p.IsRunning() {
		t.Fatal("expected running")
	}
	want := "127.0.0.1:" + strconv.Itoa(port)
	if p.SocksAddress() != want {
		t.Fatalf("addr: %s", p.SocksAddress())
	}

	conn, err := net.Dial("tcp", want)
	if err != nil {
		t.Fatalf("socks not listening: %v", err)
	}
	_ = conn.Close()

	if err := p.Stop(); err != nil {
		t.Fatal(err)
	}
	if p.IsRunning() {
		t.Fatal("expected stopped")
	}
}

func TestLoadGeneratedConfigs(t *testing.T) {
	cases := []string{
		"vless://11111111-1111-1111-1111-111111111111@example.com:443?type=tcp&security=none&encryption=none",
		"vless://11111111-1111-1111-1111-111111111111@example.com:443?type=tcp&security=tls&sni=example.com&fp=chrome&encryption=none",
		"vless://11111111-1111-1111-1111-111111111111@203.0.113.1:443?flow=xtls-rprx-vision&encryption=none&type=tcp&security=reality&sni=www.microsoft.com&fp=chrome&pbk=jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0&sid=abcd",
		"vless://11111111-1111-1111-1111-111111111111@example.com:443?type=ws&security=tls&path=%2Fws&host=example.com&sni=example.com&fp=chrome&encryption=none",
		"vless://11111111-1111-1111-1111-111111111111@example.com:443?type=grpc&security=tls&serviceName=gun&sni=example.com&encryption=none",
	}
	for _, raw := range cases {
		link, err := vless.Parse(raw)
		if err != nil {
			t.Fatalf("parse %s: %v", raw, err)
		}
		cfg, err := vless.XrayConfig(link, 10808)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := core.LoadConfig("json", bytes.NewReader(cfg)); err != nil {
			t.Fatalf("load %s: %v\n%s", raw, err, cfg)
		}
	}
}
