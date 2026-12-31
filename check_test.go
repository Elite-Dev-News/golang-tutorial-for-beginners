package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestParseURLs(t *testing.T) {
	text := "# my sites\nhttps://a.example\n\n  https://b.example  \r\n#x\n"
	got := parseURLs(text)
	want := []string{"https://a.example", "https://b.example"}
	if !slices.Equal(got, want) {
		t.Errorf("parseURLs() = %q, want %q", got, want)
	}
}

func TestReadURLsMissingFile(t *testing.T) {
	_, err := readURLs("no-such-file.txt")
	if err == nil {
		t.Fatal("readURLs() of a missing file returned no error")
	}
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name     string
		handler  http.HandlerFunc
		wantUp   bool
		wantCode int
		wantText string
	}{
		{
			name:     "fast 200",
			handler:  func(w http.ResponseWriter, r *http.Request) {},
			wantUp:   true,
			wantCode: 200,
		},
		{
			name: "server error 500",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantCode: 500,
		},
		{
			name: "slower than the timeout",
			handler: func(w http.ResponseWriter, r *http.Request) {
				time.Sleep(300 * time.Millisecond)
			},
			wantText: "timeout",
		},
	}
	client := &http.Client{Timeout: 100 * time.Millisecond}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(tt.handler)
			defer srv.Close()

			r := check(client, srv.URL)
			if r.Up() != tt.wantUp || r.Code != tt.wantCode {
				t.Errorf("got up=%v code=%d err=%v, want up=%v code=%d",
					r.Up(), r.Code, r.Err, tt.wantUp, tt.wantCode)
			}
			if tt.wantText != "" && reason(r.Err) != tt.wantText {
				t.Errorf("reason = %q, want %q", reason(r.Err), tt.wantText)
			}
		})
	}
}

func TestConnectionRefused(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // nothing listens on this port any more

	r := check(http.DefaultClient, url)
	if r.Up() || reason(r.Err) != "connection refused" {
		t.Errorf("got up=%v err=%v, want connection refused", r.Up(), r.Err)
	}
}

func TestCheckAllKeepsOrder(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(50 * time.Millisecond)
		}))
	defer slow.Close()
	fast := httptest.NewServer(http.NotFoundHandler())
	defer fast.Close()

	urls := []string{slow.URL, fast.URL, slow.URL}
	for _, seq := range []bool{false, true} {
		results := checkAll(http.DefaultClient, urls, seq)
		for i, r := range results {
			if r.URL != urls[i] {
				t.Errorf("seq=%v: results[%d].URL = %s, want %s",
					seq, i, r.URL, urls[i])
			}
		}
	}
}
