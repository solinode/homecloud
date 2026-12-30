package mcp

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/homecloudhq/homecloud/cli/internal/apispec"
)

// Access is what the operator lets the assistant do. It is the first of two
// checks: the server authorizes every call against the IAM user's policies too.
type Access struct {
	Writes  bool // create and change resources
	Deletes bool // delete them, and run commands or SQL, which can delete
	Secrets bool // read secret values and get new credentials
}

// level is what an operation needs.
type level struct {
	write, delete, secret bool
	blocked               string // why the operation is never offered
}

// The API's methods say most of it: GET reads, DELETE deletes, the rest write.
// These are the operations whose method does not tell the whole story.
var (
	readOnly = set(
		"postCloudformationValidate", "postCloudwatchMetricsQuery", "postDynamodbTablesNameItemsGet", "postDynamodbTablesNameQuery",
		"postDynamodbTablesNameScan", "postEventsTestPattern", "postIamSimulate", "postKmsVerify", "postKmsVerifyMac",
		"postLogsInsightsQueries", "postRoute53TestDns", "postSfnValidate",
	)
	destructive = set(
		"postDynamodbTablesNameBatchWrite", "postDynamodbTablesNameItemsDelete", "postEc2InstancesIdCommands", "postKmsKeysIdScheduleDeletion",
		"postRdsInstancesIdQuery", "postSqsQueuesNameMessagesDelete", "postSqsQueuesNamePurge",
	)
	secret = set(
		"getS3Credentials", "getSecretsNameValue", "postEc2KeyPairs", "postIamUsersNameAccessKeys", "postKmsDecrypt",
		"postKmsGenerateDataKey", "postSecretsRandomPassword", "postStsAssumeRole",
	)
	blocked = map[string]string{
		"getEc2InstancesIdTerminal": "it opens an interactive terminal; use postEc2InstancesIdCommands to run a command",
		"getSystemBackup":           "a backup contains every secret; run `homecloud backup` yourself",
		"getSnsConfirmSubscription": "it is the link in a subscription message",
		"getSnsUnsubscribe":         "it is the link in a subscription message",
		"postAuthLogin":             "it signs people in to the console",
		"postAuthLogout":            "it signs people out of the console",
		"getS3BucketsBucketObject":  "use the read_object tool",
		"putS3BucketsBucketObject":  "use the write_object tool",
		"getMetrics":                "it is Prometheus text; use the status tool or postCloudwatchMetricsQuery",
	}
)

func set(ids ...string) map[string]bool {
	m := make(map[string]bool, len(ids))
	for _, id := range ids {
		m[id] = true
	}
	return m
}

func levelOf(o *apispec.Operation) level {
	if why := blocked[o.ID]; why != "" {
		return level{blocked: why}
	}
	if !strings.HasPrefix(o.Path, "/api/v1/") {
		return level{blocked: "it is not part of the management API"}
	}
	l := level{secret: secret[o.ID]}
	switch {
	case o.Method == "GET" || readOnly[o.ID]:
	case o.Method == "DELETE" || destructive[o.ID]:
		l.delete = true
	default:
		l.write = true
	}
	return l
}

// refusal says why the operator's settings do not allow l, or "".
func (a Access) refusal(l level) string {
	switch {
	case l.blocked != "":
		return "this operation is not available over MCP: " + l.blocked
	case l.delete && !a.Deletes:
		return "this can delete data, and HomeCloud's MCP server runs without --allow-deletes. Ask the user; only they can turn it on (homecloud mcp setup --allow-deletes)."
	case l.write && !a.Writes:
		return "HomeCloud's MCP server is read-only. Ask the user; only they can allow changes (homecloud mcp setup --allow-writes)."
	case l.secret && !a.Secrets:
		return "this returns secret values, and HomeCloud's MCP server runs without --allow-secrets. Ask the user; only they can turn it on (homecloud mcp setup --allow-secrets)."
	}
	return ""
}

func (l level) String() string {
	var s string
	switch {
	case l.delete:
		s = "delete"
	case l.write:
		s = "write"
	default:
		s = "read"
	}
	if l.secret {
		s += ", secret"
	}
	return s
}

const redacted = "[hidden: homecloud mcp runs without --allow-secrets]"

var secretKey = regexp.MustCompile(`(?i)(password|passwd|passphrase|secret|private_?key|api_?key|credentials?|session_?token|access_token|refresh_token|id_token|auth_?token)$`)

// userinfo matches the password in a connection URL.
var userinfo = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^\s:/@"']*):[^\s/@"']+@`)

// redact hides values that look like secrets, by key and in connection URLs:
// a function's environment often holds a database password.
func redact(v any) any {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if s, ok := x.(string); ok && s != "" && secretKey.MatchString(k) && !strings.HasPrefix(s, "arn:") {
				v[k] = redacted
				continue
			}
			v[k] = redact(x)
		}
	case []any:
		for i := range v {
			v[i] = redact(v[i])
		}
	case string:
		return userinfo.ReplaceAllString(v, "$1:[hidden]@")
	}
	return v
}

// maxText bounds one result, so that a long listing does not fill the model's context.
const maxText = 40_000

func (s *Server) render(v any) string {
	if !s.access.Secrets {
		v = redact(v)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return clip(string(b))
}

func clip(t string) string {
	if len(t) <= maxText {
		return t
	}
	return strings.ToValidUTF8(t[:maxText], "") + "\n[cut: the result has " + itoa(len(t)) + " bytes. Ask for less: a filter, a limit or one resource.]"
}
