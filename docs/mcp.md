# AI assistants (MCP)

HomeCloud has a [Model Context Protocol](https://modelcontextprotocol.io) server, so assistants
such as Claude, Cursor and VS Code can look at your cloud, explain what is wrong with it and, when
you allow it, build on it. It is part of the `homecloud` binary; there is nothing else to install.

It works on your HomeCloud only. It never talks to AWS.

## Set it up

With HomeCloud running:

```bash
homecloud mcp setup
```

This creates an IAM user named `mcp` for the assistant, saves its key in `mcp.json` in the data
directory, and prints what to add to your assistant. For Claude Code:

```bash
claude mcp add homecloud -- homecloud mcp
```

For Claude Desktop, Cursor and others, in their MCP settings file:

```json
{
  "mcpServers": {
    "homecloud": { "command": "homecloud", "args": ["mcp"] }
  }
}
```

If the assistant does not find the command, use the full path that `setup` prints.

**With Docker only**, run setup inside the container, and let the assistant start the server through
Docker:

```bash
docker exec homecloud homecloud mcp setup
claude mcp add homecloud -- docker exec -i homecloud homecloud mcp
```

**For a HomeCloud on another machine**, install `homecloud` where the assistant runs, point it at the
server with `homecloud configure` (an administrator's key), then run `homecloud mcp setup` there. Give
each machine its own user: `homecloud mcp setup --user mcp-laptop`.

Then ask something:

- "What is running in my HomeCloud, and is anything unhealthy?"
- "Why does the function `resize` fail? Look at its logs."
- "The user `ci` gets AccessDenied on `s3:PutObject`. What is missing?"
- With changes allowed: "Create a queue, a table and a function that moves messages from one to the other."

## What it may do

It is read-only until you say otherwise. Run `setup` again to change that; flags you leave out are
turned off. Restart the assistant afterwards.

| Command | The assistant may |
| --- | --- |
| `homecloud mcp setup` | read resources, logs, metrics, objects and table items |
| `homecloud mcp setup --allow-writes` | also create and change resources, deploy stacks and run functions |
| `homecloud mcp setup --allow-deletes` | also delete, run commands on instances and run SQL |
| `--allow-secrets`, with any of these | also read secret values, decrypted parameters and new credentials |

The limits hold twice. The MCP server refuses what you did not allow, and the `mcp` user's IAM
policies deny it too, so the key itself has the same limits:

- It has `ReadOnlyAccess`, or `PowerUserAccess` with `--allow-writes`, and an inline policy
  `homecloud-mcp` with the denials.
- It cannot manage users, roles or policies, assume a role, or download a backup, whatever flags you
  give. To create functions that use a role, make the role yourself and give the assistant's user
  `iam:PassRole` on it, for example with a policy of your own: `--policy my-policy`.
- Every call is made as that user, and changes and refused calls are in CloudTrail, with the user
  agent `homecloud-mcp`.

`homecloud mcp remove` deletes the user and its key.

Good to know:

- **What the assistant reads goes to its AI provider.** That includes logs, objects and table items.
  Values that look like passwords or keys are hidden without `--allow-secrets`, by the name of the
  field; a password printed in a log line is not.
- **Text in logs and objects can try to instruct the assistant.** The server tells it to treat them as
  data, but no assistant is immune. Allow changes only on a HomeCloud where a mistake is acceptable.
- **`--allow-writes` lets it run code**: functions, containers and instances on your Docker host.
- **An update can replace a resource.** `--allow-writes` alone denies deletions, so a stack that fails
  to deploy is left as it is instead of being rolled back.

## Tools

| Tool | |
| --- | --- |
| `status` | server health, disk, recent errors, and what the assistant may do |
| `list_resources`, `get_resource` | 29 kinds, from buckets and functions to stacks and VPCs |
| `read_logs` | functions, instances, databases, container tasks and log groups |
| `check_access` | explains an AccessDenied: explicit deny or missing allow, and recent refusals |
| `recent_activity` | CloudTrail: who did what |
| `list_objects`, `read_object`, `query_table` | S3 objects and DynamoDB items |
| `find_api`, `call_api` | everything else: any of about 440 operations of the [HomeCloud API](api.md) |
| `deploy_stack` | CloudFormation: create or update, and wait (needs `--allow-writes`) |
| `deploy_function`, `invoke_function`, `write_object` | need `--allow-writes` |

Results are cut at 40,000 bytes, so that a long listing does not fill the assistant's context.

## Without `setup`

`homecloud mcp` uses the CLI's own credentials when setup has not run. With the root key it stays
read-only. With another user's key in `HOMECLOUD_ACCESS_KEY_ID` and `HOMECLOUD_SECRET_ACCESS_KEY`, it
takes the same `--allow-...` flags, and that user's policies apply.

## OpenAPI

The same description of the API that `find_api` searches is served as OpenAPI 3.1 at
`/api/v1/openapi.json`, without credentials. Import it into Postman, or generate a client:

```bash
curl -s http://127.0.0.1:8080/api/v1/openapi.json -o homecloud-openapi.json
```
