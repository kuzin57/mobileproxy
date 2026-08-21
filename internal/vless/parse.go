package vless

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// Link is a parsed vless:// share URL.
type Link struct {
	Name       string
	UUID       string
	Address    string
	Port       uint16
	Encryption string
	Flow       string
	Network    string
	Security   string
	SNI        string
	ALPN       []string
	FP         string
	Insecure   bool
	PublicKey  string
	ShortID    string
	SpiderX    string
	PQV        string
	Path       string
	Host       string
	Service    string
	Mode       string
	HeaderType string
	Extra      string
}

// Parse decodes a vless:// share link used by Xray/v2rayN clients.
func Parse(raw string) (*Link, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.Trim(raw, `"'`)
	if raw == "" {
		return nil, fmt.Errorf("пустая ссылка")
	}
	if !strings.HasPrefix(strings.ToLower(raw), "vless://") {
		return nil, fmt.Errorf("ожидалась ссылка vless://")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("некорректная ссылка: %w", err)
	}
	if u.User == nil || u.User.Username() == "" {
		return nil, fmt.Errorf("в ссылке нет UUID")
	}
	host := u.Hostname()
	if host == "" {
		return nil, fmt.Errorf("в ссылке нет адреса сервера")
	}
	port := uint16(443)
	if u.Port() != "" {
		p, err := strconv.Atoi(u.Port())
		if err != nil || p < 1 || p > 65535 {
			return nil, fmt.Errorf("некорректный порт: %s", u.Port())
		}
		port = uint16(p)
	}

	q := u.Query()
	link := &Link{
		Name:       strings.TrimSpace(u.Fragment),
		UUID:       u.User.Username(),
		Address:    host,
		Port:       port,
		Encryption: first(q, "none", "encryption"),
		Flow:       first(q, "", "flow"),
		Network:    normalizeNetwork(first(q, "tcp", "type", "net")),
		Security:   normalizeSecurity(first(q, "none", "security", "tls")),
		SNI:        first(q, "", "sni", "peer", "serverName", "servername"),
		ALPN:       splitCSV(first(q, "", "alpn")),
		FP:         first(q, "", "fp", "fingerprint"),
		Insecure:   boolish(first(q, "", "allowInsecure", "allow_insecure", "insecure")),
		PublicKey:  first(q, "", "pbk", "publicKey", "public_key"),
		ShortID:    first(q, "", "sid", "shortId", "short_id"),
		SpiderX:    first(q, "", "spx", "spiderX", "spider_x"),
		PQV:        first(q, "", "pqv"),
		Path:       first(q, "", "path"),
		Host:       first(q, "", "host"),
		Service:    first(q, "", "serviceName", "servicename", "service_name", "authority"),
		Mode:       first(q, "", "mode"),
		HeaderType: first(q, "", "headerType", "header_type"),
		Extra:      first(q, "", "extra"),
	}
	if link.SNI == "" && looksLikeDomain(link.Host) {
		link.SNI = link.Host
	}
	if link.Security == "reality" && link.PublicKey == "" {
		return nil, fmt.Errorf("для reality нужен параметр pbk")
	}
	return link, nil
}

func first(q url.Values, fallback string, keys ...string) string {
	for _, key := range keys {
		if v := strings.TrimSpace(q.Get(key)); v != "" {
			return v
		}
	}
	return fallback
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func boolish(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "y":
		return true
	default:
		return false
	}
}

func normalizeNetwork(s string) string {
	switch strings.ToLower(s) {
	case "", "tcp", "raw":
		return "tcp"
	case "ws", "websocket":
		return "ws"
	case "grpc":
		return "grpc"
	case "httpupgrade":
		return "httpupgrade"
	case "xhttp", "splithttp":
		return "xhttp"
	case "h2", "http":
		return "http"
	case "kcp", "mkcp":
		return "kcp"
	case "quic":
		return "quic"
	default:
		return strings.ToLower(s)
	}
}

func normalizeSecurity(s string) string {
	switch strings.ToLower(s) {
	case "", "none", "0", "false":
		return "none"
	case "tls", "xtls":
		return "tls"
	case "reality":
		return "reality"
	default:
		return strings.ToLower(s)
	}
}

func looksLikeDomain(s string) bool {
	if s == "" || net.ParseIP(s) != nil {
		return false
	}
	return strings.Contains(s, ".")
}
