package mcp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/homecloudhq/homecloud/cli/internal/client"
)

// kinds are the resources list_resources and get_resource know by name: the
// operations that list them and that describe one, and the latter's parameter.
var kinds = map[string]struct{ list, get, param string }{
	"alarm":              {"getCloudwatchAlarms", "getCloudwatchAlarmsName", "name"},
	"api":                {"getApigatewayApis", "getApigatewayApisId", "id"},
	"auto_scaling_group": {"getAutoscalingGroups", "getAutoscalingGroupsName", "name"},
	"bucket":             {"getS3Buckets", "getS3BucketsBucket", "bucket"},
	"certificate":        {"getAcmCertificates", "getAcmCertificatesId", "id"},
	"container_service":  {"getEcsServices", "getEcsServicesName", "name"},
	"database":           {"getRdsInstances", "getRdsInstancesId", "id"},
	"dns_zone":           {"getRoute53Zones", "getRoute53ZonesId", "id"},
	"event_rule":         {"getEventsRules", "getEventsRulesName", "name"},
	"file_system":        {"getEfsFileSystems", "getEfsFileSystemsId", "id"},
	"function":           {"getLambdaFunctions", "getLambdaFunctionsName", "name"},
	"instance":           {"getEc2Instances", "getEc2InstancesId", "id"},
	"key":                {"getKmsKeys", "getKmsKeysId", "id"},
	"load_balancer":      {"getElbLoadBalancers", "getElbLoadBalancersName", "name"},
	"log_group":          {"getLogsGroups", "getLogsGroupsGroupStreams", "group"},
	"queue":              {"getSqsQueues", "getSqsQueuesName", "name"},
	"repository":         {"getEcrRepositories", "getEcrRepositoriesName", "name"},
	"role":               {"getIamRoles", "getIamRolesName", "name"},
	"secret":             {"getSecrets", "getSecretsName", "name"},
	"security_group":     {"getVpcSecurityGroups", "getVpcSecurityGroupsId", "id"},
	"stack":              {"getCloudformationStacks", "getCloudformationStacksName", "name"},
	"state_machine":      {"getSfnStateMachines", "getSfnStateMachinesName", "name"},
	"table":              {"getDynamodbTables", "getDynamodbTablesName", "name"},
	"target_group":       {"getElbTargetGroups", "getElbTargetGroupsName", "name"},
	"task":               {"getEcsTasks", "getEcsTasksId", "id"},
	"topic":              {"getSnsTopics", "getSnsTopicsName", "name"},
	"user":               {"getIamUsers", "getIamUsersName", "name"},
	"volume":             {"getEc2Volumes", "getEc2VolumesId", "id"},
	"vpc":                {"getVpcVpcs", "getVpcVpcsId", "id"},
}

var kindList = strings.Join(slices.Sorted(maps.Keys(kinds)), ", ")

func ptr[T any](v T) *T { return &v }

// add registers a tool. Results are JSON text; an error becomes a tool error,
// which the model sees and can act on.
func add[In any](s *Server, srv *sdk.Server, name, title, desc string, l level, f func(context.Context, In) (any, error)) {
	t := &sdk.Tool{Name: name, Title: title, Description: desc, Annotations: &sdk.ToolAnnotations{Title: title,
		ReadOnlyHint: !l.write && !l.delete, DestructiveHint: ptr(l.delete), OpenWorldHint: ptr(false)}}
	sdk.AddTool(srv, t, func(ctx context.Context, _ *sdk.CallToolRequest, in In) (*sdk.CallToolResult, any, error) {
		v, err := f(ctx, in)
		if err != nil {
			return nil, nil, err
		}
		text, ok := v.(string)
		if !ok {
			text = s.render(v)
		}
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: text}}}, nil, nil
	})
}

func (s *Server) tools(srv *sdk.Server) {
	read, write := level{}, level{write: true}
	add(s, srv, "status", "HomeCloud status", "Health of the HomeCloud server, its version, disk and recent errors, plus who these tools are signed in as and what they may do.", read, s.status)
	add(s, srv, "list_resources", "List resources", "List every resource of one kind: "+kindList+".", read, s.list)
	add(s, srv, "get_resource", "Describe a resource", "Describe one resource: its configuration, state and, for a stack, its events and outputs.", read, s.get)
	add(s, srv, "read_logs", "Read logs", "Read the latest logs of a function, instance, database, container task or CloudWatch log group.", read, s.logs)
	add(s, srv, "check_access", "Explain access", "Explain an AccessDenied: whether a user or role may perform actions on a resource (explicit deny, or no matching allow), and its recently denied calls.", read, s.checkAccess)
	add(s, srv, "recent_activity", "Recent activity", "Recent API calls from CloudTrail, newest first: who did what, when, and whether it failed.", read, s.activity)
	add(s, srv, "list_objects", "List objects", "List objects in an S3 bucket.", read, s.objects)
	add(s, srv, "read_object", "Read an object", "Read a text object from an S3 bucket.", read, s.readObject)
	add(s, srv, "query_table", "Read table items", "Read items of a DynamoDB table as plain JSON: by partition key when given, else a scan.", read, s.query)
	add(s, srv, "find_api", "Find an API operation", "Search HomeCloud's management API (about 440 operations over every service). Returns operation names for call_api with their parameters and body schema.", read, s.findAPI)

	call := read
	call.write, call.delete = s.access.Writes || s.access.Deletes, s.access.Deletes
	add(s, srv, "call_api", "Call an API operation", "Call any operation that find_api returned. Allowed now: "+s.mode()+".", call, s.callAPI)

	if !s.access.Writes {
		return
	}
	stack := "Create or update a CloudFormation stack from a template and wait for the result. The best way to create several related resources."
	if !s.access.Deletes {
		stack += " Deleting is not allowed, so a failed deployment is not rolled back: what it created stays."
	}
	add(s, srv, "deploy_stack", "Deploy a stack", stack, level{write: true, delete: s.access.Deletes}, s.deployStack)
	add(s, srv, "deploy_function", "Deploy a function", "Create a Lambda function from source files, or update the one with that name.", write, s.deployFunction)
	add(s, srv, "invoke_function", "Run a function", "Invoke a Lambda function and return its result and logs.", write, s.invoke)
	add(s, srv, "write_object", "Write an object", "Write a text object to an S3 bucket, replacing one with the same key.", write, s.writeObject)
}

type none struct{}

func (s *Server) status(ctx context.Context, _ none) (any, error) {
	who, err := s.do(ctx, "getAuthWhoami", nil, nil, nil)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"signed_in_as": who, "allowed": s.mode(), "endpoint": s.api.P.Endpoint, "aws_endpoint": client.AWSEndpoint(s.api.P.Endpoint)}
	if st, err := s.do(ctx, "getSystemStatus", nil, nil, nil); err != nil {
		out["server_error"] = err.Error()
	} else {
		out["server"] = st
	}
	return out, nil
}

type kindIn struct {
	Kind string `json:"kind" jsonschema:"the kind of resource, singular, e.g. bucket or function"`
}

func (s *Server) list(ctx context.Context, in kindIn) (any, error) {
	k, ok := kinds[strings.TrimSuffix(in.Kind, "s")]
	if !ok {
		return nil, fmt.Errorf("unknown kind %q: use one of %s, or find_api for anything else", in.Kind, kindList)
	}
	return s.do(ctx, k.list, nil, nil, nil)
}

type resourceIn struct {
	Kind string `json:"kind" jsonschema:"the kind of resource, as in list_resources"`
	Name string `json:"name" jsonschema:"its name or ID, as list_resources shows it"`
}

func (s *Server) get(ctx context.Context, in resourceIn) (any, error) {
	k, ok := kinds[strings.TrimSuffix(in.Kind, "s")]
	if !ok {
		return nil, fmt.Errorf("unknown kind %q: use one of %s", in.Kind, kindList)
	}
	return s.do(ctx, k.get, map[string]string{k.param: in.Name}, nil, nil)
}

type logsIn struct {
	Source  string `json:"source" jsonschema:"function, instance, database, task or log_group"`
	Name    string `json:"name" jsonschema:"the function name, the instance, database or task ID, or the log group name"`
	Filter  string `json:"filter,omitempty" jsonschema:"only events that match this CloudWatch filter pattern, e.g. ERROR (functions and log groups)"`
	Minutes int    `json:"minutes,omitempty" jsonschema:"how far back to look (functions and log groups), default 60"`
	Limit   int    `json:"limit,omitempty" jsonschema:"the most lines or events to return, default 200"`
}

func (s *Server) logs(ctx context.Context, in logsIn) (any, error) {
	if in.Limit <= 0 || in.Limit > 2000 {
		in.Limit = 200
	}
	if in.Minutes <= 0 {
		in.Minutes = 60
	}
	tail := url.Values{"tail": {itoa(in.Limit)}}
	id := map[string]string{"id": in.Name}
	switch in.Source {
	case "instance":
		return s.do(ctx, "getEc2InstancesIdConsoleOutput", id, tail, nil)
	case "database":
		return s.do(ctx, "getRdsInstancesIdLogs", id, tail, nil)
	case "task":
		return s.do(ctx, "getEcsTasksIdLogs", id, tail, nil)
	case "function":
		in.Name = "/aws/lambda/" + strings.TrimPrefix(in.Name, "/aws/lambda/")
	case "log_group":
	default:
		return nil, errors.New("source must be function, instance, database, task or log_group")
	}
	q := url.Values{"limit": {itoa(in.Limit)}, "start": {time.Now().Add(-time.Duration(in.Minutes) * time.Minute).UTC().Format(time.RFC3339)}}
	if in.Filter != "" {
		q.Set("filter", in.Filter)
	}
	v, err := s.do(ctx, "getLogsGroupsGroupEvents", map[string]string{"group": in.Name}, q, nil)
	if err != nil && notFound(err) && in.Source == "function" {
		return map[string]any{"events": []any{}, "note": "no log group yet: the function has not run, or its name is wrong"}, nil
	}
	return v, err
}

type accessIn struct {
	Principal string   `json:"principal,omitempty" jsonschema:"a user name, or the ARN of a user or role; default: the user of these tools"`
	Actions   []string `json:"actions" jsonschema:"IAM actions, e.g. s3:PutObject"`
	Resource  string   `json:"resource,omitempty" jsonschema:"the resource ARN, e.g. arn:aws:s3:::reports/a.csv; default *"`
}

func (s *Server) checkAccess(ctx context.Context, in accessIn) (any, error) {
	if in.Principal == "" {
		who, err := s.do(ctx, "getAuthWhoami", nil, nil, nil)
		if err != nil {
			return nil, err
		}
		m, _ := who.(map[string]any)
		in.Principal, _ = m["arn"].(string)
	}
	dec, err := s.do(ctx, "postIamSimulate", nil, nil, map[string]any{"source_arn": in.Principal, "actions": in.Actions, "resource": in.Resource})
	if err != nil {
		return nil, err
	}
	out := map[string]any{"principal": in.Principal, "decisions": dec,
		"note": "Decisions come from the principal's identity policies and permissions boundary. A bucket, queue, topic or key policy can also allow or deny."}
	name := in.Principal[strings.LastIndex(in.Principal, "/")+1:]
	if ev, err := s.do(ctx, "getCloudtrailEvents", nil, url.Values{"user": {name}, "errors": {"true"}, "limit": {"10"}}, nil); err == nil {
		out["recent_failed_calls"] = ev
	}
	return out, nil
}

type activityIn struct {
	User       string `json:"user,omitempty" jsonschema:"only calls by this user or role session"`
	Action     string `json:"action,omitempty" jsonschema:"only this IAM action, e.g. s3:CreateBucket"`
	Search     string `json:"search,omitempty" jsonschema:"only events that contain this text"`
	FailedOnly bool   `json:"failed_only,omitempty" jsonschema:"only calls that failed"`
	Limit      int    `json:"limit,omitempty" jsonschema:"default 50"`
}

func (s *Server) activity(ctx context.Context, in activityIn) (any, error) {
	if in.Limit <= 0 || in.Limit > 500 {
		in.Limit = 50
	}
	q := url.Values{"limit": {itoa(in.Limit)}}
	for k, v := range map[string]string{"user": in.User, "action": in.Action, "q": in.Search} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if in.FailedOnly {
		q.Set("errors", "true")
	}
	return s.do(ctx, "getCloudtrailEvents", nil, q, nil)
}

type objectsIn struct {
	Bucket     string `json:"bucket"`
	Prefix     string `json:"prefix,omitempty" jsonschema:"only keys that start with this, e.g. logs/"`
	Recursive  bool   `json:"recursive,omitempty" jsonschema:"list everything below the prefix instead of one level"`
	StartAfter string `json:"start_after,omitempty" jsonschema:"continue after this key"`
	Limit      int    `json:"limit,omitempty" jsonschema:"default 200"`
}

func (s *Server) objects(ctx context.Context, in objectsIn) (any, error) {
	if in.Limit <= 0 || in.Limit > 1000 {
		in.Limit = 200
	}
	q := url.Values{"limit": {itoa(in.Limit)}, "prefix": {in.Prefix}, "start_after": {in.StartAfter}}
	if in.Recursive {
		q.Set("recursive", "true")
	}
	return s.do(ctx, "getS3BucketsBucketObjects", map[string]string{"bucket": in.Bucket}, q, nil)
}

type objectIn struct {
	Bucket string `json:"bucket"`
	Key    string `json:"key"`
}

func (s *Server) readObject(ctx context.Context, in objectIn) (any, error) {
	resp, err := s.send(ctx, "getS3BucketsBucketObject", map[string]string{"bucket": in.Bucket}, url.Values{"key": {in.Key}}, nil, true)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxText+utf8.UTFMax))
	if err != nil {
		return nil, err
	}
	cut := len(b) > maxText
	if cut {
		for b = b[:maxText]; len(b) > 0 && !utf8.RuneStart(b[len(b)-1]); { // do not end inside a character
			b = b[:len(b)-1]
		}
		if r, _ := utf8.DecodeLastRune(b); r == utf8.RuneError {
			b = b[:len(b)-1]
		}
	}
	if !utf8.Valid(b) || strings.ContainsRune(string(b), 0) {
		return fmt.Sprintf("%s is not text (%s, %d bytes)", in.Key, resp.Header.Get("Content-Type"), resp.ContentLength), nil
	}
	t := string(b)
	if cut {
		t += fmt.Sprintf("\n[cut: these are the first %d bytes]", len(b))
	}
	return t, nil
}

type queryIn struct {
	Table     string `json:"table"`
	Partition any    `json:"partition_value,omitempty" jsonschema:"the partition key's value; leave out to scan"`
	Index     string `json:"index,omitempty" jsonschema:"query this secondary index"`
	Limit     int    `json:"limit,omitempty" jsonschema:"default 50"`
}

func (s *Server) query(ctx context.Context, in queryIn) (any, error) {
	if in.Limit <= 0 || in.Limit > 1000 {
		in.Limit = 50
	}
	body, id := map[string]any{"limit": in.Limit}, "postDynamodbTablesNameScan"
	if in.Index != "" {
		body["index"] = in.Index
	}
	if in.Partition != nil {
		body["partition_value"], id = in.Partition, "postDynamodbTablesNameQuery"
	}
	return s.do(ctx, id, map[string]string{"name": in.Table}, nil, body)
}

type findIn struct {
	Query   string `json:"query" jsonschema:"what to do, e.g. create queue, or an IAM action such as sqs:CreateQueue"`
	Service string `json:"service,omitempty" jsonschema:"only this service, e.g. s3, lambda, ec2, iam"`
}

func (s *Server) findAPI(_ context.Context, in findIn) (any, error) {
	hits := s.find(in.Query, in.Service, 15)
	if len(hits) == 0 {
		return nil, errors.New("nothing matches; try fewer or other words, such as an IAM action (sqs:CreateQueue)")
	}
	return hits, nil
}

type callIn struct {
	Operation  string            `json:"operation" jsonschema:"the operation name find_api returned, e.g. postSqsQueues"`
	PathParams map[string]string `json:"path_params,omitempty" jsonschema:"a value for each of the operation's path_params"`
	Query      map[string]string `json:"query,omitempty" jsonschema:"query parameters"`
	Body       any               `json:"body,omitempty" jsonschema:"the JSON request body, following body_schema"`
}

func (s *Server) callAPI(ctx context.Context, in callIn) (any, error) {
	q := url.Values{}
	for k, v := range in.Query {
		q.Set(k, v)
	}
	if t, ok := in.Body.(string); ok && strings.HasPrefix(strings.TrimSpace(t), "{") {
		return s.do(ctx, in.Operation, in.PathParams, q, strings.NewReader(t)) // some clients send objects as text
	}
	return s.do(ctx, in.Operation, in.PathParams, q, in.Body)
}

type stackIn struct {
	Name       string         `json:"name" jsonschema:"the stack name"`
	Template   string         `json:"template" jsonschema:"the CloudFormation template, YAML or JSON"`
	Parameters map[string]any `json:"parameters,omitempty" jsonschema:"template parameter values"`
}

func (s *Server) deployStack(ctx context.Context, in stackIn) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	name := map[string]string{"name": in.Name}
	body := map[string]any{"name": in.Name, "template": in.Template, "parameters": in.Parameters, "disable_rollback": !s.access.Deletes}
	var err error
	switch _, gerr := s.do(ctx, "getCloudformationStacksName", name, nil, nil); {
	case gerr == nil:
		_, err = s.do(ctx, "putCloudformationStacksName", name, nil, body)
	case notFound(gerr):
		_, err = s.do(ctx, "postCloudformationStacks", nil, nil, body)
	default:
		err = gerr
	}
	if err != nil {
		return nil, err
	}
	m, err := s.waitStack(ctx, in.Name)
	if err != nil {
		return nil, err
	}
	delete(m, "template") // the caller just wrote it
	return m, nil
}

type functionIn struct {
	Name        string            `json:"name"`
	Runtime     string            `json:"runtime,omitempty" jsonschema:"e.g. python3.13 or nodejs22.x; required for a new function"`
	Handler     string            `json:"handler,omitempty" jsonschema:"file.function, e.g. app.handler; required for a new function"`
	Files       map[string]string `json:"files" jsonschema:"source files by path, e.g. {\"app.py\": \"def handler(event, context): ...\"}"`
	Environment map[string]string `json:"environment,omitempty" jsonschema:"environment variables; replaces all of an existing function's"`
	Role        string            `json:"role,omitempty" jsonschema:"ARN of the execution role, needed when the function calls other services"`
	Timeout     int               `json:"timeout_seconds,omitempty"`
	Memory      int               `json:"memory_mb,omitempty"`
}

func (s *Server) deployFunction(ctx context.Context, in functionIn) (any, error) {
	cfg := map[string]any{}
	for k, v := range map[string]string{"runtime": in.Runtime, "handler": in.Handler, "role": in.Role} {
		if v != "" {
			cfg[k] = v
		}
	}
	for k, v := range map[string]int{"timeout_seconds": in.Timeout, "memory_mb": in.Memory} {
		if v > 0 {
			cfg[k] = v
		}
	}
	if in.Environment != nil {
		cfg["environment"] = in.Environment
	}
	name := map[string]string{"name": in.Name}
	_, err := s.do(ctx, "getLambdaFunctionsName", name, nil, nil)
	if notFound(err) {
		cfg["name"], cfg["code"] = in.Name, map[string]any{"files": in.Files}
		return s.do(ctx, "postLambdaFunctions", nil, nil, cfg)
	}
	if err != nil {
		return nil, err
	}
	if len(cfg) > 0 {
		if _, err := s.do(ctx, "patchLambdaFunctionsName", name, nil, cfg); err != nil {
			return nil, err
		}
	}
	return s.do(ctx, "putLambdaFunctionsNameCode", name, nil, map[string]any{"files": in.Files})
}

type invokeIn struct {
	Name  string `json:"name"`
	Event any    `json:"event,omitempty" jsonschema:"the event passed to the handler, any JSON"`
}

func (s *Server) invoke(ctx context.Context, in invokeIn) (any, error) {
	if in.Event == nil {
		in.Event = map[string]any{}
	}
	return s.do(ctx, "postLambdaFunctionsNameInvoke", map[string]string{"name": in.Name}, nil, in.Event)
}

type writeIn struct {
	Bucket  string `json:"bucket"`
	Key     string `json:"key"`
	Content string `json:"content" jsonschema:"the text to store"`
}

func (s *Server) writeObject(ctx context.Context, in writeIn) (any, error) {
	resp, err := s.send(ctx, "putS3BucketsBucketObject", map[string]string{"bucket": in.Bucket}, url.Values{"key": {in.Key}}, strings.NewReader(in.Content), true)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return map[string]any{"bucket": in.Bucket, "key": in.Key, "bytes": len(in.Content)}, nil
}
