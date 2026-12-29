package tests

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/digiconvent/req"
)

func serve(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.URL
}

func requestError(t *testing.T, err error) *req.RequestError {
	t.Helper()
	var found *req.RequestError
	if !errors.As(err, &found) {
		t.Fatalf("expected a *req.RequestError, got %T: %v", err, err)
	}
	return found
}

func TestDo_ReturnsTheBody(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hello")) })
	body, _, err := req.Get(url).Do()
	if err != nil || string(body) != "hello" {
		t.Errorf("expected hello, got %q (%v)", body, err)
	}
}

func TestDo_SendsEveryChainedHeader(t *testing.T) {
	var accept, authorisation string
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		accept, authorisation = r.Header.Get("Accept"), r.Header.Get("Authorization")
	})
	if _, _, err := req.Get(url).Header("Accept", "application/json").Header("Authorization", "Bearer secret").Do(); err != nil {
		t.Fatal(err)
	}
	if accept != "application/json" || authorisation != "Bearer secret" {
		t.Errorf("expected both headers, got accept=%q authorisation=%q", accept, authorisation)
	}
}

func TestDo_WrapsAFailedStatusWithItsBody(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("not here"))
	})
	_, _, err := req.Get(url).Do()
	if found := requestError(t, err); found.Stage != req.StageStatus || found.Url != url {
		t.Errorf("expected the status stage for %s, got %q for %s", url, found.Stage, found.Url)
	}
	var status *req.StatusError
	if !errors.As(err, &status) || status.StatusCode != http.StatusNotFound || string(status.Body) != "not here" {
		t.Errorf("expected a 404 with its body, got %v", err)
	}
}

func TestDo_NamesTheStageThatFailed(t *testing.T) {
	cases := map[string]req.Stage{"://not-a-url": req.StageBuildRequest, "http://127.0.0.1:1": req.StageSendRequest}
	for url, stage := range cases {
		_, _, err := req.Get(url).Do()
		if found := requestError(t, err); found.Stage != stage {
			t.Errorf("%s: expected stage %q, got %q", url, stage, found.Stage)
		}
	}
}

func TestPost_SendsTheMethodAndBody(t *testing.T) {
	var method, body string
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		read, _ := io.ReadAll(r.Body)
		method, body = r.Method, string(read)
	})
	if _, _, err := req.Post(url, strings.NewReader("hello")).Do(); err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPost || body != "hello" {
		t.Errorf("expected POST hello, got %s %q", method, body)
	}
}

func TestPost_MentionsTheMethodAndBodyOfAFailure(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("nope"))
	})
	_, _, err := req.Post(url, strings.NewReader("x")).Do()
	if err == nil || !strings.Contains(err.Error(), "POST") || !strings.Contains(err.Error(), "nope") {
		t.Errorf("expected the error to mention POST and nope, got %v", err)
	}
}

func TestInto_DecodesTheBody(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"name":"frodo"}`)) })
	var got struct {
		Name string `json:"name"`
	}
	if err := req.Get(url).Into(&got); err != nil || got.Name != "frodo" {
		t.Errorf("expected frodo, got %q (%v)", got.Name, err)
	}
}

func TestInto_ReportsAFailedStatus(t *testing.T) {
	url := serve(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotFound) })
	var got struct{}
	if err := req.Get(url).Into(&got); err == nil {
		t.Error("expected an error for a 404")
	}
}

func TestClient_HasATimeout(t *testing.T) {
	if req.Client.Timeout == 0 {
		t.Error("expected the default client to time out")
	}
}
