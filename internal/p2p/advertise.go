package p2p

import (
    "context"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"
)

func discoverPublicIP(ctx context.Context) string {
    urls := []string{"https://api.ipify.org", "https://ifconfig.me/ip", "https://icanhazip.com"}
    client := &http.Client{Timeout: 4 * time.Second}
    for _, u := range urls {
        req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
        resp, err := client.Do(req)
        if err != nil { continue }
        body, _ := io.ReadAll(io.LimitReader(resp.Body, 64))
        resp.Body.Close()
        ip := strings.TrimSpace(string(body))
        if ip != "" && !strings.Contains(ip, " ") && len(ip) <= 45 { return ip }
    }
    return ""
}

func (h *Host) AdvertisedAddrs(ctx context.Context, port int, explicit string) []string {
    if explicit != "" { return []string{explicit} }
    ip := discoverPublicIP(ctx)
    if ip == "" { return nil }
    return []string{
        fmt.Sprintf("/ip4/%s/udp/%d/quic-v1", ip, port),
        fmt.Sprintf("/ip4/%s/tcp/%d", ip, port),
    }
}
