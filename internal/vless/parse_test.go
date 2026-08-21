package vless

import (
	"strings"
	"testing"
)

func TestParseReality(t *testing.T) {
	raw := "vless://1b0b723f-0544-4f9c-8df8-2b8975c5e47a@203.0.113.1:443?flow=xtls-rprx-vision&encryption=none&type=tcp&security=reality&sni=www.microsoft.com&fp=chrome&pbk=PUBLICKEY&sid=abcd#MyNode"
	link, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if link.UUID != "1b0b723f-0544-4f9c-8df8-2b8975c5e47a" {
		t.Fatalf("uuid: %s", link.UUID)
	}
	if link.Address != "203.0.113.1" || link.Port != 443 {
		t.Fatalf("addr: %s:%d", link.Address, link.Port)
	}
	if link.Security != "reality" || link.PublicKey != "PUBLICKEY" || link.ShortID != "abcd" {
		t.Fatalf("reality: %+v", link)
	}
	if link.SNI != "www.microsoft.com" || link.FP != "chrome" || link.Flow != "xtls-rprx-vision" {
		t.Fatalf("tls fields: %+v", link)
	}
	if link.Name != "MyNode" {
		t.Fatalf("name: %s", link.Name)
	}
}

func TestParseWS(t *testing.T) {
	raw := "vless://11111111-1111-1111-1111-111111111111@example.com:8443?type=ws&security=tls&sni=example.com&fp=chrome&path=%2Fws&host=example.com&encryption=none"
	link, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if link.Network != "ws" || link.Path != "/ws" || link.Host != "example.com" {
		t.Fatalf("ws: %+v", link)
	}
}

func TestParseIPv6(t *testing.T) {
	raw := "vless://11111111-1111-1111-1111-111111111111@[2001:db8::1]:443?type=tcp&security=none"
	link, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if link.Address != "2001:db8::1" {
		t.Fatalf("ipv6: %s", link.Address)
	}
}

func TestParseRejectsNonVLESS(t *testing.T) {
	if _, err := Parse("vmess://abc"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := Parse(""); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseRealityRequiresPbk(t *testing.T) {
	raw := "vless://11111111-1111-1111-1111-111111111111@example.com:443?security=reality"
	if _, err := Parse(raw); err == nil || !strings.Contains(err.Error(), "pbk") {
		t.Fatalf("expected pbk error, got %v", err)
	}
}

func TestXrayConfigContainsSOCKSAndVLESS(t *testing.T) {
	link, err := Parse("vless://11111111-1111-1111-1111-111111111111@example.com:443?type=tcp&security=tls&sni=example.com&fp=chrome&encryption=none")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := XrayConfig(link, 10808)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{`"protocol": "socks"`, `"listen": "127.0.0.1"`, `"protocol": "vless"`, `"example.com"`} {
		if !strings.Contains(s, want) {
			t.Fatalf("config missing %s:\n%s", want, s)
		}
	}
}
