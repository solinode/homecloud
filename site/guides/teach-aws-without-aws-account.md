---
{
 "title": "Teach AWS without an AWS account · HomeCloud",
 "h1": "Teach AWS without an AWS account",
 "description": "Run AWS labs on a server you control: an IAM user per student, the real AWS CLI and a familiar console, no payment cards, and labs that work offline.",
 "eyebrow": "Guide · Teaching",
 "lead": "Hands-on AWS labs usually need an account per student, a payment card behind each one, and someone watching the bill. HomeCloud runs the AWS APIs on a machine you control, so students can use the real AWS CLI, boto3, Terraform and a familiar console with no AWS account at all.",
 "card": "College labs with an IAM user per student, the real CLI and no bills.",
 "group": "run",
 "order": 4,
 "home": true,
 "html": true,
 "updated": "2026-12-26",
 "try": "Install it on a lab server, or on a student laptop with Docker:"
}
---
<p>This page is for instructors and lab staff. It describes what HomeCloud is good at in a classroom, how to set up one IAM user per student, and the limits you should tell your students about. HomeCloud is a young open-source project (first released in September 2026), so try a lab end to end before you put it in front of a class.</p>

<h2 id="why">What students get</h2>
<ul>
  <li><strong>The real tools.</strong> HomeCloud speaks the AWS wire protocols, so students learn the actual <code>aws</code> CLI, boto3 and the <code>hashicorp/aws</code> Terraform provider, not a lookalike. Commands they learn in the lab work on AWS later, with a different endpoint and credentials.</li>
  <li><strong>IAM that says no.</strong> Every request goes through the same policy evaluator, with conditions, roles, permissions boundaries and <code>iam:PassRole</code>. An <code>AccessDenied</code> in the lab is a real lesson about least privilege, not a misconfigured emulator.</li>
  <li><strong>Things that actually run.</strong> An RDS instance is a PostgreSQL, MySQL or MariaDB they can connect to; a Lambda function runs on AWS's runtime image and logs to CloudWatch; an EC2 instance is a container they can open a shell in, and two images boot real virtual machines.</li>
  <li><strong>A console modeled on AWS's.</strong> Built into the binary, so it works without internet access. You can show it in class from the <a href="/demo/">in-browser demo</a> before anyone installs anything.</li>
  <li><strong>No bills.</strong> There is no metering and no payment card. A forgotten database costs a little memory on your server, nothing more.</li>
</ul>

<h2 id="setup">Two ways to set up a lab</h2>
<h3 id="shared">One shared server</h3>
<p>One HomeCloud on a lab server, with an IAM user per student. This is the better fit for a class: one machine to prepare, students only need a browser and the AWS CLI. Size it for what students will run at the same time; the <a href="/self-hosted-s3-iam-lambda/">self-hosting guide</a> covers sizing, TLS and backups. The server guide calls 4+ vCPUs and 8&ndash;16 GB comfortable; how many students that serves depends on the exercise. S3, IAM, SQS and DynamoDB calls are light, while every database, Lambda environment and instance is a container of its own, so a lab where thirty students each start a database needs far more memory than one about bucket policies.</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span><span class="tag">lab server</span></div>
<pre><code><span class="f">curl</span> -fsSL https://homecloud.drk1rd.com/scripts/install.sh | sh
<span class="f">homecloud</span> serve --addr 0.0.0.0:8443 --public-host lab.cs.example.edu --tls-self-signed</code></pre>
</div>
<p>Browsers warn about a self-signed certificate until students trust it; a reverse proxy with a real certificate avoids that, as described in the server guide.</p>
<h3 id="laptops">One per student laptop</h3>
<p>Each student installs HomeCloud and runs it locally, as root of their own account. Nothing is shared and nothing goes over the network. It needs Docker (Docker Desktop or OrbStack on macOS and Windows) and a laptop with at least 8 GB of memory to be comfortable. It also means supporting Docker on thirty different machines, which is its own lesson.</p>

<h2 id="users">An IAM user per student</h2>
<p>On a shared server, all students are users in the same account. Policy variables let one policy give each student a private namespace. For example, each student may only touch buckets that start with their user name:</p>
<div class="code">
  <div class="code-bar"><span class="file">student-s3.json</span></div>
<pre><code>{
  <span class="s">"Version"</span>: <span class="s">"2012-10-17"</span>,
  <span class="s">"Statement"</span>: [
    { <span class="s">"Effect"</span>: <span class="s">"Allow"</span>, <span class="s">"Action"</span>: <span class="s">"s3:ListAllMyBuckets"</span>, <span class="s">"Resource"</span>: <span class="s">"*"</span> },
    { <span class="s">"Effect"</span>: <span class="s">"Allow"</span>, <span class="s">"Action"</span>: <span class="s">"s3:*"</span>,
      <span class="s">"Resource"</span>: [<span class="s">"arn:aws:s3:::${aws:username}-*"</span>,
                   <span class="s">"arn:aws:s3:::${aws:username}-*/*"</span>] }
  ]
}</code></pre>
</div>
<div class="code">
  <div class="code-bar"><span class="file">shell</span><span class="tag">instructor, on the server</span></div>
<pre><code><span class="f">homecloud</span> iam create-policy StudentS3 --document @student-s3.json

<span class="k">for</span> n <span class="k">in</span> $(<span class="f">seq</span> -w 1 30); <span class="k">do</span>
  pw=$(<span class="f">openssl</span> rand -base64 12)
  <span class="f">homecloud</span> iam create-user student$n --password <span class="s">"$pw"</span> --policy StudentS3
  <span class="k">echo</span> <span class="s">"student$n $pw"</span> &gt;&gt; students.txt
  <span class="f">homecloud</span> iam create-access-key student$n &gt;&gt; students.txt   <span class="c"># the secret is shown once</span>
<span class="k">done</span></code></pre>
</div>
<p>Keep <code>students.txt</code> private and hand each student their own lines. Students sign in to the console with their user name and password, and use their access key from the CLI:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span><span class="tag">student</span></div>
<pre><code><span class="k">export</span> AWS_ENDPOINT_URL=https://lab.cs.example.edu:8443
<span class="k">export</span> AWS_CA_BUNDLE=./lab-cert.pem             <span class="c"># the server's self-signed certificate</span>
<span class="k">export</span> AWS_ACCESS_KEY_ID=HCIA... AWS_SECRET_ACCESS_KEY=... AWS_REGION=us-east-1
<span class="f">aws</span> sts get-caller-identity
<span class="f">aws</span> s3 mb s3://student07-notes                 <span class="c"># allowed</span>
<span class="f">aws</span> s3 mb s3://student08-notes                 <span class="c"># AccessDenied</span></code></pre>
</div>
<p>Write similar policies per lab: <code>AWSLambda_FullAccess</code> plus a role students may pass for a functions lab, <code>AmazonDynamoDBFullAccess</code> scoped to <code>${aws:username}-*</code> tables, and so on. Give an exercise on policies its own sandbox user. Remember that names are shared across the account, so prefixes avoid collisions, and that list operations show other students' resource names, as they would in a shared AWS account.</p>

<h2 id="grading">Checking work</h2>
<p>CloudTrail records every AWS API call with the calling user, kept for 90 days. That makes it straightforward to see what a student did, or why they are stuck:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span><span class="tag">instructor</span></div>
<pre><code><span class="f">aws</span> cloudtrail lookup-events \
  --lookup-attributes AttributeKey=Username,AttributeValue=student07 \
  --query <span class="s">'Events[].[EventTime,EventName]'</span> --output table

<span class="f">homecloud</span> iam simulate student07 s3:PutObject --resource <span class="s">'arn:aws:s3:::student07-notes/*'</span></code></pre>
</div>
<p>Before and after a session, <code>homecloud backup</code> takes a snapshot of the whole installation, and <code>homecloud restore --force</code>, with the server stopped, puts it back. That is a quick way to reset a lab to a known state.</p>

<h2 id="offline">Offline and air-gapped labs</h2>
<p>The console and API need no internet access. The services do need their container images (MinIO, database engines, Lambda runtime images) on the Docker host, and HomeCloud builds a small helper image on first use. Run each lab once on the lab machine while it is online; after that the images are cached and the lab works without a connection.</p>

<h2 id="limits">What to tell students</h2>
<ul>
  <li>It is not AWS. HomeCloud covers about 30 services and a subset of operations in each; Kinesis, EKS, Athena, REST API Gateway and many others are missing. Check <a href="/docs/aws-compat/">the compatibility reference</a> for your labs.</li>
  <li>There is one region (<code>us-east-1</code>) and one account, so multi-region and AWS Organizations topics cannot be taught with it.</li>
  <li>Network ACLs and NAT gateways are recorded but not enforced; security groups are enforced. Do not teach VPC routing from it.</li>
  <li>Cognito and SNS do not send e-mail or SMS; codes and messages go to the server log.</li>
  <li>Whoever administers HomeCloud controls the Docker host. Students get IAM users, never the root password or shell access to the server.</li>
</ul>
<p>The trade-offs against a real AWS account, LocalStack and others are laid out in the <a href="/homecloud-vs-localstack/">comparison</a>. For a Terraform module in your course, see <a href="/terraform-local-aws/">running Terraform against a local AWS</a>.</p>

