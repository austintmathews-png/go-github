// Copyright 2013 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scrape

import (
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

func Test_NewClient(t *testing.T) {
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
	if got, want := client.baseURL.String(), "https://github.com/"; got != want {
		t.Errorf("NewClient baseURL = %q, want %q", got, want)
	}
}

func Test_SaveAndLoadCookies(t *testing.T) {
	t.Parallel()
	client := NewClient(nil)

	// Set a cookie on the client
	testCookie := &http.Cookie{
		Name:  "test_cookie",
		Value: "test_value",
	}
	client.Client.Jar.SetCookies(client.baseURL, []*http.Cookie{testCookie})

	// Save cookies
	saved, err := client.SaveCookies()
	if err != nil {
		t.Fatalf("SaveCookies returned err: %v", err)
	}
	if len(saved) == 0 {
		t.Error("SaveCookies returned empty bytes")
	}

	// Create a new client and load the cookies
	newClient := NewClient(nil)
	err = newClient.LoadCookies(saved)
	if err != nil {
		t.Fatalf("LoadCookies returned err: %v", err)
	}

	// Verify the cookie was loaded
	cookies := newClient.Client.Jar.Cookies(newClient.baseURL)
	found := false
	for _, c := range cookies {
		if c.Name == "test_cookie" && c.Value == "test_value" {
			found = true
			break
		}
	}
	if !found {
		t.Error("LoadCookies did not restore the saved cookie")
	}
}

func Test_LoadCookies_InvalidData(t *testing.T) {
	t.Parallel()
	client := NewClient(nil)

	err := client.LoadCookies([]byte("invalid gob data"))
	if err == nil {
		t.Error("LoadCookies expected error for invalid data")
	}
}

func Test_get_Error(t *testing.T) {
	t.Parallel()
	client, mux := setup(t)

	mux.HandleFunc("/test", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	_, err := client.get("/test")
	if err == nil {
		t.Error("get expected error for 404 response")
	}
}
