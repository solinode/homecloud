---
{
 "title": "A private cloud for a research lab on one server · HomeCloud",
 "h1": "A private cloud for a research lab",
 "description": "Give a research group shared storage, databases and compute on a server in the lab: one user per person, project-level access, and data that stays in house.",
 "eyebrow": "Research labs",
 "group": "run",
 "order": 3,
 "card": "Shared datasets, databases and compute, with access per project and data in house.",
 "lead": "A lab server often becomes a machine where everyone has a shell account and nobody knows whose files are whose. HomeCloud turns that server into a small private cloud, with a user for each person and clear access for each project.",
 "faq": [
  [
   "Does it support GPUs?",
   "No. HomeCloud does not pass GPUs through to its instances or tasks. Keep GPU jobs on the host or on your cluster, and use HomeCloud for storage, databases, metadata and services around them."
  ],
  [
   "Does it replace Slurm or an HPC cluster?",
   "No. It runs on one machine and has no batch scheduler with fair sharing. It fits next to a cluster, as the place for datasets, databases and small services."
  ],
  [
   "Can we use our university login?",
   "Not yet. Users are HomeCloud IAM users with their own password and access keys. There is no LDAP, SAML or SSO sign-in."
  ],
  [
   "Is it suitable for personal or clinical data?",
   "That is a decision for your data protection officer, not for a tool. HomeCloud keeps data on your server, encrypts secrets, supports TLS and logs API calls, but it holds no compliance certification."
  ]
 ],
 "updated": "2026-12-26",
 "home": true
}
---
## Where it fits

- **Shared datasets** in S3 buckets, with versioning, so an overwritten file can be recovered.
- **A database per project**, running as a real PostgreSQL or MySQL, instead of one shared instance.
- **Small services**: a dashboard, an annotation tool, an API for collaborators.
- **Pipelines** that react to a new upload, run on a schedule, or work through a queue.
- **Code that also runs on AWS.** If part of the project moves to AWS later, `boto3` scripts and Terraform keep working with a different endpoint.

Data stays on hardware you control, and there are no usage charges or egress fees.

## Access per project, not per person

Make a group for each project, and let names carry the project. Here, everyone in `genomics` can use buckets and tables that start with `genomics-`, and nothing else:

```json project.json
{
  "Version": "2012-10-17",
  "Statement": [
    { "Effect": "Allow", "Action": "s3:ListAllMyBuckets", "Resource": "*" },
    { "Effect": "Allow", "Action": "s3:*",
      "Resource": ["arn:aws:s3:::genomics-*", "arn:aws:s3:::genomics-*/*"] },
    { "Effect": "Allow", "Action": "dynamodb:*",
      "Resource": "arn:aws:dynamodb:*:*:table/genomics-*" }
  ]
}
```

```sh
eval "$(homecloud aws-env)"
aws iam create-group --group-name genomics
aws iam put-group-policy --group-name genomics --policy-name project --policy-document file://project.json

aws iam create-user --user-name mira
aws iam add-user-to-group --group-name genomics --user-name mira
aws iam create-access-key --user-name mira      # the secret is shown once
```

With Mira's keys, `aws s3 mb s3://genomics-raw` works and `aws s3 mb s3://physics-raw` is refused with `AccessDenied`. When Mira changes projects, you change the group. When someone leaves, you delete one user.

## Protect the raw data

Turn on versioning for anything you cannot regenerate:

```sh
aws s3 mb s3://genomics-raw
aws s3api put-bucket-versioning --bucket genomics-raw --versioning-configuration Status=Enabled
aws s3api list-object-versions --bucket genomics-raw
```

Overwriting or deleting a file then keeps the earlier version. To load an existing folder, `aws s3 sync ./runs s3://genomics-raw/runs/` copies only what changed. From Python:

```py
import boto3

s3 = boto3.client("s3")          # reads AWS_ENDPOINT_URL and the keys from the environment
s3.download_file("genomics-raw", "runs/2026-12-01.csv", "run.csv")
```

If `boto3` says that you must specify a region, run `export AWS_DEFAULT_REGION=us-east-1`.

## See who did what

Every AWS API call is recorded with the user who made it, and kept for 90 days:

```sh
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=Username,AttributeValue=mira \
  --query 'Events[].[EventTime,EventName]' --output table
```

## Plan around these limits

- **No quotas per user.** One person can fill the disk or use all the memory. Agree on rules, and [set an alert](/docs/monitoring/#8-alert-rules) for disk space.
- **One machine.** Size it for everything that runs at once, and keep a nightly `homecloud backup` on another disk or building.
- **Trusted people only.** Instances are containers by default and share the host's kernel. HomeCloud administrators are, in effect, administrators of the server.
- **It is young**: first released in September 2026. Do not let it hold the only copy of your data.
