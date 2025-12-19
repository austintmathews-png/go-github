// Copyright 2013 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scrape

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

// set up a test HTTP server along with a scrape.Client that is configured to
// talk to that test server. Tests should register handlers on the mux which
// provide mock responses for the GitHub pages being tested.
func setup(t *testing.T) (client *Client, mux *http.ServeMux) {
	t.Helper()
	mux = http.NewServeMux()
	server := httptest.NewServer(mux)

	client = NewClient(nil)
	client.baseURL, _ = url.Parse(server.URL + "/")

	t.Cleanup(server.Close)

	return client, mux
}

func copyTestFile(t *testing.T, w io.Writer, filename string) {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", filename))
	if err != nil {
		t.Fatalf("unable to open test file: %v", err)
	}
	_, err = io.Copy(w, f)
	if err != nil {
		t.Errorf("failure copying test file: %v", err)
	}
	err = f.Close()
	if err != nil {
		t.Errorf("failure closing test file: %v", err)
	}
}

func TestNewClient(t *testing.T) {
	t.Parallel()
	client := NewClient(nil)
	if client == nil {
		t.Fatal("NewClient returned nil")
	}
	if client.Client == nil {
		t.Error("NewClient returned client with nil http.Client")
	}
	if client.baseURL == nil {
		t.Error("NewClient returned client with nil baseURL")
	}
	if got, want := client.baseURL.String(), defaultBaseURL; got != want {
		t.Errorf("NewClient baseURL = %q, want %q", got, want)
	}
}

func TestNewClient_WithTransport(t *testing.T) {
	t.Parallel()
	transport := &http.Transport{}
	client := NewClient(transport)
	if client == nil {
		t.Fatal("NewClient returned nil")
	}
	if client.Client.Transport != transport {
		t.Error("NewClient did not use provided transport")
	}
}

func TestSaveCookies(t *testing.T) {
	t.Parallel()
	client := NewClient(nil)

	cookies := []*http.Cookie{
		{Name: "session", Value: "abc123"},
		{Name: "user", Value: "testuser"},
	}
	client.Client.Jar.SetCookies(client.baseURL, cookies)

	data, err := client.SaveCookies()
	if err != nil {
		t.Fatalf("SaveCookies returned error: %v", err)
	}
	if len(data) == 0 {
		t.Error("SaveCookies returned empty data")
	}
}

func TestLoadCookies(t *testing.T) {
	t.Parallel()
	client1 := NewClient(nil)

	cookies := []*http.Cookie{
		{Name: "session", Value: "abc123"},
	}
	client1.Client.Jar.SetCookies(client1.baseURL, cookies)

	data, err := client1.SaveCookies()
	if err != nil {
		t.Fatalf("SaveCookies returned error: %v", err)
	}

	client2 := NewClient(nil)
	err = client2.LoadCookies(data)
	if err != nil {
		t.Fatalf("LoadCookies returned error: %v", err)
	}

	loadedCookies := client2.Client.Jar.Cookies(client2.baseURL)
	found := false
	for _, c := range loadedCookies {
		if c.Name == "session" && c.Value == "abc123" {
			found = true
			break
		}
	}
	if !found {
		t.Error("LoadCookies did not restore cookies correctly")
	}
}

func TestLoadCookies_InvalidData(t *testing.T) {
	t.Parallel()
	client := NewClient(nil)

	err := client.LoadCookies([]byte("invalid gob data"))
	if err == nil {
		t.Error("LoadCookies should return error for invalid data")
	}
}

func TestClient_get(t *testing.T) {
	t.Parallel()
	client, mux := setup(t)

	mux.HandleFunc("/test", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<html><body><h1>Test</h1></body></html>`)
	})

	doc, err := client.get("/test")
	if err != nil {
		t.Fatalf("get returned error: %v", err)
	}
	if doc == nil {
		t.Fatal("get returned nil document")
	}

	h1 := doc.Find("h1").Text()
	if h1 != "Test" {
		t.Errorf("get returned document with h1 = %q, want %q", h1, "Test")
	}
}

func TestClient_get_NotFound(t *testing.T) {
	t.Parallel()
	client, mux := setup(t)

	mux.HandleFunc("/notfound", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	_, err := client.get("/notfound")
	if err == nil {
		t.Error("get should return error for 404 response")
	}
}

func TestClient_get_InvalidURL(t *testing.T) {
	t.Parallel()
	client := NewClient(nil)
	client.baseURL, _ = url.Parse("http://localhost:99999/")

	_, err := client.get("/test")
	if err == nil {
		t.Error("get should return error for invalid URL")
	}
}
