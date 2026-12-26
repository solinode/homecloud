package runtime

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// The Docker client looks up the server's API version on first use and stores
// it without a lock, so New must do that before the client is shared. Run with
// -race: two services starting containers at once used to race.
func TestConcurrentFirstStarts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/version"):
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"ApiVersion":"1.47"}`))
		case strings.HasSuffix(r.URL.Path, "/start"):
			w.WriteHeader(http.StatusNoContent)
		default:
			w.Write([]byte("OK"))
		}
	}))
	defer srv.Close()
	t.Setenv("DOCKER_HOST", "tcp://"+strings.TrimPrefix(srv.URL, "http://"))
	t.Setenv("DOCKER_TLS_VERIFY", "")
	t.Setenv("DOCKER_API_VERSION", "")

	d, err := New()
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := d.Start("c"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}
