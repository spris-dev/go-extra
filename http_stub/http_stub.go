package httpstub

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.spris.dev/x"
)

type Server struct {
	Server *httptest.Server
	Stubs  []Stub
}

type Stub struct {
	Pattern string
	Options []Option

	ResponseString   *string
	ResponseJson     *any
	ResponseJsonFunc func(*http.Request) any
	ResponseHandler  *http.Handler
}

type StubOptions struct {
	StatusCode *int
	Header     *http.Header
}

func (options *StubOptions) Write(w http.ResponseWriter) {
	if options.Header != nil {
		for key, values := range *options.Header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
	}

	if options.StatusCode != nil {
		w.WriteHeader(*options.StatusCode)
	}
}

type Option func(*StubOptions)

func WithStatusCode(code int) Option {
	return func(options *StubOptions) {
		options.StatusCode = &code
	}
}

func WithHeader(key, value string) Option {
	return func(options *StubOptions) {
		if options.Header == nil {
			options.Header = &http.Header{}
		}

		options.Header.Add(key, value)
	}
}

func New() *Server {
	return &Server{}
}

func (server *Server) StubString(pattern string, response string, options ...Option) *Server {
	stub := Stub{Pattern: pattern,
		Options:        options,
		ResponseString: &response}
	server.Stubs = append(server.Stubs, stub)
	return server
}

func (server *Server) StubJson(pattern string, response any, options ...Option) *Server {
	stub := Stub{Pattern: pattern,
		Options:      options,
		ResponseJson: &response}
	server.Stubs = append(server.Stubs, stub)
	return server
}

func (server *Server) StubJsonFunc(pattern string, response func(*http.Request) any, options ...Option) *Server {
	stub := Stub{Pattern: pattern,
		Options:          options,
		ResponseJsonFunc: response}
	server.Stubs = append(server.Stubs, stub)
	return server
}

func (server *Server) StubHandler(pattern string, handler http.Handler) *Server {
	stub := Stub{Pattern: pattern,
		ResponseHandler: &handler}
	server.Stubs = append(server.Stubs, stub)
	return server
}

func (server *Server) Setup(t testing.TB) (*httptest.Server, *http.Client) {
	mux := http.NewServeMux()

	for _, stub := range server.Stubs {
		options := &StubOptions{}

		for _, option := range stub.Options {
			option(options)
		}

		if stub.ResponseHandler != nil {
			mux.Handle(stub.Pattern, *stub.ResponseHandler)
		} else {
			mux.HandleFunc(stub.Pattern, func(w http.ResponseWriter, r *http.Request) {
				var responseBody string

				if stub.ResponseString != nil {
					responseBody = *stub.ResponseString
				} else {
					w.Header().Add("content-type", "application/json")

					if stub.ResponseJson != nil {
						responseBody = x.Jsonify(stub.ResponseJson)
					} else if stub.ResponseJsonFunc != nil {
						responseBody = x.Jsonify(stub.ResponseJsonFunc(r))
					}
				}

				options.Write(w)
				fmt.Fprintln(w, responseBody)
			})
		}
	}

	testServer := httptest.NewTestServer(t, mux)

	return testServer, testServer.Client()
}
