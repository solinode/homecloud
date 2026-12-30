---
{
 "title": "Give an AI agent an AWS it can't break · HomeCloud",
 "h1": "Give an AI agent its own AWS",
 "description": "Connect Claude, Cursor or VS Code to a cloud on your own machine over MCP. IAM limits what the agent can do, and no AWS account or bill is at risk.",
 "eyebrow": "Guide · AI agents",
 "group": "build",
 "order": 19,
 "card": "Connect Claude or Cursor over MCP. IAM limits it, and no AWS account is at risk.",
 "lead": "An agent that works on infrastructure needs somewhere to try things. HomeCloud gives it real storage, queues, databases and functions on your machine, behind an IAM user you control.",
 "faq": [
  [
   "Does the agent need an AWS account?",
   "No. It works on your HomeCloud, which never talks to AWS."
  ],
  [
   "Which assistants work?",
   "Any that can start an MCP server over standard input and output, which includes Claude Code, Claude Desktop, Cursor and VS Code."
  ],
  [
   "What does the assistant's provider see?",
   "What the agent reads: logs, objects, table items and resource settings. Fields that look like passwords or keys are hidden unless you allow secrets. A password printed in a log line is not."
  ],
  [
   "Can it delete my things?",
   "Not unless you run setup with <code>--allow-deletes</code>. Without it, both the MCP server and IAM refuse."
  ]
 ],
 "updated": "2026-12-30",
 "home": true
}
---
## Connect it

Install and start HomeCloud (you need Docker):

```sh
curl -fsSL https://homecloud.drk1rd.com/scripts/install.sh | sh
homecloud serve
```

In another terminal, create a user for the assistant and connect it. For Claude Code:

```sh
homecloud mcp setup
claude mcp add homecloud -- homecloud mcp
```

For Claude Desktop, Cursor and others, add this to their MCP settings file. If the command is not found, use the full path that `setup` prints:

```json
{
  "mcpServers": {
    "homecloud": { "command": "homecloud", "args": ["mcp"] }
  }
}
```

## Ask it something

The assistant starts read-only. That is already useful:

- *What is running, and is anything unhealthy?*
- *Why does the function `resize` fail? Look at its logs.*
- *The user `ci` gets AccessDenied on `s3:PutObject`. What is missing?*

The last one uses the policy simulator and the list of recently refused calls, so the answer comes from your policies and not from a guess.

## Let it build

```sh
homecloud mcp setup --allow-writes
```

Restart the assistant, then ask for something with several parts:

> Create a stack with a bucket, a queue and a table. Then write a Python function that saves queue messages to the table, and test it.

It writes a CloudFormation template, deploys it, and reads the result and the logs when something fails. A template that uses supported resource types is ordinary CloudFormation, so you can review it and take it to AWS later.

## Why this is safer than your AWS keys

| | |
| --- | --- |
| **Its own user** | The assistant is the IAM user `mcp`, with its own key. It cannot manage users or policies, or take on a role. |
| **Two checks** | The MCP server refuses what you did not allow, and IAM denies it again for the key itself. |
| **Off by default** | Changes, deletions and secret values each need a flag. |
| **A record** | Changes and refused calls are in CloudTrail, marked `homecloud-mcp`. |
| **No bill** | A loop that creates 200 queues costs you nothing but a cleanup. |

It is still an agent with access to a machine you own. With `--allow-writes` it can run code in containers on your Docker host, and text in a log or an object can try to instruct it. Give it a HomeCloud where a mistake is acceptable.

To disconnect it, run `homecloud mcp remove`. Every tool and flag is in the [reference](/docs/mcp/).
