package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/homecloudhq/homecloud/cli/internal/client"
	"github.com/homecloudhq/homecloud/cli/internal/mcp"
)

// setup gives the assistant its own user, denies before it grants, keeps a
// working key, and leaves users and keys it did not make alone.
func TestSetupMCP(t *testing.T) {
	t.Setenv("HOMECLOUD_DATA_DIR", t.TempDir())
	var calls []string
	users := map[string]string{} // name -> description
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		calls = append(calls, r.Method+" "+strings.TrimPrefix(r.URL.Path, "/api/v1/iam/users"))
		switch {
		case r.URL.Path == "/api/v1/auth/whoami":
			if r.Header.Get("Authorization") != "Bearer K:S" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			_, _ = io.WriteString(w, `{"user_name":"mcp"}`)
		case strings.HasSuffix(r.URL.Path, "/access-keys"):
			_, _ = io.WriteString(w, `{"access_key_id":"K","secret_access_key":"S"}`)
		case r.Method == "GET":
			u, ok := users[strings.TrimPrefix(r.URL.Path, "/api/v1/iam/users/")]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				u = `{"error":{"code":"NoSuchEntity"}}`
			}
			_, _ = io.WriteString(w, u)
		}
	}))
	defer ts.Close()
	cl := &client.Client{P: client.Profile{Endpoint: ts.URL, AccessKeyID: "ROOT", SecretAccessKey: "R"}, HTTP: ts.Client()}

	if err := setupMCP(cl, "mcp", mcp.Access{}, nil); err != nil {
		t.Fatal(err)
	}
	want := []string{"GET /mcp", "POST ", "PUT /mcp/inline-policies/homecloud-mcp", "POST /mcp/policies", "POST /mcp/access-keys"}
	if !slices.Equal(calls, want) {
		t.Errorf("first setup made %q, want %q", calls, want)
	}
	if st, err := os.Stat(mcpConfigFile()); err != nil || st.Mode().Perm() != 0o600 {
		t.Errorf("mcp.json: %v %v", st, err)
	}

	users["mcp"] = `{"tags":{"homecloud:mcp":"true"},"attached_policies":["ReadOnlyAccess"],"access_keys":[{}]}`
	calls = nil
	if err := setupMCP(cl, "mcp", mcp.Access{Writes: true}, nil); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(calls, "POST /mcp/access-keys") || !slices.Contains(calls, "DELETE /mcp/policies/ReadOnlyAccess") {
		t.Errorf("second setup made %q", calls)
	}
	if c, ok, _ := loadMCPConfig(); !ok || c.AccessKeyID != "K" || !c.Access.Writes {
		t.Errorf("saved %+v", c)
	}

	users["alice"] = `{"tags":{}}`
	for user, text := range map[string]string{"alice": "not created by this command", "other": "mcp remove"} {
		if err := setupMCP(cl, user, mcp.Access{}, nil); err == nil || !strings.Contains(err.Error(), text) {
			t.Errorf("setup --user %s: %v, want %q", user, err, text)
		}
	}
	if err := os.Remove(mcpConfigFile()); err != nil {
		t.Fatal(err)
	}
	if err := setupMCP(cl, "mcp", mcp.Access{}, nil); err == nil || !strings.Contains(err.Error(), "another machine") {
		t.Errorf("a key on another machine: %v", err)
	}
}

func TestMCPPolicyFollowsAccess(t *testing.T) {
	has := func(a mcp.Access, s string) bool {
		b, _ := json.Marshal(mcpPolicyDoc(a))
		return strings.Contains(string(b), s)
	}
	for _, c := range []struct {
		a    mcp.Access
		s    string
		want bool
	}{
		{mcp.Access{}, "*:Delete*", true}, {mcp.Access{Writes: true}, "*:Delete*", true}, {mcp.Access{Writes: true, Deletes: true}, "*:Delete*", false},
		{mcp.Access{}, "secretsmanager:GetSecretValue", true}, {mcp.Access{Secrets: true}, "secretsmanager:GetSecretValue", false},
		{mcp.Access{Writes: true, Deletes: true, Secrets: true}, "sts:AssumeRole", true},
	} {
		if has(c.a, c.s) != c.want {
			t.Errorf("%+v: policy mentions %s: %v, want %v", c.a, c.s, !c.want, c.want)
		}
	}
}
