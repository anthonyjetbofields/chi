package chi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestURLParamsDecoding(t *testing.T) {
	r := NewRouter()

	r.Get("/users/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := URLParam(r, "name")
		w.Write([]byte(name))
	})

	r.Get("/files/*", func(w http.ResponseWriter, r *http.Request) {
		file := URLParam(r, "*")
		w.Write([]byte(file))
	})

	r.Get("/search/{query}", func(w http.ResponseWriter, r *http.Request) {
		query := URLParam(r, "query")
		w.Write([]byte(query))
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	// 1. Standard Named Parameter Decoding
	res, err := http.Get(ts.URL + "/users/jane%20doe")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if string(body) != "jane doe" {
		t.Errorf("expected 'jane doe', got %q", string(body))
	}

	// 2. Wildcard Parameter Decoding
	res, err = http.Get(ts.URL + "/files/docs%2Fpresentation.pdf")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if string(body) != "docs/presentation.pdf" {
		t.Errorf("expected 'docs/presentation.pdf', got %q", string(body))
	}

	// 3. Invalid Percent Encoding Fallback
	req := &http.Request{
		Method: "GET",
		URL: &url.URL{
			Path: "/search/bad%percent",
		},
		RequestURI: "/search/bad%percent",
	}
	req = req.WithContext(context.Background())
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	
	if rec.Body.String() != "bad%percent" {
		t.Errorf("expected 'bad%%percent', got %q", rec.Body.String())
	}
}
