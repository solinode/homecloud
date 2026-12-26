---
{
 "title": "HomeCloud vs LocalStack: an honest comparison",
 "h1": "HomeCloud vs LocalStack",
 "description": "HomeCloud and LocalStack side by side after LocalStack archived its open-source edition: IAM, console, persistence, coverage, cost and maturity.",
 "eyebrow": "Comparison",
 "lead": "Both run AWS APIs on your own machine. LocalStack emulates a very wide range of services; HomeCloud covers about 30 and runs each on a real engine, with IAM always enforced and a console built in. This is the side-by-side, including the rows where LocalStack wins.",
 "card": "Side by side, including where LocalStack is the better pick.",
 "group": "compare",
 "order": 42,
 "home": true,
 "html": true,
 "updated": "2026-12-26",
 "try": "The quickest way to compare is to run your own tests against both."
}
---
<p>We maintain HomeCloud, so read this with that in mind. We have tried to state LocalStack's strengths as plainly as our own, and the source for every row is our <a href="/docs/comparison/">comparison document</a>, which also covers moto, MinIO with k3s, OpenStack and the AWS free tier. LocalStack changes quickly: check its current documentation and licensing before deciding.</p>
<p class="note-box"><b>In 2026 LocalStack changed.</b> Its open-source repository was archived on 23 March 2026, and development moved to a single image with plans that include a free Hobby plan for non-commercial use. "Community" below means the archived open-source edition, and "Pro" the commercial product. For other options, see <a href="/aws-emulators-compared/">AWS emulators compared</a>.</p>

<h2 id="table">At a glance</h2>
<div class="g-table g-wide">
  <table>
    <caption class="sr-only">HomeCloud compared with LocalStack Community and LocalStack Pro</caption>
    <thead>
      <tr><th scope="col"></th><th scope="col" class="us">HomeCloud</th><th scope="col">LocalStack Community</th><th scope="col">LocalStack Pro</th></tr>
    </thead>
    <tbody>
      <tr><th scope="row">AWS APIs</th><td class="us">About 30 services</td><td>Core services</td><td>The most services of any emulator</td></tr>
      <tr><th scope="row">Behind the API</th><td class="us">Real engines in Docker: Lambda runtime images, PostgreSQL/MySQL/MariaDB, Redis/Valkey, MinIO, nginx, CoreDNS</td><td>Emulation; some services start real containers (for example Lambda)</td><td>Emulation plus real engines for several services</td></tr>
      <tr><th scope="row">IAM enforcement</th><td class="us">On by default, one evaluator for every service</td><td>Not enforced</td><td>Available, opt-in</td></tr>
      <tr><th scope="row">Web console</th><td class="us">Built in, works offline, modeled on AWS's</td><td>Hosted web app, needs an account</td><td>Hosted web app</td></tr>
      <tr><th scope="row">Persistence</th><td class="us">State on disk by default; backup and restore commands</td><td>Ephemeral by default</td><td>Persistence and snapshots</td></tr>
      <tr><th scope="row">Deployment</th><td class="us">One Go binary plus Docker, or one image</td><td>One container</td><td>One container plus a licence</td></tr>
      <tr><th scope="row">Regions / accounts</th><td class="us">One region, one account</td><td>Many</td><td>Many</td></tr>
      <tr><th scope="row">Multi-node</th><td class="us">No (designed, not built)</td><td>No</td><td>No</td></tr>
      <tr><th scope="row">Cost and licence</th><td class="us">Free, AGPL-3.0, no paid tier</td><td>Apache-2.0 code, archived; no further updates</td><td>Paid subscription</td></tr>
      <tr><th scope="row">Maturity</th><td class="us">Young: first release September 2026</td><td>Archived in March 2026</td><td>Mature, commercial support</td></tr>
    </tbody>
  </table>
</div>
<p>"Yes" in a row never means "the same as AWS". Every emulator has gaps; HomeCloud's are listed per service and per operation in <a href="/docs/aws-compat/">docs/aws-compat.md</a>.</p>

<h2 id="homecloud">Where HomeCloud is stronger</h2>
<ul>
  <li><strong>Real workloads by default.</strong> RDS gives you a real PostgreSQL, MySQL or MariaDB; ElastiCache a real Redis or Valkey; EC2 instances are containers you can shell into, or QEMU/KVM virtual machines for two images; ECS services sit behind a real nginx load balancer; security groups really filter traffic. With LocalStack Community several of these services are not available, and with Pro the depth varies per service.</li>
  <li><strong>IAM is always on.</strong> Requests from the CLI, SDKs, Terraform and the console go through one policy evaluator with resource policies, conditions, permissions boundaries and <code>iam:PassRole</code>. A test that passes has at least been checked for the permissions it needs.</li>
  <li><strong>A console in the box</strong>, with CloudWatch metrics and logs for every resource and a CloudTrail record of every API call, so a failed run can be inspected rather than guessed at.</li>
  <li><strong>Built to be left running:</strong> IAM users and access keys for a team or a class, backups, upgrades, TLS, a system service.</li>
  <li><strong>Fully open source.</strong> Every feature is in the AGPL-3.0 code.</li>
</ul>

<h2 id="localstack">Where LocalStack is stronger</h2>
<ul>
  <li><strong>Service coverage.</strong> LocalStack Pro covers far more services and operations. Kinesis, EKS, Athena, Glue, OpenSearch, REST API Gateway, WebSocket APIs and AppSync are not in HomeCloud.</li>
  <li><strong>Multi-region and multi-account</strong> setups work. HomeCloud has <code>us-east-1</code> and one account; cross-region features are refused.</li>
  <li><strong>Start-up time and footprint.</strong> A single container emulating services in-process is light. HomeCloud starts MinIO on first boot and real engines on demand, which takes longer and uses more memory.</li>
  <li><strong>Ecosystem and maturity:</strong> years of use in many companies, the <code>awslocal</code>, <code>tflocal</code> and <code>cdklocal</code> wrappers, testing integrations, extensive documentation and commercial support.</li>
</ul>

<h2 id="tests">The same test on each</h2>
<p>A concrete way to see the difference is a test that depends on permissions. Give a user read-only access to S3 and try to write:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span><span class="tag">HomeCloud</span></div>
<pre><code><span class="f">homecloud</span> iam create-user reader --policy AmazonS3ReadOnlyAccess
<span class="f">homecloud</span> iam create-access-key reader
<span class="c"># with reader's keys exported:</span>
<span class="f">aws</span> s3 cp ./report.csv s3://reports/          <span class="c"># fails with AccessDenied, as on AWS</span></code></pre>
</div>
<p>On an emulator that does not enforce IAM, the same upload succeeds, and the missing permission shows up only after deployment. Conversely, if the test needs Kinesis, it cannot run on HomeCloud at all.</p>

<h2 id="others">Other options</h2>
<div class="g-table">
  <table>
    <caption class="sr-only">Other ways to run AWS without AWS</caption>
    <thead><tr><th scope="col">Tool</th><th scope="col">Pick it when</th></tr></thead>
    <tbody>
      <tr><th scope="row"><a href="/homecloud-vs-aws-emulator/">AWS Emulator</a></th><td>You want broad API coverage for tests from AWS itself, and do not need IAM checks, a console or saved state.</td></tr>
      <tr><th scope="row">moto</th><td>You want fast, in-process mocks for Python unit tests that reset between tests.</td></tr>
      <tr><th scope="row">MinIO + k3s</th><td>You only need S3-compatible storage, plus Kubernetes for compute.</td></tr>
      <tr><th scope="row">OpenStack</th><td>You need a multi-node private cloud with real VMs, and have people to run it.</td></tr>
      <tr><th scope="row">AWS itself</th><td>You need exactly AWS's behavior. For final integration and staging tests, nothing replaces it.</td></tr>
    </tbody>
  </table>
</div>

<h2 id="verdict">So which one?</h2>
<p>Use HomeCloud when your stack fits within its services and you want real compute, enforced IAM, a console and persistent state on your own machine or server, for free. Use LocalStack when you need wider coverage, several regions or accounts, or the lightest possible container in CI. Many teams will reasonably use both. If you are moving tests over, <a href="/localstack-alternative/">the LocalStack alternative guide</a> lists what to change; for specific workloads see <a href="/terraform-local-aws/">Terraform</a>, <a href="/test-aws-lambda-locally/">Lambda</a> and <a href="/self-hosted-s3-iam-lambda/">self-hosting</a>.</p>
<p class="note-box">Spotted something out of date about LocalStack or HomeCloud? <a href="https://github.com/solinode/homecloud/issues/new/choose">Open an issue</a> or a pull request against <code>docs/comparison.md</code>.</p>

