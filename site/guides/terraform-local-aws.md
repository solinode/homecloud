---
{
 "title": "Run Terraform against a local AWS · HomeCloud",
 "h1": "Run Terraform against a local AWS",
 "description": "Point the stock hashicorp/aws provider at HomeCloud: the endpoints block, s3_use_path_style, a full example stack, and 17/17 terraform-aws-modules passing.",
 "eyebrow": "Guide · Terraform",
 "lead": "HomeCloud speaks the AWS APIs, so the stock <code>hashicorp/aws</code> provider works against it unchanged. You point the provider at a local endpoint, turn on path-style S3, and <code>terraform apply</code> creates real containers, databases and load balancers on your machine.",
 "card": "The provider block, path-style S3, a full example stack and the modules that pass.",
 "group": "build",
 "order": 20,
 "home": true,
 "html": true,
 "updated": "2026-12-26",
 "try": "Install HomeCloud, start it, then run the shop example or your own configuration."
}
---
<p>Most "local AWS" setups for Terraform are about testing configuration without a bill or a sandbox account. The catch with emulators is that a successful <code>apply</code> often means only that the API accepted the call. With HomeCloud, an <code>aws_db_instance</code> is a PostgreSQL container you can connect to, an <code>aws_lambda_function</code> runs on AWS's own runtime image, and an <code>aws_lb</code> is nginx forwarding to your tasks. This guide sets up the provider, runs a complete example stack, and explains what the nightly module tests cover.</p>

<h2 id="start">1. Start HomeCloud and export credentials</h2>
<p>You need Docker (Engine on Linux, Docker Desktop or OrbStack on macOS and Windows) and Terraform 1.5+ or OpenTofu.</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="f">curl</span> -fsSL https://homecloud.drk1rd.com/scripts/install.sh | sh
<span class="f">homecloud</span> serve                    <span class="c"># first start prints the root console password once</span>

<span class="c"># in another terminal</span>
<span class="k">eval</span> <span class="s">"$(homecloud aws-env)"</span>        <span class="c"># AWS_ENDPOINT_URL, AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY, AWS_REGION</span>
<span class="f">aws</span> sts get-caller-identity</code></pre>
</div>
<p>The keys belong to the account HomeCloud created on first start. They are real credentials: HomeCloud verifies SigV4 signatures and evaluates IAM policies on every call, so dummy keys such as <code>test</code>/<code>test</code> are rejected.</p>

<h2 id="provider">2. Configure the provider</h2>
<p>There are two ways to point the provider at HomeCloud. The simplest relies on <code>AWS_ENDPOINT_URL</code>, which the provider reads for every service. This is what HomeCloud's own module test suite does:</p>
<div class="code">
  <div class="code-bar"><span class="file">providers.tf</span><span class="tag">endpoint from the environment</span></div>
<pre><code><span class="k">provider</span> <span class="s">"aws"</span> {
  region = <span class="s">"us-east-1"</span>

  <span class="c"># HomeCloud serves buckets by path, so bucket names need not resolve as host names.</span>
  s3_use_path_style = <span class="n">true</span>
}</code></pre>
</div>
<p>If you prefer the configuration to say where it deploys, list the services in an <code>endpoints</code> block. This is the form used by the shop example; delete the block and the same files target AWS:</p>
<div class="code">
  <div class="code-bar"><span class="file">main.tf</span><span class="tag">explicit endpoints</span></div>
<pre><code><span class="k">variable</span> <span class="s">"endpoint"</span> {
  default = <span class="s">"http://localhost:8080"</span>   <span class="c"># a host name, not an IP address</span>
}

<span class="k">provider</span> <span class="s">"aws"</span> {
  region            = <span class="s">"us-east-1"</span>
  s3_use_path_style = <span class="n">true</span>

  <span class="k">endpoints</span> {
    s3     = var.endpoint
    sts    = var.endpoint
    iam    = var.endpoint
    lambda = var.endpoint
    sqs    = var.endpoint
    rds    = var.endpoint
    ec2    = var.endpoint
    <span class="c"># ...one line per service the configuration uses</span>
  }
}</code></pre>
</div>
<p>Three details matter:</p>
<ul>
  <li><strong><code>s3_use_path_style = true</code></strong> is the only HomeCloud-specific setting. Without it the provider puts the bucket name in the host name.</li>
  <li><strong>Use a host name, not an IP address,</strong> in the endpoint: <code>localhost</code> for a local server, which is what <code>homecloud aws-env</code> and the GitHub Action set. Every <code>aws_s3_bucket</code> also calls S3 Control (provider 6.x reads bucket tags that way), which prefixes the host with the account ID: <code>123456789012.localhost</code> resolves, <code>123456789012.127.0.0.1</code> does not.</li>
  <li><strong>No <code>skip_credentials_validation</code>, <code>skip_requesting_account_id</code> or <code>skip_metadata_api_check</code>.</strong> HomeCloud implements STS, so the provider's start-up checks pass as they do on AWS.</li>
</ul>
<p>There is one region, <code>us-east-1</code>, and one account. Configurations that create resources in a second region (Secrets Manager replicas, multi-Region KMS replicas, cross-region RDS replicas) get an AWS-shaped error.</p>

<h2 id="shop">3. Apply a complete stack</h2>
<p>The repository ships a realistic example in <a href="https://github.com/solinode/homecloud/tree/main/examples/terraform/shop"><code>examples/terraform/shop</code></a>: a VPC with public subnets, an application load balancer with HTTP and HTTPS (an ACM certificate validated through Route 53), an ECS Fargate service running nginx, RDS PostgreSQL with the master password managed in Secrets Manager, S3, DynamoDB, SNS to SQS to a Lambda consumer, and an API Gateway HTTP API.</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="k">eval</span> <span class="s">"$(homecloud aws-env)"</span>
<span class="k">export</span> TF_VAR_endpoint=<span class="s">"$AWS_ENDPOINT_URL"</span>   <span class="c"># http://localhost:8080 for a local server</span>

<span class="k">cd</span> examples/terraform/shop
<span class="f">terraform</span> init
<span class="f">terraform</span> apply -auto-approve       <span class="c"># about four minutes, mostly the database and load balancer</span></code></pre>
</div>
<p>Then check that the pieces actually work, not just that they exist:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="f">curl</span> <span class="s">"$(terraform output -raw api_url)"</span>    <span class="c"># {"service": "shop-api", "path": "/hello"}</span>

<span class="f">aws</span> sqs send-message --queue-url <span class="s">"$(terraform output -raw queue_url)"</span> \
  --message-body <span class="s">'{"order":1}'</span>
<span class="f">aws</span> logs tail <span class="s">"$(terraform output -raw consumer_log_group)"</span> --since 5m   <span class="c"># "order received: ..."</span>

<span class="f">docker</span> port hc-elb-shop-alb             <span class="c"># the host port nginx is published on</span>

<span class="f">terraform</span> plan                         <span class="c"># No changes.</span>
<span class="f">terraform</span> destroy -auto-approve         <span class="c"># removes the containers, networks and volumes too</span></code></pre>
</div>
<p>The example's <a href="https://github.com/solinode/homecloud/blob/main/examples/terraform/shop/README.md">README</a> also shows how to connect to the database with the password Terraform never saw, read from Secrets Manager.</p>

<h2 id="modules">What the module tests cover</h2>
<p>The shop stack uses plain resources. Real projects lean on community modules, so HomeCloud runs 17 scenarios built from <a href="https://registry.terraform.io/namespaces/terraform-aws-modules"><code>terraform-aws-modules</code></a> at pinned versions, nightly, with OpenTofu and the stock provider (6.x). Each scenario has to apply, pass a check that the resources really work (an object read back, a message delivered, a function invoked through its alias and its queue, nginx served through the load balancer, a DNS answer, a decrypted ciphertext), re-plan with no changes, and destroy cleanly. The last run passed all 17.</p>
<div class="g-table">
  <table>
    <caption class="sr-only">terraform-aws-modules scenarios that pass on HomeCloud</caption>
    <thead><tr><th scope="col">Area</th><th scope="col">Modules</th></tr></thead>
    <tbody>
      <tr><th scope="row">Network</th><td>vpc, security-group, alb, route53, acm</td></tr>
      <tr><th scope="row">Compute</th><td>lambda (with alias), ecs (Fargate behind an ALB), apigateway-v2</td></tr>
      <tr><th scope="row">Data</th><td>s3-bucket, dynamodb-table, rds (PostgreSQL 16)</td></tr>
      <tr><th scope="row">Messaging</th><td>sqs, sns, eventbridge</td></tr>
      <tr><th scope="row">Security</th><td>iam (policy, role, user, group), kms, secrets-manager, ssm-parameter</td></tr>
      <tr><th scope="row">Observability</th><td>cloudwatch (log groups, metric filters, alarms, composite alarms, saved queries)</td></tr>
    </tbody>
  </table>
</div>
<p>Module versions, per-service scores and how to run the suite yourself (<code>compat/run.sh</code>) are in <a href="/docs/compatibility/">docs/compatibility.md</a>.</p>

<h2 id="limits">What is stored but not enforced</h2>
<p>Some resources apply, re-plan and destroy as on AWS but have no single-host equivalent, so HomeCloud keeps them as records. Plan your tests around these:</p>
<ul>
  <li><strong>NAT gateways:</strong> a VPC with an internet gateway and a default route reaches the internet from every subnet; private subnets do not need the NAT gateway.</li>
  <li><strong>Network ACLs:</strong> stored and reported, never enforced. Security groups are enforced, as iptables rules inside the VPC.</li>
  <li><strong>Application Auto Scaling:</strong> targets and policies are stored; the ECS desired count does not change.</li>
  <li><strong>S3 <code>AbortIncompleteMultipartUpload</code></strong> lifecycle rules are stored; MinIO cannot run them.</li>
</ul>
<p>Coverage beyond these modules is listed per service and per operation in <a href="/docs/aws-compat/">docs/aws-compat.md</a>. CloudFormation works too, including <code>aws_cloudformation_stack</code>, minus nested stacks and custom resources.</p>

<h2 id="ci">In CI</h2>
<p>The same flow runs on a stock GitHub Actions runner. The HomeCloud action downloads a checksum-verified release, starts the server and exports the <code>AWS_*</code> variables; a post step removes every container it started.</p>
<div class="code">
  <div class="code-bar"><span class="file">.github/workflows/terraform.yml</span></div>
<pre><code><span class="k">steps</span>:
  - <span class="k">uses</span>: actions/checkout@v4
  - <span class="k">uses</span>: <span class="f">solinode/setup-homecloud@v1</span>
    <span class="k">with</span>:
      <span class="k">services-wait</span>: s3                  <span class="c"># wait for MinIO too</span>
  - <span class="k">uses</span>: hashicorp/setup-terraform@v3
  - <span class="k">run</span>: |
      terraform init
      terraform apply -auto-approve
      terraform plan -detailed-exitcode   <span class="c"># fails the job if the re-plan shows drift</span>
      terraform destroy -auto-approve</code></pre>
</div>
<p>More options, including testcontainers for Go and Python, are in the <a href="/docs/integrations/">testing and CI guide</a>. If you are moving from another emulator, read <a href="/localstack-alternative/">the LocalStack alternative guide</a>; for Lambda-heavy stacks, <a href="/test-aws-lambda-locally/">testing Lambda locally</a>.</p>

