package httpstub_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	httpstub "go.spris.dev/http_stub"
	"go.spris.dev/tassert"
)

func TestStubString(t *testing.T) {
	const body = "stubbed response"
	const traceID = "test-trace"

	server, client := httpstub.New().
		StubString("GET /text", body,
			httpstub.WithStatusCode(http.StatusCreated),
			httpstub.WithHeader("X-Trace-ID", traceID)).
		Setup(t)

	resp, err := client.Get(server.URL + "/text")
	if err != nil {
		t.Fatalf("GET /text: %v", err)
	}
	defer resp.Body.Close()

	gotBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	tassert.Equal(t, http.StatusCreated, resp.StatusCode)
	tassert.Equal(t, body+"\n", string(gotBody))
	tassert.Equal(t, traceID, resp.Header.Get("X-Trace-ID"))
}

func TestStubJsonAndJsonFunc(t *testing.T) {
	t.Run("static JSON", func(t *testing.T) {
		type responseBody struct {
			Message string `json:"message"`
		}
		server, client := httpstub.New().
			StubJson("GET /json", responseBody{Message: "hello"}).
			Setup(t)

		resp, err := client.Get(server.URL + "/json")
		if err != nil {
			t.Fatalf("GET /json: %v", err)
		}
		defer resp.Body.Close()

		var got responseBody
		if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
			t.Fatalf("decode JSON response: %v", err)
		}
		tassert.Equal(t, "hello", got.Message)
		tassert.True(t, strings.Contains(resp.Header.Get("Content-Type"), "application/json"),
			"Content-Type = %q, want application/json", resp.Header.Get("Content-Type"))
	})

	t.Run("request-dependent JSON", func(t *testing.T) {
		server, client := httpstub.New().
			StubJsonFunc("GET /echo", func(r *http.Request) any {
				return map[string]string{
					"method": r.Method,
					"query":  r.URL.Query().Get("q"),
				}
			}).
			Setup(t)

		resp, err := client.Get(server.URL + "/echo?q=from-request")
		if err != nil {
			t.Fatalf("GET /echo: %v", err)
		}
		defer resp.Body.Close()

		var got map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
			t.Fatalf("decode JSON response: %v", err)
		}
		tassert.Equal(t, http.MethodGet, got["method"])
		tassert.Equal(t, "from-request", got["query"])
	})
}

func TestStubHandler(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, r.URL.Path)
	})
	server, client := httpstub.New().StubHandler("GET /custom", handler).Setup(t)

	resp, err := client.Get(server.URL + "/custom")
	if err != nil {
		t.Fatalf("GET /custom: %v", err)
	}
	defer resp.Body.Close()

	gotBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	tassert.Equal(t, http.StatusAccepted, resp.StatusCode)
	tassert.Equal(t, "/custom", string(gotBody))
}
