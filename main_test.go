package main

import (
	cos "github.com/tencentyun/cos-go-sdk-v5"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

type mockTransport struct{ t *testing.T }

func (m mockTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	b, err := io.ReadAll(r.Body)
	if err != nil || string(b) != "hello" || r.Method != "PUT" || r.URL.Path != "/demo/a b.txt" || r.Header.Get("x-cos-forbid-overwrite") != "true" {
		m.t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"X-Cos-Hash-Crc64ecma": {"11177612005948864433"}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
}
func TestPut(t *testing.T) {
	f := t.TempDir() + "/a b.txt"
	if err := os.WriteFile(f, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse("https://example.invalid")
	client := cos.NewClient(&cos.BaseURL{BucketURL: u}, &http.Client{Transport: mockTransport{t}})
	var out strings.Builder
	if err := put(client, f, "demo/a b.txt", &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "  0%") || !strings.Contains(out.String(), "100%  5 B / 5 B") || !strings.HasSuffix(out.String(), "\n") {
		t.Fatalf("progress: %q", out.String())
	}
}
func TestProgress(t *testing.T) {
	var out strings.Builder
	p := progress{out: &out}
	p.ProgressChangedCallback(&cos.ProgressEvent{EventType: cos.ProgressDataEvent, ConsumedBytes: 512, TotalBytes: 1024})
	if !strings.Contains(out.String(), "50%") {
		t.Fatal(out.String())
	}
}
func TestInvalid(t *testing.T) {
	for _, args := range [][]string{nil, {".", "/"}, {"main.go", "../bad"}, {"main.go", ""}} {
		if upload(args) == nil {
			t.Fatal(args)
		}
	}
}
func TestFailedProgress(t *testing.T) {
	var out strings.Builder
	p := progress{out: &out}
	p.ProgressChangedCallback(&cos.ProgressEvent{EventType: cos.ProgressDataEvent, ConsumedBytes: 5, TotalBytes: 5})
	p.finish(false)
	if strings.Contains(out.String(), "100%") || !strings.HasSuffix(out.String(), "\n") {
		t.Fatal(out.String())
	}
}
