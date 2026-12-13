// SCAVIUM Faucet diagnostic: network-only Turnstile probe, no real credentials.
// Calls the official Cloudflare siteverify endpoint with deliberately invalid
// dummy values. Does not read secrets or create faucet claims.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"time"
)

const endpoint = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

func check(label string, ipv4 bool) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	if ipv4 {
		d := &net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
		transport.DialContext = func(ctx context.Context, _, addr string) (net.Conn, error) {
			return d.DialContext(ctx, "tcp4", addr)
		}
	}
	client := &http.Client{Timeout: 10 * time.Second, Transport: transport}
	data := url.Values{"secret": {"deliberately-invalid-secret"}, "response": {"deliberately-invalid-token"}}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		fmt.Printf("%s request_error=%v\n", label, err)
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	remote := "unknown"
	trace := &httptrace.ClientTrace{GotConn: func(info httptrace.GotConnInfo) { remote = info.Conn.RemoteAddr().String() }}
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), trace))
	start := time.Now()
	resp, err := client.Do(req)
	elapsed := time.Since(start)
	if err != nil {
		var ne net.Error
		timeout := errors.As(err, &ne) && ne.Timeout()
		fmt.Printf("%s transport_error_type=%T timeout=%t duration=%s remote=%s\n", label, err, timeout, elapsed.Round(time.Millisecond), remote)
		return
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 65536))
	fmt.Printf("%s status=%d duration=%s remote=%s (HTTP 400 is expected)\n", label, resp.StatusCode, elapsed.Round(time.Millisecond), remote)
}

func main() { check("default-Go", false); check("IPv4-Go", true) }
