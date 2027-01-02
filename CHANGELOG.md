# Changelog

## Unreleased

## 1.0.1 (2027-01-02)

- **Load balancers recover from a failed start.** Creating a load balancer or adding a listener makes a new container; when Docker refused for a moment (an address, name or port not free yet), the load balancer stayed down for good. HomeCloud now tries again for about a minute, and once more when the server restarts.

## 1.0.0 (2026-12-30)

AI assistants can now use your HomeCloud, the API describes itself, and the version number makes a promise: within 1.x, an upgrade keeps your data, and the documented CLI commands and API routes keep working.

- **AI assistants can use HomeCloud through MCP.** `homecloud mcp setup` gives Claude, Cursor, VS Code and other assistants an IAM user of their own and prints how to connect them. They can list resources, read logs, explain an AccessDenied and call any of the 440 API operations; with `--allow-writes` also deploy stacks and functions. Read-only by default: changes, deletions and secret values each need a flag, and IAM denies them as well ([docs/mcp.md](docs/mcp.md)).
- **The API describes itself as OpenAPI 3.1** at `/api/v1/openapi.json`, with the request body of every operation.
- **`homecloud aws-env` says so when it prints the root key**, which bypasses IAM and so hides every missing permission. The note appears only in a terminal, not in scripts.
- **`homecloud aws-env` also sets `AWS_DEFAULT_REGION`.** boto3 does not read `AWS_REGION`, so scripts without a region of their own failed with `NoRegionError`.

## 0.6.1 (2026-12-26)

Two fixes for rare timing bugs in 0.6.0.

- **Load balancers: a new or changed one no longer shows as failed for a moment.** HomeCloud could rewrite nginx's configuration while nginx was still reading it, so nginx restarted; a CloudFormation update that looked right then was rolled back.
- **Containers started at the same moment no longer race on the Docker API version lookup.** It now happens once, when HomeCloud connects to Docker.

## 0.6.0 (2026-12-26)

Fast VMs on Apple Silicon Macs, verified CDK and Pulumi support, more AWS operations, and a fix for Terraform applies that hung on SQS queues.

- **SQS: concurrent updates of a queue are no longer lost.** Terraform sets a queue's policy and redrive policy with two calls at the same time; one could undo the other, and the apply or destroy then waited 20 minutes and failed.
- **Load balancers: deleting one right after a listener change no longer leaves its container behind.** The container kept the VPC in use, so `terraform destroy` could wait 20 minutes on the VPC and fail.
- **Fast VM instances on Apple Silicon Macs:** with QEMU installed (`brew install qemu`), guests run on the Mac with Hypervisor.framework instead of being emulated inside Docker, and boot about 5 times faster. Networking, security groups, disks and snapshots still go through the VM's container. Chosen automatically; `serve --vm-accel auto|hvf|container|kvm|tcg` forces a backend. QEMU then runs on the host as the HomeCloud user, not in a container ([#132](https://github.com/solinode/homecloud/issues/132) tracks sandboxing it).
- EC2: `DescribeVpcEndpoints` returns an empty list instead of failing; Terraform calls it when a VPC cannot be deleted yet.
- The GitHub Action verifies the release's Sigstore signature, and all four Testcontainers modules hand out a `localhost` endpoint, so S3 Control calls resolve.
- Dependencies updated to clear known vulnerabilities (gRPC, go-jose, compress, go-archive, Docker client, Next.js and others). Building from source and the Go Testcontainers module now need Go 1.26.
- **CDK, Pulumi and SDK examples, verified:** [`examples/cdk/basic`](examples/cdk/basic/README.md) (`cdk bootstrap` with the default template, `cdk deploy`, `cdk diff`, `cdk destroy`; HomeCloud must be served over HTTPS because the bootstrap bucket policy denies plain HTTP), [`examples/pulumi/basic`](examples/pulumi/basic/README.md) (`pulumi up`, `preview`, `refresh`, `destroy` with a local backend) and [`examples/sdk`](examples/sdk) (JavaScript v3, Go v2, Java v2: S3, SQS, DynamoDB, STS), with configuration snippets in [docs/aws-compat.md](docs/aws-compat.md#sdks) (#99, #100, #101).
- IAM: the AWS managed policy `AWSCloudFormationReadOnlyAccess`; policy, group and instance profile names may be up to 128 characters, as in AWS (users and roles stay at 64); the `aws:ResourceAccount` condition key is set (to the server's account) for users and role sessions.
- Lambda: `LoggingConfig` (log group, `Text`/`JSON` format, application and system log levels) over the AWS API and in CloudFormation (`AWS::Lambda::Function` `LoggingConfig`, CDK's `logGroup`); it was ignored and logs always went to `/aws/lambda/<name>`. New runtimes `nodejs24.x`, `python3.14` and `java25`.
- CloudFormation: `DeleteChangeSet` with the name of a change set that does not exist succeeds when the stack exists, as in AWS (`cdk diff` and `cdk deploy` rely on it).
- awsJson responses carry `X-Amz-Crc32`, as DynamoDB's do; the AWS SDK for Go v2 logged a checksum warning on every DynamoDB call without it.
- The `--tls-self-signed` certificate also covers `*.localhost` and `*.<public-host>`, so S3 Control calls (`<account>.localhost`, made by the Terraform and Pulumi AWS providers) verify over HTTPS. Delete `<data-dir>/tls/` to replace a certificate made by an earlier version.
- CloudWatch Logs, CloudWatch metrics and the Lambda environment reaper only see this installation's containers; on a Docker host shared with test runs they listed (and the reaper removed) containers of other accounts.
- IAM: `UpdateAccountPasswordPolicy`, `DeleteAccountPasswordPolicy` and a real `GetAccountPasswordPolicy` (the policy is stored and reported; console passwords are not yet checked against it), and `CreateAccountAlias`/`DeleteAccountAlias` with `ListAccountAliases` returning the alias ([#91](https://github.com/solinode/homecloud/issues/91), [#92](https://github.com/solinode/homecloud/issues/92)).
- KMS: `ListRetirableGrants` lists the grants a principal can retire across all keys ([#93](https://github.com/solinode/homecloud/issues/93)).
- EventBridge: `UpdateEventBus` changes a bus's description, dead-letter queue (checked for `sqs:SendMessage`) or KMS key, the default bus's included ([#94](https://github.com/solinode/homecloud/issues/94)).
- CloudWatch Logs: saved Logs Insights queries (`PutQueryDefinition`, `DescribeQueryDefinitions`, `DeleteQueryDefinition`) validate `maxResults` and are covered by update, pagination and restart tests ([#95](https://github.com/solinode/homecloud/issues/95)).
- DynamoDB: `UpdateContributorInsights` and `ListContributorInsights`; `DescribeContributorInsights` reports the stored setting of a table or GSI. No rules or metrics are produced ([#96](https://github.com/solinode/homecloud/issues/96)).

## 0.5.0 (2026-10-14)

Trust and operations: signed releases, safe upgrades with rollback, backups that restore everything, Prometheus metrics and a status page, and Testcontainers for Java and Node.

- **Signed releases:** the release workflow signs `checksums.txt` with Sigstore keyless signing (cosign, GitHub OIDC; published as `checksums.txt.sigstore.json`), attaches an SPDX SBOM for each binary, and records GitHub build provenance for the archives. The container image is signed with cosign and carries an SPDX SBOM attestation and build provenance. Third-party actions in the release workflow are pinned to commit SHAs. Verification commands are in [SECURITY.md](SECURITY.md#verifying-releases).
- `homecloud upgrade` verifies the release signature against the release workflow's identity before trusting `checksums.txt`, and refuses unsigned releases; releases up to v0.4.1, published before signing, install only with `--allow-unsigned` (with a warning). The install scripts verify the signature when `cosign` is installed and fall back to the checksum with a message otherwise; `install.ps1` now verifies the checksum too.
- **Safer upgrades:** `homecloud upgrade` saves the data directory's state (state, config, credentials, master key, DynamoDB, queue files) to `<data-dir>/upgrade-backups/<version>-<time>/` and keeps the previous binary as `<binary>.previous`; the last 3 backups are kept. `homecloud upgrade --rollback` (server stopped) restores the previous binary and, if the new version already ran on the data, the saved state.
- The data directory records the newest HomeCloud version that used it (`data-version.json`), and `homecloud serve` refuses to start on data written by a newer version, with a message suggesting `homecloud upgrade` or `--rollback` (`--allow-newer-data` overrides). `homecloud backup` leaves upgrade backups out.
- After `homecloud restore` onto a host without the containers, RDS and ElastiCache instances are recreated from their restored data volumes at start (same engine, version, class, endpoint, address, password, groups) instead of showing `failed`; stopped ones stay stopped. Load balancers whose container is gone are re-provisioned, and EC2 container instances come back stopped with their volumes instead of being terminated (which deleted their volumes) (#106).
- Prometheus metrics at `GET /metrics` on the API port: requests by API (native or AWS), service and operation (route patterns and AWS operation names, never IDs), errors by code, latency histograms, in-flight requests, authentication failures, managed containers by service and state, Docker reachability, MinIO/ECR/DNS/IMDS helper state, data directory and volume disk use, background loop last-run age, Lambda environments and cold/warm starts, process metrics and build info. It requires the IAM action `homecloud:GetMetrics` (an access key as a bearer token or HTTP basic auth, so Prometheus can scrape it); `--metrics-addr 127.0.0.1:9464` adds an unauthenticated listener, loopback-only unless `--metrics-addr-insecure`.
- `GET /api/v1/system/status` (IAM action `homecloud:GetSystemStatus`) reports each subsystem's health, versions, uptime, Docker details, disk use and recent errors; the console shows it on a new System status page with a copyable Prometheus scrape config. `GET /api/v1/health` is unchanged.
- [docs/monitoring.md](docs/monitoring.md): scrape configs, a least-privilege Prometheus user, a Grafana dashboard ([docs/grafana/homecloud.json](docs/grafana/homecloud.json)) and alert rules.
- Testcontainers modules for Java (`io.github.solinode:testcontainers-homecloud`, `integrations/testcontainers-java`) and Node.js (`testcontainers-homecloud` on npm, `integrations/testcontainers-node`): start HomeCloud from a JUnit or Node test, get the endpoint, credentials and ready AWS SDK clients or client config, and remove every container HomeCloud started on stop. Release workflows publish them to Maven Central and npm from `testcontainers-java/v*` and `testcontainers-node/v*` tags.

## 0.4.1 (2026-10-11)

A redesigned console, a new website and easier ways to use HomeCloud in CI.

- **Console redesign:** a design system shared with the website (Geist type, the HomeCloud mark, an orange accent, dark and light themes), a new top bar with a service switcher and a ⌘K command palette, a home dashboard (resources by service, recent activity, alarms, quick actions, a connect-the-AWS-CLI snippet) with a short getting-started guide for new accounts, and every service page moved onto shared components: stat tiles and action menus on detail pages, consistent tables, dialogs and wizards, copyable code blocks and terminal panes.
- **Website:** a new homecloud.pages.dev with guides for running Terraform against a local AWS, testing Lambda locally, self-hosting S3, IAM and Lambda, teaching AWS without an AWS account, and an honest comparison with LocalStack; plus robots.txt, a sitemap, a real 404 page and structured data. The demo console uses the redesigned UI.
- **GitHub Action:** now published as [`solinode/setup-homecloud`](https://github.com/solinode/setup-homecloud): `uses: solinode/setup-homecloud@v1`.
- **testcontainers-homecloud** (Python) can be published to PyPI from the repository (Trusted Publishing).
- Test coverage is collected in CI and reported to Codecov.

## 0.4.0 (2026-10-07)

- HomeCloud as a drop-in AWS for tests ([docs/integrations.md](docs/integrations.md)): a GitHub Action (`integrations/github-action`) that installs a checksum-verified release, starts the server and exports `AWS_ENDPOINT_URL` and credentials, and testcontainers modules for Go (`integrations/testcontainers-go`) and Python (`integrations/testcontainers-python`) that run the HomeCloud image and clean up every container it started.
- Official container image `ghcr.io/solinode/homecloud` (linux/amd64 and linux/arm64, published by the release workflow as `:<version>` and `:latest`): `docker run -d --name homecloud -p 127.0.0.1:8080:8080 -v /var/run/docker.sock:/var/run/docker.sock -v homecloud-data:/data ghcr.io/solinode/homecloud`. Running in a container on the Docker host it manages, HomeCloud joins every VPC at a reserved address (the third-to-last of the range, never allocated) so workloads reach the API there through `host.docker.internal`, and reaches MinIO, the registry, DNS and function environments over Docker networks instead of loopback ports. ECS tasks now get `host.docker.internal` too. `homecloud` inside the container calls the local server, and the install script installs the CLI without Docker (with a note) instead of stopping. A new Install test workflow (manual, weekly and on release tags) checks the install script on Ubuntu, Debian and macOS and the image.
- Terraform compatibility suite (`compat/run.sh`, nightly workflow, [docs/compatibility.md](docs/compatibility.md)): 17 scenarios built from popular `terraform-aws-modules` modules (VPC, S3, SQS/SNS, DynamoDB, Lambda, RDS, ECS + ALB, security groups, IAM, KMS, Secrets Manager, SSM, CloudWatch, EventBridge, API Gateway, Route 53, ACM) apply, re-plan clean and destroy on a fresh install with the AWS provider 6.x. Fixes found by it: CloudWatch speaks Smithy RPC v2 CBOR (the protocol of current SDKs) and has composite alarms; EC2 NAT gateways, network ACLs, security group rule tags and `DescribeAddressesAttribute`; Application Auto Scaling (records); CloudWatch Logs query definitions and log delivery records; DynamoDB warm throughput; S3 lifecycle rules with `AbortIncompleteMultipartUpload`; RDS accepts the engine's port for private databases and lower-cases maintenance windows; ACM keeps the transparency logging preference; Cognito reports `birthdate` like AWS; KMS reports rotation off for asymmetric keys.

- KMS supports imported key material (`create-key --origin EXTERNAL`, `get-parameters-for-import`, `import-key-material` with `RSAES_OAEP_SHA_1/256` and `RSA_AES_KEY_WRAP_SHA_1/256`, `ValidTo` expiry, `delete-imported-key-material`; only the same material can be imported again) and multi-Region primary keys (`--multi-region`, `mrk-` ids). `ReplicateKey` and `UpdatePrimaryRegion` return `UnsupportedOperationException` because HomeCloud runs a single region.
- `homecloud configure` accepts `--ca-file` and `--region`, and keeps the region and `ca_file` already in the credentials file when it rewrites it (#79).
- With `--addr 0.0.0.0:8080` (or `[::]`) the credentials file records `127.0.0.1` (or the public URL) as the endpoint instead of `0.0.0.0`; an existing file is repaired at the next start (#79).
- New `--public-url` (config `public_url`): API Gateway endpoints, function URLs, queue URLs, Cognito issuers and website links use it, and function URLs and queue URLs now follow the API's scheme (https with built-in TLS). Unset, links are unchanged (#79).
- New `--trusted-proxies` (CIDR list, default none): behind a trusted proxy, `X-Forwarded-For` (rightmost untrusted entry) and `X-Forwarded-Proto` feed `aws:SourceIp`, `aws:SecureTransport`, the audit trail and the sign-in throttle (#79).
- With built-in TLS, functions, tasks and instances reach the API over a plain-HTTP endpoint bound only to the Docker bridge (loopback on Docker Desktop) instead of `https://host.docker.internal`, whose name no certificate covers (#79).
- MinIO, its console and the DNS server are published on `127.0.0.1` by default, since Docker bypasses ufw; `--s3-bind` and `--dns-bind` expose them. Existing containers are recreated at the next start, and presigned URLs from the console are served through the API under `/_s3/` (#79).
- `--dns-port 53` is supported and documented for real delegation; if the port is taken the server says so and how to free it (#79).
- `homecloud service install` under `sudo` defaults `--data-dir` to the invoking user's home, not root's (#79).
- New `homecloud admin set-root-password` sets the root console password to a value read from the terminal or stdin (never an argument), with the server stopped (#79).
- CloudWatch anomaly detection: `PutAnomalyDetector`, `DescribeAnomalyDetectors`, `DeleteAnomalyDetector`, `ANOMALY_DETECTION_BAND(m, stddevs)` in `GetMetricData` (upper and lower series) and anomaly alarms (`ThresholdMetricId` with `LessThanLowerOrGreaterThanUpperThreshold`, `LessThanLowerThreshold`, `GreaterThanUpperThreshold`; the detector is created automatically). The band is mean +/- k standard deviations of the metric's last 14 days, by hour of week, hour of day or a rolling window depending on how much history exists, and is absent below 10 datapoints or one hour of history; it is not AWS's machine learning model. `FILL(m, LINEAR)` interpolates between neighbouring datapoints.
- Secrets Manager `CreateSecret` with `AddReplicaRegions` and `ReplicateSecretToRegions` now fail with a clear error (HomeCloud serves a single region) instead of being accepted and ignored; the other replication calls (`RemoveRegionsFromReplication`, `StopReplicationToReplica`) are recognised.
- Cognito user pools support `USER_SRP_AUTH` (Amplify, amazon-cognito-identity-js, pycognito), `ForgotPassword`/`ConfirmForgotPassword` and `AdminResetUserPassword`. Existing users need their password set again (or one `USER_PASSWORD_AUTH` sign-in) before SRP works.
- CloudFormation updates behave like AWS: queues, topics, parameters, functions, roles, tables, alarms and other resources change in place, replacements create the new resource before deleting the old one, and a failed update rolls back to the previous template (`UPDATE_ROLLBACK_COMPLETE`, `ContinueUpdateRollback`, `DisableRollback`). A replacement that keeps a custom resource name now fails, as in AWS.

### EC2
- VM instances: `ami-ubuntu-24-04-vm` and `ami-debian-12-vm` boot the official cloud image as a QEMU virtual machine with its own kernel, systemd and cloud-init. The VM runs inside a container attached to the instance's VPC network with its private IP, so DNS, the metadata service, security groups and published ports work as for container instances; passt gives the guest the container's address and forwards inbound ports. Key pairs, user data (scripts and `#cloud-config`), the root block device size, stop/start/reboot, console output and terminate work through the same EC2 API, CLI, console and Terraform.
- Guests use KVM when the Docker host has `/dev/kvm` and are emulated (slower) otherwise; instances report `virtualization: "kvm"` or `"emulated"`. `DescribeImages` and `DescribeInstances` report `Hypervisor: kvm` for VM images and instances. Cloud images are pinned to a release, verified by checksum and downloaded once into a Docker volume; the runner image is built locally on first use.
- VM disks: extra EBS volumes (`BlockDeviceMappings`, `AttachVolume`, `DetachVolume`) are virtio disks in the guest; attaching or detaching reboots the guest because Docker cannot add mounts to a running container. `CreateSnapshot` and `CreateImage` flatten a VM's root disk into a standalone copy, instances launch from such images, and `homecloud backup` archives a VM's root disk as a standalone image. After a restore, a VM instance whose container is gone is recreated from its disk and left stopped.
- VM containers use Docker's default seccomp profile plus `unshare`, `mount`, `umount2` and `pivot_root` (what passt's sandbox needs) instead of an unconfined one; AppArmor is unconfined (`HC_VM_APPARMOR` names a profile instead).
- VM instances have run-command (through qemu-guest-agent, installed by cloud-init), the browser terminal (the guest's serial console; log in with a password set by user data) and CloudWatch `HC/EC2` metrics measured inside the guest (CPU, memory, network, disk, process count), all under the same IAM actions as container instances.
- CI boots a VM with KVM on every change.

## 0.3.0 (2026-09-30)

Every service in the console now speaks the AWS protocols, security groups filter traffic inside a VPC, and there's a demo console on the website.

### AWS compatibility
- The AWS CLI, SDKs and Terraform now also work with API Gateway (HTTP APIs), Route 53, ACM, EFS, ElastiCache, CloudTrail, Cognito user pools and CloudFormation (stacks, change sets, `aws cloudformation deploy`, exports, 60+ resource types).
- `examples/terraform/shop`: a full app (VPC, load balancer with HTTPS, ECS, RDS, S3, DynamoDB, SNS, SQS, Lambda, API Gateway, Route 53) that deploys on a fresh install with the standard AWS provider, re-plans clean and destroys cleanly.

### Security
- Security groups filter traffic between resources inside a VPC, as on AWS: rules from CIDRs or other security groups, stateful replies, the default group allowing its own members. Covers instances, ECS tasks, RDS, ElastiCache, load balancers and Lambda functions in a VPC. Resources in different groups now need a rule between them.
- API Gateway checks the Lambda function's resource policy before invoking it.

### Website
- Try the console without installing anything: https://homecloud.pages.dev/demo/

### Fixed
- Security group rules whose source is another group were rejected when sent by the AWS SDKs and Terraform.
- Lambda event source mappings can be tagged, and Route 53 alias records keep `EvaluateTargetHealth`, so Terraform plans stay clean.
- API Gateway HTTP integrations escape path parameters and reject bodies over 10 MB.

## 0.2.0 (2026-09-30)

More services speak the AWS protocols, security groups and resource policies are enforced more strictly, and the console covers more of EC2, CloudWatch and EventBridge.

### AWS compatibility
- The AWS CLI, SDKs and Terraform now also work with Elastic Load Balancing v2 (load balancers, target groups, listeners, rules), EC2 Auto Scaling and launch templates, ECS, ECR and RDS (instances, snapshots and restores, subnet and parameter groups, master passwords in Secrets Manager).
- Elastic IPs: allocate, associate, disassociate and release, in the AWS API, the native API and the console.

### Security
- Security group changes apply to running instances (authorize/revoke, changing an instance's groups). Docker can't change a running container's ports, so the instance is recreated from its disk with the same ID and IP, and its processes restart.
- SQS queue policies, SNS topic policies and KMS key policies are enforced together with IAM policies; an explicit Deny wins. SNS and EventBridge deliveries are checked against the target's policy with `aws:SourceArn`.
- Condition keys in policies: `aws:SourceIp`, `aws:SecureTransport`, `aws:PrincipalArn`, `aws:username`, S3 keys such as `s3:prefix` and object tags, and more. S3 bucket policies use the same evaluator as IAM.

### Console
- EC2 key pairs (create, import, download), EBS snapshots, internet gateways and route tables, Elastic IPs.
- CloudWatch Logs Insights queries, metric filters and subscription filters, alarm history.
- EventBridge custom event buses and EventBridge Scheduler.

### Fixed
- `homecloud upgrade` and the install scripts download from solinode/homecloud instead of relying on GitHub's redirect from the old repository name.

## 0.1.1 (2026-09-30)

The first release of the rebuilt HomeCloud. It includes everything listed under 0.1.0 below, plus these fixes. (0.1.0 was withdrawn: S3 could not start on new installations.)

### Fixed
- S3 failed to start on new installations: MinIO no longer publishes free images on Docker Hub or quay.io. HomeCloud now uses Chainguard's MinIO build (`cgr.dev/chainguard/minio`), the same server built from source for amd64 and arm64. Existing installations keep their data.
- Data races in the test harness and in Secrets Manager and SNS settings replaced at runtime; a rotation with no Lambda invoker now records an error instead of crashing.

## 0.1.0 (withdrawn)

HomeCloud is rebuilt from a prototype CLI into a self-hosted cloud: one `homecloud` binary runs an authenticated REST API, the web console and around thirty AWS-style services on Docker.

### Services
- **Compute:** EC2 instances (types, AMI catalog, capture-to-image, user data, run-command, browser terminal, live resize), EBS-style volumes, EFS shared file systems, EC2 Auto Scaling groups with target tracking.
- **Containers:** ECS services and tasks with rolling deployments and Secrets Manager injection, ECR private registry.
- **Networking:** VPCs and subnets with real IP allocation and private DNS, security groups, application load balancers with HTTP/HTTPS listeners, routing rules and health checks, Route 53 public and private hosted zones, ACM certificates from a private CA.
- **Storage and databases:** S3 (MinIO) with versioning, lifecycle, presigned URLs and static websites; RDS (PostgreSQL, MySQL, MariaDB), ElastiCache (Redis, Valkey, Memcached) and MongoDB with snapshots, restores, automated backups and a query editor; DynamoDB-style tables.
- **Serverless and integration:** Lambda (Python, Node.js) with function URLs, API Gateway with JWT authorizers, SQS, SNS, EventBridge schedules and patterns, Step Functions.
- **Security and management:** IAM (users, groups, JSON policies, access keys, simulator), Cognito user pools, KMS, Secrets Manager, Parameter Store, CloudWatch metrics/logs/alarms, CloudTrail, CloudFormation-style stacks.

### AWS compatibility
- The API port speaks the AWS protocols (SigV4, awsJson, awsQuery, REST), so the AWS CLI, SDKs and Terraform work against HomeCloud with IAM enforced: STS, IAM, S3, Lambda, DynamoDB, SQS, SNS, Secrets Manager, Parameter Store, KMS, CloudWatch, CloudWatch Logs, EventBridge (and Scheduler) and Step Functions. See docs/aws-compat.md.
- IAM roles with trust policies and temporary credentials; functions receive role credentials.
- ARNs use the `aws` partition and the default region is `us-east-1`; existing installations are migrated at startup (with a backup).
- Lambda runs on AWS's official runtime images: warm environments, Go/Java/Ruby/.NET/custom runtimes, container images, versions, aliases, layers, async invocation with destinations, concurrency limits.

### Tooling
- `homecloud aws-env`, `service install`, `backup`/`restore` and `upgrade`.
- New CLI covering every service (`homecloud <service> ...`), `homecloud serve`, `configure`, `doctor`, and `api` for raw calls.
- Web console with pages for every service, embedded in the binary.
- Cross-compiled releases for Linux, macOS and Windows (amd64/arm64), CI with unit, race and end-to-end tests, arch-aware install scripts.

### Fixed (from 0.0.1)
- The Windows release archive contained a macOS binary.
- S3 commands used credentials that did not match the MinIO container, only the bare `s3` command started MinIO, and it could attach to other projects' MinIO containers.
- Compute state was written to whatever directory the CLI ran in.
