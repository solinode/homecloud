package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/homecloudhq/homecloud/cli/internal/apispec"
	"github.com/homecloudhq/homecloud/cli/internal/client"
)

// fake is a HomeCloud API that records requests and answers from a table.
type fake struct {
	mu      sync.Mutex
	calls   []string
	bodies  []string
	answers map[string]string // "METHOD /path" -> JSON; missing: 404
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	key := r.Method + " " + r.URL.EscapedPath()
	f.mu.Lock()
	f.calls, f.bodies = append(f.calls, key), append(f.bodies, string(b))
	a, ok := f.answers[key]
	f.mu.Unlock()
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"error":{"code":"ResourceNotFound","message":"no such thing"}}`)
		return
	}
	_, _ = io.WriteString(w, a)
}

func connect(t *testing.T, a Access, answers map[string]string) (*sdk.ClientSession, *fake) {
	t.Helper()
	f := &fake{answers: answers}
	ts := httptest.NewServer(f)
	t.Cleanup(ts.Close)
	srv := New(&client.Client{P: client.Profile{Endpoint: ts.URL, AccessKeyID: "AK", SecretAccessKey: "SK"}, HTTP: ts.Client()}, a, "test")
	st, ct := sdk.NewInMemoryTransports()
	if _, err := srv.Connect(t.Context(), st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs, f
}

func call(t *testing.T, cs *sdk.ClientSession, tool string, args map[string]any) (string, bool) {
	t.Helper()
	r, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		return err.Error(), false
	}
	return r.Content[0].(*sdk.TextContent).Text, !r.IsError
}

// Every operation the package names must exist: a renamed route would silently
// lose its classification.
func TestNamedOperationsExist(t *testing.T) {
	ids := []string{"getAuthWhoami", "getSystemStatus", "getEc2InstancesIdConsoleOutput", "getRdsInstancesIdLogs", "getEcsTasksIdLogs", "getLogsGroupsGroupEvents",
		"getCloudtrailEvents", "getS3BucketsBucketObjects", "putCloudformationStacksName", "postCloudformationStacks", "postLambdaFunctions",
		"patchLambdaFunctionsName", "putLambdaFunctionsNameCode", "postLambdaFunctionsNameInvoke", "getSsmParameter", "getSsmParametersByPath", "getSsmParameterHistory"}
	for _, m := range []map[string]bool{readOnly, destructive, secret} {
		for id := range m {
			ids = append(ids, id)
		}
	}
	for id := range blocked {
		ids = append(ids, id)
	}
	for kind, k := range kinds {
		ids = append(ids, k.list, k.get)
		if o := apispec.Find(k.get); o != nil && !slices.ContainsFunc(o.Params, func(p apispec.Param) bool { return p.In == "path" && p.Name == k.param }) {
			t.Errorf("%s: %s has no path parameter %s", kind, k.get, k.param)
		}
	}
	for _, id := range ids {
		if apispec.Find(id) == nil {
			t.Errorf("no operation %s", id)
		}
	}
}

// A POST that sounds like it removes or reveals something must be classified by hand.
func TestSuspiciousOperationsAreClassified(t *testing.T) {
	ok := set("postSnsTopicsNamePublish", "postLambdaLayers", // "Publish..." and names that only look like it
		"postSecrets", "postSecretsNameRestore", "postSecretsNameRotate", "postSecretsNameCancelRotation", "patchSecretsName", "putSecretsNameValue", "putSecretsNamePolicy", "putSecretsNameStages",
		"postIamInstanceProfiles", "patchIamUsersNameAccessKeysKey", "postKmsKeysIdCancelDeletion", "postEc2KeyPairsImport", "postIamRolesNameRevokeSessions")
	for _, o := range apispec.Operations() {
		l := levelOf(o)
		if l.blocked != "" || l.delete || l.secret || ok[o.ID] || o.Method == "GET" {
			continue
		}
		s := strings.ToLower(o.Action + o.Path)
		for _, w := range []string{"delete", "terminate", "purge", "secret", "accesskey", "password", "decrypt", "deregister"} {
			if strings.Contains(s, w) && !strings.Contains(s, "/password") {
				t.Errorf("%s (%s %s) is only %q", o.ID, o.Method, o.Path, l)
			}
		}
	}
}

func TestToolsFollowAccess(t *testing.T) {
	names := func(a Access) (out []string, call *sdk.Tool) {
		cs, _ := connect(t, a, nil)
		r, err := cs.ListTools(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range r.Tools {
			out = append(out, x.Name)
			if x.Name == "call_api" {
				call = x
			}
		}
		return
	}
	ro, c := names(Access{})
	for _, w := range []string{"deploy_stack", "deploy_function", "invoke_function", "write_object"} {
		if slices.Contains(ro, w) {
			t.Errorf("read-only mode offers %s", w)
		}
	}
	if !c.Annotations.ReadOnlyHint {
		t.Error("call_api is not marked read-only in read-only mode")
	}
	rw, c := names(Access{Writes: true, Deletes: true})
	if len(rw) != len(ro)+4 || c.Annotations.ReadOnlyHint || !*c.Annotations.DestructiveHint {
		t.Errorf("write mode: %v, call_api %+v", rw, c.Annotations)
	}
}

func TestRefusalsNeverReachTheServer(t *testing.T) {
	name := map[string]any{"name": "x"}
	for _, c := range []struct {
		a    Access
		op   string
		args map[string]any
		want string
	}{
		{Access{}, "postSqsQueues", nil, "--allow-writes"},
		{Access{Writes: true}, "deleteSqsQueuesName", map[string]any{"path_params": name}, "--allow-deletes"},
		{Access{Writes: true}, "postSqsQueuesNamePurge", map[string]any{"path_params": name}, "--allow-deletes"},
		{Access{Writes: true, Deletes: true}, "getSecretsNameValue", map[string]any{"path_params": name}, "--allow-secrets"},
		{Access{Writes: true, Deletes: true}, "postIamUsersNameAccessKeys", map[string]any{"path_params": name}, "--allow-secrets"},
		{Access{}, "getSsmParameter", map[string]any{"query": map[string]any{"name": "/a", "with_decryption": "true"}}, "--allow-secrets"},
		{Access{true, true, true}, "getSystemBackup", nil, "not available"},
		{Access{true, true, true}, "getEc2InstancesIdTerminal", map[string]any{"path_params": map[string]any{"id": "i-1"}}, "not available"},
		{Access{}, "getSqsQueuesName", map[string]any{"path_params": map[string]any{"name": "../../s3/credentials"}}, "invalid name"},
		{Access{}, "getSqsQueuesName", nil, "path parameter"},
		{Access{}, "nothing", nil, "no operation"},
	} {
		cs, f := connect(t, c.a, nil)
		args := map[string]any{"operation": c.op}
		for k, v := range c.args {
			args[k] = v
		}
		if out, ok := call(t, cs, "call_api", args); ok || !strings.Contains(out, c.want) {
			t.Errorf("%s with %+v: %v %q, want an error with %q", c.op, c.a, ok, out, c.want)
		}
		if len(f.calls) != 0 {
			t.Errorf("%s with %+v reached the server: %v", c.op, c.a, f.calls)
		}
	}
}

func TestCallAPI(t *testing.T) {
	cs, f := connect(t, Access{Writes: true}, map[string]string{
		"GET /api/v1/logs/groups/%2Faws%2Flambda%2Ff%3Fx/streams": `[]`,
		"POST /api/v1/sqs/queues":                                 `{"name":"q"}`,
	})
	if out, ok := call(t, cs, "get_resource", map[string]any{"kind": "log_group", "name": "/aws/lambda/f?x"}); !ok || out != "[]" {
		t.Errorf("a name with slashes: %v %s", ok, out)
	}
	for _, body := range []any{map[string]any{"name": "q"}, `{"name":"q"}`} { // some clients send the body as text
		if out, ok := call(t, cs, "call_api", map[string]any{"operation": "postSqsQueues", "body": body}); !ok {
			t.Error(out)
		}
		if got := f.bodies[len(f.bodies)-1]; got != `{"name":"q"}` {
			t.Errorf("body %q", got)
		}
	}
}

func TestSecretsAreHidden(t *testing.T) {
	answer := map[string]string{"GET /api/v1/lambda/functions": `[{"name":"f","environment":{"DB_PASSWORD":"hunter2","STRIPE_API_KEY":"sk1","DATABASE_URL":"postgres://app:hunter3@db/x","ROLE_SECRET":"arn:aws:x"},"memory_mb":128}]`}
	args := map[string]any{"kind": "functions"}
	cs, _ := connect(t, Access{}, answer)
	out, _ := call(t, cs, "list_resources", args)
	for _, s := range []string{"hunter2", "sk1", "hunter3"} {
		if strings.Contains(out, s) {
			t.Errorf("%s shows in %s", s, out)
		}
	}
	for _, s := range []string{"arn:aws:x", "128", "postgres://app:"} {
		if !strings.Contains(out, s) {
			t.Errorf("%s is missing from %s", s, out)
		}
	}
	cs, _ = connect(t, Access{Secrets: true}, answer)
	if out, _ := call(t, cs, "list_resources", args); !strings.Contains(out, "hunter2") {
		t.Errorf("--allow-secrets still hides values: %s", out)
	}
}

func TestLongResultsAreCut(t *testing.T) {
	big, _ := json.Marshal([]string{strings.Repeat("é", maxText)})
	cs, _ := connect(t, Access{}, map[string]string{"GET /api/v1/sqs/queues": string(big), "GET /api/v1/s3/buckets/b/object": strings.Repeat("é", maxText)})
	for tool, args := range map[string]map[string]any{"list_resources": {"kind": "queue"}, "read_object": {"bucket": "b", "key": "k"}} {
		out, ok := call(t, cs, tool, args)
		if !ok || len(out) > maxText+200 || !strings.Contains(out, "[cut:") || strings.ContainsRune(out, '\uFFFD') {
			t.Errorf("%s: ok %v, %d bytes, ends %q", tool, ok, len(out), out[max(0, len(out)-80):])
		}
	}
}

func TestDeployStackCreatesOrUpdates(t *testing.T) {
	const stack = "/api/v1/cloudformation/stacks/s"
	args := map[string]any{"name": "s", "template": "Resources: {}"}
	cs, f := connect(t, Access{Writes: true}, map[string]string{"GET " + stack: `{"status":"CREATE_COMPLETE","template":"x"}`, "PUT " + stack: `{}`})
	if out, ok := call(t, cs, "deploy_stack", args); !ok || out != `{"status":"CREATE_COMPLETE"}` {
		t.Errorf("%v %s", ok, out)
	}
	if !slices.Contains(f.calls, "PUT "+stack) || !strings.Contains(f.bodies[1], `"disable_rollback":true`) {
		t.Errorf("calls %v, bodies %v: without deletes there is no rollback", f.calls, f.bodies)
	}
	cs, f = connect(t, Access{Writes: true, Deletes: true}, map[string]string{"POST /api/v1/cloudformation/stacks": `{}`})
	call(t, cs, "deploy_stack", args)
	if len(f.calls) < 2 || f.calls[1] != "POST /api/v1/cloudformation/stacks" || !strings.Contains(f.bodies[1], `"disable_rollback":false`) {
		t.Errorf("calls %v, bodies %v", f.calls, f.bodies)
	}
}

func TestFindAPI(t *testing.T) {
	cs, _ := connect(t, Access{}, nil)
	for q, want := range map[string]string{"create queue": "postSqsQueues", "sqs:CreateQueue": "postSqsQueues", "list buckets": "getS3Buckets", "stop instance": "postEc2InstancesIdStop"} {
		out, ok := call(t, cs, "find_api", map[string]any{"query": q})
		var hits []struct {
			Operation string `json:"operation"`
			Allowed   *bool  `json:"allowed"`
		}
		if err := json.Unmarshal([]byte(out), &hits); !ok || err != nil || hits[0].Operation != want {
			t.Errorf("%q: %v, first %+v, want %s", q, err, hits, want)
			continue
		}
		if write := strings.HasPrefix(want, "post"); write != (hits[0].Allowed != nil) {
			t.Errorf("%q: allowed is %v in read-only mode", q, hits[0].Allowed)
		}
	}
}
