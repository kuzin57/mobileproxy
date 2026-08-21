package vless

import (
	"encoding/json"
	"fmt"
)

// XrayConfig builds an Xray-core JSON config: SOCKS inbound on localhost
// and a single VLESS outbound from the share link.
func XrayConfig(link *Link, socksPort int) ([]byte, error) {
	if link == nil {
		return nil, fmt.Errorf("ссылка не задана")
	}
	if socksPort < 1 || socksPort > 65535 {
		return nil, fmt.Errorf("некорректный SOCKS-порт: %d", socksPort)
	}

	user := map[string]any{
		"id":         link.UUID,
		"encryption": link.Encryption,
	}
	if link.Flow != "" {
		user["flow"] = link.Flow
	}

	outbound := map[string]any{
		"tag":      "proxy",
		"protocol": "vless",
		"settings": map[string]any{
			"vnext": []any{
				map[string]any{
					"address": link.Address,
					"port":    link.Port,
					"users":   []any{user},
				},
			},
		},
		"streamSettings": streamSettings(link),
	}

	cfg := map[string]any{
		"log": map[string]any{
			"loglevel": "warning",
		},
		"inbounds": []any{
			map[string]any{
				"tag":      "socks-in",
				"listen":   "127.0.0.1",
				"port":     socksPort,
				"protocol": "socks",
				"settings": map[string]any{
					"udp":  true,
					"auth": "noauth",
				},
				"sniffing": map[string]any{
					"enabled":      true,
					"destOverride": []string{"http", "tls", "quic"},
				},
			},
		},
		"outbounds": []any{
			outbound,
			map[string]any{"tag": "direct", "protocol": "freedom"},
			map[string]any{"tag": "block", "protocol": "blackhole"},
		},
	}
	return json.MarshalIndent(cfg, "", "  ")
}

func streamSettings(link *Link) map[string]any {
	ss := map[string]any{
		"network":  link.Network,
		"security": link.Security,
	}
	switch link.Security {
	case "tls":
		tls := map[string]any{}
		if link.SNI != "" {
			tls["serverName"] = link.SNI
		}
		if link.FP != "" {
			tls["fingerprint"] = link.FP
		}
		if len(link.ALPN) > 0 {
			tls["alpn"] = link.ALPN
		}
		if link.Insecure {
			tls["allowInsecure"] = true
		}
		ss["tlsSettings"] = tls
	case "reality":
		reality := map[string]any{
			"publicKey": link.PublicKey,
		}
		if link.SNI != "" {
			reality["serverName"] = link.SNI
		}
		if link.FP != "" {
			reality["fingerprint"] = link.FP
		} else {
			reality["fingerprint"] = "chrome"
		}
		if link.ShortID != "" {
			reality["shortId"] = link.ShortID
		}
		if link.SpiderX != "" {
			reality["spiderX"] = link.SpiderX
		}
		if link.PQV != "" {
			reality["mldsa65Verify"] = link.PQV
		}
		ss["realitySettings"] = reality
	}

	switch link.Network {
	case "ws":
		ws := map[string]any{}
		if link.Path != "" {
			ws["path"] = link.Path
		}
		if link.Host != "" {
			ws["host"] = link.Host
			ws["headers"] = map[string]any{"Host": link.Host}
		}
		ss["wsSettings"] = ws
	case "grpc":
		grpc := map[string]any{}
		if link.Service != "" {
			grpc["serviceName"] = link.Service
		}
		if link.Mode == "multi" {
			grpc["multiMode"] = true
		}
		ss["grpcSettings"] = grpc
	case "httpupgrade":
		hu := map[string]any{}
		if link.Path != "" {
			hu["path"] = link.Path
		}
		if link.Host != "" {
			hu["host"] = link.Host
		}
		ss["httpupgradeSettings"] = hu
	case "xhttp":
		xh := map[string]any{}
		if link.Path != "" {
			xh["path"] = link.Path
		}
		if link.Host != "" {
			xh["host"] = link.Host
		}
		if link.Mode != "" {
			xh["mode"] = link.Mode
		}
		if link.Extra != "" {
			var extra any
			if err := json.Unmarshal([]byte(link.Extra), &extra); err == nil {
				xh["extra"] = extra
			}
		}
		ss["xhttpSettings"] = xh
	case "http":
		http := map[string]any{}
		if link.Path != "" {
			http["path"] = link.Path
		}
		if link.Host != "" {
			http["host"] = []string{link.Host}
		}
		ss["httpSettings"] = http
	case "tcp":
		if link.HeaderType != "" && link.HeaderType != "none" {
			ss["tcpSettings"] = map[string]any{
				"header": map[string]any{"type": link.HeaderType},
			}
		}
	}
	return ss
}
