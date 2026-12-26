---
{
 "title": "Self-hosted AWS: what you can run on your own server",
 "h1": "Self-hosted AWS on your own server",
 "description": "Can you self-host AWS? Not AWS itself, but you can run its APIs on your own hardware. What maps to what, what is missing, and how it compares.",
 "eyebrow": "Run your own cloud",
 "group": "run",
 "order": 2,
 "card": "What maps to what, what is missing, and how it compares with Proxmox and OpenStack.",
 "lead": "AWS does not sell its software, so nobody can host the real thing. What you can host is a server that answers the same APIs, with real databases, containers and VMs behind them. That is what HomeCloud is.",
 "faq": [
  [
   "Is this made by Amazon?",
   "No. HomeCloud is an independent open-source project under AGPL-3.0, and it is not affiliated with or endorsed by Amazon. It answers the same public APIs, so the tools you know work with it."
  ],
  [
   "Can I move an app from HomeCloud to AWS later?",
   "For the services and operations both support, the code and Terraform stay the same: you change the endpoint and the credentials. Data has to be copied, for example with <code>aws s3 sync</code> or <code>pg_dump</code>. Test on AWS before you rely on it, because the behavior is close but not identical."
  ],
  [
   "Can I run production on it?",
   "It runs on one machine and is a young project, so it has no failover and no long track record. It suits internal tools, labs and side projects that can tolerate downtime. For anything where downtime or data loss is expensive, use a managed cloud or a mature platform."
  ]
 ],
 "updated": "2026-12-26",
 "home": true
}
---
## What maps to what

| AWS service | On your server |
|---|---|
| EC2 | Containers you can shell into, or QEMU virtual machines for Ubuntu 24.04 and Debian 12 |
| S3 | MinIO, with versioning, lifecycle rules, bucket policies and presigned links |
| RDS | Real PostgreSQL, MySQL or MariaDB |
| ElastiCache | Real Redis, Valkey or Memcached |
| Lambda | AWS's own runtime images |
| DynamoDB, SQS, SNS, EventBridge, Step Functions | Built into HomeCloud |
| ECS and ECR | Docker containers and a private registry |
| VPC and security groups | Docker networks and iptables rules |
| Load balancers, Route 53, ACM | nginx, CoreDNS and a private certificate authority |
| IAM, CloudTrail, CloudWatch | Built in, and applied to every service |

The [compatibility reference](/docs/aws-compat/) lists the supported operations for each one.

## What you cannot self-host this way

- **Scale and availability.** AWS spreads your data over several data centers. This is one computer.
- **The long tail.** Kinesis, EKS, Athena, Glue, REST API Gateway, Aurora and many more are not in HomeCloud.
- **Several regions or accounts.** There is one region, `us-east-1`, and one account.
- **Delivery to the outside world.** Cognito and SNS do not send email or SMS. The messages go to the server log.

## Compared with other ways to host things yourself

| | Good at | APIs |
|---|---|---|
| **HomeCloud** | Managed services on one machine: databases, storage, functions, queues and IAM | AWS |
| **Proxmox VE** | Virtual machines and system containers, clusters, live migration | Its own |
| **OpenStack** | A real multi-node private cloud, with a team to run it | Its own |
| **k3s / Kubernetes** | Orchestrating containers across machines | Kubernetes |
| **Coolify, Dokku** | Deploying web apps from a Git repository | Their own |

These are not exclusive. HomeCloud runs well inside a Proxmox VM, for example, and that gives you a clean way to snapshot the whole thing.

Choose HomeCloud when you want the pieces an app needs, when your code or your team already speaks AWS, or when you want to learn AWS on your own hardware.

## Start small

```sh
curl -fsSL https://homecloud.drk1rd.com/scripts/install.sh | sh
homecloud serve
```

```sh in a second terminal
eval "$(homecloud aws-env)"
aws sts get-caller-identity
aws s3 mb s3://hello
```

That is a complete cloud on your laptop. To put the same thing on a server with HTTPS, backups and automatic start, follow [Install on a server](/docs/install-server/).
