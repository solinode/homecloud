---
{
 "title": "A LocalStack alternative with real compute · HomeCloud",
 "h1": "A LocalStack alternative with real compute",
 "description": "HomeCloud runs AWS APIs on real containers and VMs, with IAM enforced and a built-in console. How it differs from LocalStack, and where LocalStack wins.",
 "eyebrow": "Guide · Alternatives",
 "lead": "LocalStack is the best-known way to run AWS APIs locally, and for many teams it is the right one. HomeCloud takes a different approach: every API is backed by a real engine running in Docker, IAM is always enforced, and it is built to be left running. Here is what that changes, and when you should not switch.",
 "card": "What changes when the engines behind the API are real, and what to check before you move.",
 "group": "compare",
 "order": 50,
 "home": false,
 "html": true,
 "updated": "2026-12-26",
 "try": "Install HomeCloud next to your current setup and point one test suite at it."
}
---
<p>People look for an alternative to LocalStack for a few recurring reasons: a test passed locally but failed on AWS because the emulated service accepted something the real one would not, a feature they need is only in the paid tier, or they want something persistent that a team or a class can share. HomeCloud is a good fit for some of these and a poor fit for others. This page tries to be precise about which.</p>

<h2 id="different">What HomeCloud does differently</h2>
<h3 id="real">Real engines behind the API</h3>
<p class="note-box"><b>LocalStack archived its open-source repository on 23 March 2026.</b> Development moved to a single image with plans that include a free Hobby plan for non-commercial use. On this page, "Community" means the archived edition and "Pro" the commercial product. To compare more tools, see <a href="/aws-emulators-compared/">AWS emulators compared</a>.</p>
<p>HomeCloud implements the AWS APIs itself and runs the work on the real thing, as containers on your Docker host:</p>
<div class="g-table">
  <table>
    <caption class="sr-only">What runs behind each HomeCloud service</caption>
    <thead><tr><th scope="col">Service</th><th scope="col">What does the work</th></tr></thead>
    <tbody>
      <tr><th scope="row">Lambda</th><td>AWS's official runtime images (<code>public.ecr.aws/lambda/...</code>)</td></tr>
      <tr><th scope="row">RDS</th><td>PostgreSQL, MySQL, MariaDB</td></tr>
      <tr><th scope="row">ElastiCache</th><td>Redis, Valkey, Memcached</td></tr>
      <tr><th scope="row">S3</th><td>MinIO</td></tr>
      <tr><th scope="row">EC2</th><td>Containers you can shell into; two images boot QEMU/KVM virtual machines</td></tr>
      <tr><th scope="row">ELB v2, Route 53, ACM</th><td>nginx, CoreDNS, a private CA</td></tr>
      <tr><th scope="row">Security groups</th><td>iptables rules inside each VPC network</td></tr>
    </tbody>
  </table>
</div>
<p>So an integration test that creates a database can connect to it and run migrations; traffic to an ECS service goes through a load balancer; a security group that forgets a port actually blocks it. DynamoDB, SQS, SNS, EventBridge, Step Functions, IAM, KMS, Secrets Manager and CloudWatch are implemented in HomeCloud itself.</p>

<h3 id="iam">IAM is on by default</h3>
<p>Every request, from the CLI, an SDK, Terraform or the console, is checked against the same policy evaluator: identity and resource policies, conditions, permissions boundaries, <code>iam:PassRole</code>. With LocalStack Community IAM is not enforced, and with Pro enforcement is available but opt-in. If your bug was "the Lambda role was missing a permission", this is the difference that catches it before deploy.</p>

<h3 id="console">A console and a server, not just an endpoint</h3>
<p>The web console is built into the binary and works offline, with CloudWatch metrics and logs for every resource and a CloudTrail record of every API call. State persists on disk by default, and there are commands for users, backups, upgrades, TLS and running as a system service, because HomeCloud is meant to be left running for a team, a homelab or a classroom. LocalStack's web app is hosted and needs an account, and its state is ephemeral by default (Pro adds persistence).</p>

<h3 id="license">No paid tier</h3>
<p>Every feature is in the AGPL-3.0 code. If you run a modified HomeCloud as a service for others, you share your changes; using it for your own tests and infrastructure carries no obligations beyond that.</p>

<h2 id="stay">When LocalStack is the better choice</h2>
<ul>
  <li><strong>Service coverage.</strong> LocalStack Pro covers far more services and operations. If your stack uses Kinesis, EKS, Athena, Glue, OpenSearch, REST API Gateway, WebSocket APIs or AppSync, HomeCloud does not have them.</li>
  <li><strong>Multiple regions or accounts.</strong> HomeCloud serves one region (<code>us-east-1</code>) and one account.</li>
  <li><strong>CI footprint.</strong> One container emulating services in-process starts faster and uses less memory. HomeCloud starts MinIO on first boot and real engines on demand, which takes longer.</li>
  <li><strong>Maturity and ecosystem.</strong> LocalStack has years of production use, wrappers like <code>awslocal</code>, <code>tflocal</code> and <code>cdklocal</code>, extensive docs and commercial support. HomeCloud's first release was in September 2026.</li>
</ul>
<p>And for fast, isolated unit tests in Python, <a href="https://github.com/getmoto/moto">moto</a>'s in-process mocks are simpler than either.</p>

<h2 id="switch">Pointing an existing setup at HomeCloud</h2>
<p>If your tests already target a local endpoint, switching is mostly configuration. HomeCloud listens on port 8080, and <code>homecloud aws-env</code> prints the variables the AWS CLI, boto3, the Go and JavaScript SDKs and Terraform read:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="k">eval</span> <span class="s">"$(homecloud aws-env)"</span>
<span class="k">echo</span> $AWS_ENDPOINT_URL                  <span class="c"># http://localhost:8080</span>
<span class="f">aws</span> s3 ls                               <span class="c"># plain aws, no wrapper needed</span></code></pre>
</div>
<p>Things to change:</p>
<ul>
  <li><strong>Credentials.</strong> Dummy keys such as <code>test</code>/<code>test</code> will not work: HomeCloud verifies SigV4 signatures. Use the keys from <code>homecloud aws-env</code>, or create an IAM user with only the permissions your code should have.</li>
  <li><strong>Hard-coded endpoints.</strong> Replace <code>localhost:4566</code> with <code>AWS_ENDPOINT_URL</code>, which current SDKs read on their own.</li>
  <li><strong>S3 addressing.</strong> Use path-style addressing (<code>s3_use_path_style = true</code>, <code>addressing_style: path</code>, <code>UsePathStyle</code>): HomeCloud serves buckets by path.</li>
  <li><strong>Terraform.</strong> Instead of <code>tflocal</code>, use the stock provider with <code>s3_use_path_style</code>; <a href="/terraform-local-aws/">the Terraform guide</a> shows both ways to set the endpoint.</li>
  <li><strong>Permissions.</strong> Code that ran with no IAM checks may now get <code>AccessDenied</code>. That is usually the point, but budget time for it.</li>
</ul>

<h2 id="ci">In CI</h2>
<p>A GitHub Action installs a checksum-verified release, starts it and exports the <code>AWS_*</code> variables; testcontainers modules for Go and Python start the <code>ghcr.io/solinode/homecloud</code> image from a test. One HomeCloud runs per Docker host, so do not start several in parallel on the same runner.</p>
<div class="code">
  <div class="code-bar"><span class="file">.github/workflows/test.yml</span></div>
<pre><code>- <span class="k">uses</span>: <span class="f">solinode/setup-homecloud@v1</span>
  <span class="k">with</span>:
    <span class="k">services-wait</span>: s3
- <span class="k">run</span>: pytest                 <span class="c"># boto3 reads AWS_ENDPOINT_URL</span></code></pre>
</div>
<p>Details for each option are in the <a href="/docs/integrations/">testing and CI guide</a>.</p>

<h2 id="decide">Deciding</h2>
<p>Try HomeCloud if your stack fits inside its services (the <a href="/docs/aws-compat/">compatibility reference</a> lists them per operation) and you care more about realistic behavior, IAM and persistence than about breadth or start-up time. Stay with LocalStack if you need the services or regions it has and HomeCloud lacks. Running both is reasonable too: HomeCloud for the integration tests that touch databases and functions, a lighter emulator or moto for the rest. A row-by-row table is on the <a href="/homecloud-vs-localstack/">HomeCloud vs LocalStack</a> page, and Lambda specifics are in <a href="/test-aws-lambda-locally/">testing Lambda locally</a>.</p>
<p class="note-box">Other projects change quickly. This page reflects HomeCloud v0.6.1 and LocalStack as described in our <a href="/docs/comparison/">comparison doc</a>; check LocalStack's current documentation and licensing, and <a href="https://github.com/solinode/homecloud/issues/new/choose">tell us</a> if anything here is out of date.</p>

