---
{
 "title": "Self-host S3, IAM and Lambda on your homelab · HomeCloud",
 "h1": "Self-host S3, IAM and Lambda on your homelab",
 "description": "Run an AWS-compatible S3, IAM and Lambda on a home server or VPS: install, the Docker image, sizing, TLS, Tailscale, backups and upgrades.",
 "eyebrow": "Guide · Self-hosting",
 "lead": "HomeCloud is one Go binary that serves the AWS APIs and runs the work as containers on the same Docker host: S3 on MinIO, Lambda on AWS's runtime images, IAM enforced on every call. This guide covers running it on a home server or a VPS and keeping it there.",
 "card": "A home server or VPS with AWS APIs: install, expose it safely, back it up.",
 "group": "run",
 "order": 5,
 "home": true,
 "html": true,
 "updated": "2026-12-26",
 "try": "On the server, as a user in the docker group:"
}
---
<p>A homelab usually ends up with MinIO for objects, something for functions, and its own idea of users and permissions. If the code you run there also targets AWS, that is three sets of client configuration and none of them the AWS SDKs'. HomeCloud puts S3, IAM, Lambda and about 30 other AWS services behind one endpoint, with one set of credentials and AWS's policy language, so <code>aws s3 cp</code>, boto3 and Terraform work against your own hardware. It also includes a web console, CloudWatch logs and metrics, and a CloudTrail record of every API call.</p>

<h2 id="size">What you need</h2>
<div class="g-table">
  <table>
    <caption class="sr-only">Server sizing</caption>
    <thead><tr><th scope="col"></th><th scope="col">To try it</th><th scope="col">Comfortable</th></tr></thead>
    <tbody>
      <tr><th scope="row">CPU</th><td>2 vCPUs</td><td>4+ vCPUs</td></tr>
      <tr><th scope="row">Memory</th><td>4 GB</td><td>8&ndash;16 GB</td></tr>
      <tr><th scope="row">Disk</th><td>30 GB</td><td>100 GB+ SSD</td></tr>
      <tr><th scope="row">OS</th><td colspan="2">64-bit Linux with systemd (Ubuntu 24.04 and Debian 12 are the tested targets), amd64 or arm64, Docker Engine</td></tr>
    </tbody>
  </table>
</div>
<p>Everything HomeCloud runs is a container on that host, so the machine's size is the size of your cloud: add up the databases, functions and instances you plan to keep running. It needs outbound internet access to pull images (MinIO, database engines, Lambda runtimes). A mini PC or an old desktop with 16 GB of memory is a good home for it.</p>

<h2 id="install">1. Install</h2>
<div class="code">
  <div class="code-bar"><span class="file">shell</span><span class="tag">Ubuntu / Debian</span></div>
<pre><code><span class="f">curl</span> -fsSL https://get.docker.com | sudo sh
<span class="f">sudo</span> usermod -aG docker <span class="s">"$USER"</span>          <span class="c"># log out and back in</span>

<span class="f">curl</span> -fsSL https://homecloud.drk1rd.com/scripts/install.sh | sh
<span class="f">homecloud</span> doctor                           <span class="c"># checks Docker, memory, ports</span></code></pre>
</div>
<p>The install script downloads the latest release for your architecture, verifies its SHA-256 checksum and installs <code>/usr/local/bin/homecloud</code>. Run HomeCloud as this normal user, not root.</p>
<h3 id="docker">Or with the container image</h3>
<p>The image <code>ghcr.io/solinode/homecloud</code> (amd64 and arm64, tags <code>latest</code> and one per release) runs the same server and manages the host's Docker through the mounted socket:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="f">docker</span> run -d --name homecloud --restart unless-stopped \
  -p 127.0.0.1:8080:8080 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v homecloud-data:/data \
  ghcr.io/solinode/homecloud
<span class="f">docker</span> logs homecloud                       <span class="c"># the root console password, shown once</span></code></pre>
</div>

<h2 id="service">2. Run it as a service</h2>
<p>Start the server once in the foreground with the settings you want to keep. Flags are saved to <code>config.json</code> in the data directory and reused on every start:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="f">homecloud</span> serve --public-url https://cloud.example.com   <span class="c"># copy the root password, then Ctrl-C</span>
<span class="f">sudo</span> homecloud service install --system                <span class="c"># systemd unit, starts after docker.service</span>
<span class="f">journalctl</span> -u homecloud -f</code></pre>
</div>
<p>With the image, Docker's restart policy does this job instead.</p>

<h2 id="expose">3. Reach it from other machines</h2>
<p>The API and console listen on <code>127.0.0.1:8080</code> by default. Do not bind them to a public address without TLS: access keys and session tokens would cross the network in the clear. Pick one:</p>
<ul>
  <li><strong>VPS with a domain:</strong> keep HomeCloud on loopback and put Caddy in front. Caddy gets the Let's Encrypt certificate; start HomeCloud with <code>--public-url https://cloud.example.com --trusted-proxies 127.0.0.1/32</code> so generated links and IAM conditions on <code>aws:SourceIp</code> see the real client.</li>
  <li><strong>Home LAN or Tailscale:</strong> bind to the network and let HomeCloud make its own certificate.</li>
</ul>
<div class="code">
  <div class="code-bar"><span class="file">shell</span><span class="tag">Tailscale or LAN</span></div>
<pre><code><span class="f">homecloud</span> serve --addr 0.0.0.0:8443 \
  --public-host homelab.tailnet.ts.net --tls-self-signed</code></pre>
</div>
<p>Docker publishes container ports around <code>ufw</code>, so HomeCloud keeps MinIO, its registry and its DNS server on <code>127.0.0.1</code> unless you ask otherwise. The <a href="/docs/install-server/#7-firewall">firewall section</a> of the server guide lists every port.</p>

<h2 id="users">4. Use it: S3, IAM and Lambda</h2>
<p>Keep the root key for administration and give each person or job its own IAM user:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span><span class="tag">on the server</span></div>
<pre><code><span class="f">homecloud</span> iam create-user alice --password <span class="s">'a-long-passphrase'</span> --policy AdministratorAccess
<span class="f">homecloud</span> iam create-access-key alice               <span class="c"># the secret is shown once</span>
<span class="f">homecloud</span> iam create-user backup-job --policy AmazonS3FullAccess
<span class="f">homecloud</span> iam create-access-key backup-job</code></pre>
</div>
<div class="code">
  <div class="code-bar"><span class="file">shell</span><span class="tag">on your laptop</span></div>
<pre><code><span class="c"># homelab-cert.pem: a copy of the server's &lt;data-dir&gt;/tls/cert.pem</span>
<span class="f">homecloud</span> configure --endpoint https://homelab.tailnet.ts.net:8443 --ca-file ./homelab-cert.pem
<span class="k">eval</span> <span class="s">"$(homecloud aws-env)"</span>

<span class="f">aws</span> s3 mb s3://photos
<span class="f">aws</span> s3 sync ~/Pictures/2026 s3://photos/2026/
<span class="f">aws</span> s3 presign s3://photos/2026/cat.jpg --expires-in 3600</code></pre>
</div>
<p>Bucket policies, versioning, lifecycle expiry and static websites work. Lambda functions run on AWS's runtime images, can be triggered by SQS queues, DynamoDB streams, EventBridge rules and schedules, or served through an HTTP API or a function URL; see <a href="/test-aws-lambda-locally/">testing Lambda locally</a> for the commands. Policies support conditions, roles, permissions boundaries and the IAM policy simulator.</p>

<h2 id="backups">5. Backups and upgrades</h2>
<p><code>homecloud backup</code> streams an archive of the data directory (state, the master key, function code, logs) and every HomeCloud Docker volume: databases, S3 objects, registry images, EBS volumes. Instance root disks are not included.</p>
<div class="code">
  <div class="code-bar"><span class="file">crontab</span></div>
<pre><code><span class="c"># nightly at 03:00; % must be escaped in crontab. Add your own rotation.</span>
<span class="n">0 3 * * *</span> homecloud backup -o /var/backups/homecloud-$(date +\%F).tar.gz</code></pre>
</div>
<p>The archive contains <code>master.key</code>, which decrypts secrets and KMS key material, so encrypt it and copy it off the machine. <code>homecloud restore</code> rebuilds the data directory and volumes on the same or a new server. With the image, run <code>docker exec homecloud homecloud backup -o - &gt; backup.tar.gz</code>.</p>
<p>Upgrades verify the release checksum before replacing the binary, and data migrates on the next start:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="f">homecloud</span> upgrade --check
<span class="f">homecloud</span> backup -o before-upgrade.tar.gz
<span class="f">sudo</span> homecloud upgrade &amp;&amp; <span class="f">sudo</span> systemctl restart homecloud</code></pre>
</div>

<h2 id="security">Know the trade-offs</h2>
<ul>
  <li><strong>HomeCloud is root on the host.</strong> It needs the Docker socket, which is root-equivalent, so HomeCloud administrators are host administrators. Containers are not a VM boundary; do not host untrusted tenants.</li>
  <li><strong>One host, one region, one account.</strong> Multi-node clusters are designed, not built. S3 runs on a single MinIO, not distributed erasure coding, so keep backups.</li>
  <li><strong>VM instances</strong> (Ubuntu 24.04 and Debian 12 images) want <code>/dev/kvm</code>; without it they are emulated and slow. Container instances need nothing extra.</li>
</ul>
<p>The complete walkthrough, with DNS, port 53 delegation, KVM and troubleshooting, is <a href="/docs/install-server/">docs/install-server.md</a>. A server like this is also a good base for a classroom: see <a href="/teach-aws-without-aws-account/">teaching AWS without an AWS account</a>.</p>

