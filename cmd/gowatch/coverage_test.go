package main

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"testing"
)

func TestSmallHelpers(t *testing.T) {
	t.Setenv("GOWATCH_TEST_VALUE", "set")
	if got := env("GOWATCH_TEST_VALUE", "fallback"); got != "set" {
		t.Fatalf("env set=%q", got)
	}
	t.Setenv("GOWATCH_TEST_VALUE", "")
	if got := env("GOWATCH_TEST_VALUE", "fallback"); got != "fallback" {
		t.Fatalf("env fallback=%q", got)
	}
	for _, tc := range []struct{ addr, want string }{{"host:8443", "8443"}, {"malformed", "443"}} {
		if got := port(tc.addr); got != tc.want {
			t.Errorf("port(%q)=%q want %q", tc.addr, got, tc.want)
		}
	}
	for _, tc := range []struct{ path, want string }{{"file.db", "."}, {"dir/file.db", "dir"}, {`C:\\data\\file.db`, `C:\\data\`}} {
		if got := filepathDir(tc.path); got != tc.want {
			t.Errorf("filepathDir(%q)=%q want %q", tc.path, got, tc.want)
		}
	}
}

func TestResolvePolicyAndHTTPInputFailures(t *testing.T) {
	a := &App{resolver: func(_ context.Context, host string) ([]netip.Addr, error) {
		if host == "private.example" {
			return []netip.Addr{netip.MustParseAddr("10.0.0.1")}, nil
		}
		return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
	}}
	if _, err := a.resolve(context.Background(), "public.example"); err != nil {
		t.Fatalf("resolver returned public address: %v", err)
	}
	if _, err := a.authorizeIPs([]netip.Addr{netip.MustParseAddr("10.0.0.1")}); err == nil {
		t.Fatal("private resolver answer accepted by production policy")
	}
	for _, target := range []string{"file:///tmp/x", "https://user:pass@example.com", "://bad"} {
		if _, message, ok := checkHTTPWithResolver(context.Background(), target, a.resolve); ok || message == "" {
			t.Errorf("invalid HTTP target %q returned ok=%v message=%q", target, ok, message)
		}
	}
	_, message, ok := checkHTTPWithResolver(context.Background(), "https://public.example/", func(context.Context, string) ([]netip.Addr, error) {
		return nil, errors.New("controlled DNS failure")
	})
	if ok || message != "request failed" {
		t.Fatalf("DNS failure result=(%q,%v)", message, ok)
	}
}

func TestAuthorizeRejectsUnallowlistedPrivateAddress(t *testing.T) {
	t.Setenv("GOWATCH_ALLOWED_CIDRS", "")
	a := &App{}
	if _, err := a.authorizeIPs([]netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("10.1.2.3")}); err == nil || !strings.Contains(err.Error(), "private destination") {
		t.Fatalf("mixed DNS answer error=%v", err)
	}
}
