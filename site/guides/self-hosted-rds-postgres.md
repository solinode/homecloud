---
{
 "title": "Self-hosted RDS: managed Postgres and MySQL · HomeCloud",
 "h1": "Self-hosted RDS: databases on your own server",
 "description": "Create PostgreSQL, MySQL and MariaDB databases on your own server the way RDS does: one command each, with snapshots, metrics and Terraform.",
 "eyebrow": "Databases",
 "group": "run",
 "order": 6,
 "card": "PostgreSQL, MySQL and MariaDB with one command each, snapshots and Terraform.",
 "lead": "RDS is pleasant because a database is one command and you do not think about the server. HomeCloud gives you that on your own machine: the API is RDS, and the engine is the real PostgreSQL, MySQL or MariaDB.",
 "faq": [
  [
   "Can I use psql, DBeaver or my ORM?",
   "Yes. It is an ordinary PostgreSQL, MySQL or MariaDB with an address, a port, a user and a password."
  ],
  [
   "Does it do replicas or automatic failover?",
   "No. Multi-AZ, read replicas and Aurora clusters are not supported, because everything runs on one host."
  ],
  [
   "Is it faster to run Postgres in Docker myself?",
   "For one database, plain Docker is simpler. HomeCloud helps when you have several, want snapshots, metrics, secrets and access rules in one place, or already describe your databases in Terraform."
  ]
 ],
 "updated": "2026-12-26",
 "home": false
}
---
## Create a database

```sh
eval "$(homecloud aws-env)"
aws rds create-db-instance --db-instance-identifier notes --engine postgres \
  --db-instance-class db.t3.micro --allocated-storage 20 --db-name notes \
  --master-username app --master-user-password 'change-me-please' --publicly-accessible
aws rds wait db-instance-available --db-instance-identifier notes
aws rds describe-db-instances --db-instance-identifier notes \
  --query 'DBInstances[0].[DBInstanceStatus,Endpoint.Address,Endpoint.Port]' --output text
```

```text output
available	localhost	32768
```

The first database of each kind takes a little longer, because Docker pulls the engine's image. After that it is ready in seconds. Connect to it with whatever you normally use:

```sh
psql "postgresql://app:change-me-please@localhost:32768/notes"
```

`--publicly-accessible` publishes the port on the host. Leave it out for a database that only your other HomeCloud resources should reach. Security groups then decide which ones may connect, and they are enforced.

## Snapshots and restore

```sh
aws rds create-db-snapshot --db-instance-identifier notes --db-snapshot-identifier before-migration
aws rds restore-db-instance-from-db-snapshot \
  --db-instance-identifier notes-restored --db-snapshot-identifier before-migration
```

A snapshot lives on the same machine as the database, so it protects you from mistakes and not from a dead disk. For that, run `homecloud backup` on a schedule and copy the archive elsewhere.

## The same thing in Terraform

```hcl main.tf
resource "aws_db_instance" "notes" {
  identifier                  = "notes"
  engine                      = "postgres"
  instance_class              = "db.t3.micro"
  allocated_storage           = 20
  db_name                     = "notes"
  username                    = "app"
  manage_master_user_password = true   # generated, and kept in Secrets Manager
  skip_final_snapshot         = true
}
```

The provider setup is in [Run Terraform against a local AWS](/terraform-local-aws/). HomeCloud's nightly suite applies the popular `terraform-aws-modules/rds` module the same way.

## What is different from RDS

- Parameter groups are stored but not applied to the engine.
- Engine upgrades in place are not supported. Create a new instance and move the data.
- The storage size is advisory: the real limit is the disk of your server.
- There are no Multi-AZ deployments, read replicas or Aurora clusters.

For Redis, Valkey and Memcached, `aws elasticache` works in the same way.
