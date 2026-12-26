---
{
 "title": "Test AWS Lambda locally with real containers · HomeCloud",
 "h1": "Test AWS Lambda locally with real containers",
 "description": "Run Lambda functions on AWS's official runtime images on your machine. Invoke them with the AWS CLI or boto3, wire SQS triggers and read the logs.",
 "eyebrow": "Guide · Lambda",
 "lead": "HomeCloud runs each Lambda function in AWS's official runtime image, as a Docker container on your machine. You create and invoke functions with the AWS CLI or boto3 exactly as on AWS, wire them to SQS queues, and read their output in CloudWatch Logs.",
 "card": "AWS's runtime images, invoked with the AWS CLI or boto3, with SQS triggers and logs.",
 "group": "build",
 "order": 23,
 "home": true,
 "html": true,
 "updated": "2026-12-26",
 "try": "Install HomeCloud, start it, and the commands on this page work as written."
}
---
<p>There are two common ways to test Lambda code without deploying it. You can call the handler directly in a unit test, which is fast but skips the runtime, the event shape and permissions. Or you can run something that behaves like the Lambda service. HomeCloud is the second kind: the Lambda API is implemented in HomeCloud, and the function runs inside <code>public.ecr.aws/lambda/python:3.12</code> (or whichever runtime you choose), the same base image AWS publishes for container-image functions. Your handler sees the real runtime, the real event and context objects, and real environment variables.</p>

<h2 id="setup">1. Start HomeCloud</h2>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="f">curl</span> -fsSL https://homecloud.drk1rd.com/scripts/install.sh | sh
<span class="f">homecloud</span> serve &amp;
<span class="k">eval</span> <span class="s">"$(homecloud aws-env)"</span>    <span class="c"># AWS_ENDPOINT_URL, keys and region for the AWS CLI and SDKs</span></code></pre>
</div>
<p>Supported runtimes: Python 3.9 to 3.13, Node.js 18, 20 and 22, Java 17 and 21, Ruby 3.3, .NET 8, and the OS-only runtimes <code>provided.al2023</code> and <code>provided.al2</code> for Go, Rust or any binary that implements the runtime API. Container-image functions work too.</p>

<h2 id="create">2. Create a function</h2>
<p>A minimal Python handler:</p>
<div class="code">
  <div class="code-bar"><span class="file">lambda_function.py</span></div>
<pre><code><span class="k">import</span> json

<span class="k">def</span> <span class="f">lambda_handler</span>(event, context):
    <span class="f">print</span>(<span class="s">"event:"</span>, json.dumps(event))
    name = event.get(<span class="s">"name"</span>, <span class="s">"world"</span>)
    <span class="k">return</span> {<span class="s">"statusCode"</span>: <span class="n">200</span>, <span class="s">"body"</span>: f<span class="s">"Hello, {name}!"</span>}</code></pre>
</div>
<p>The AWS CLI requires an execution role, as it does on AWS. HomeCloud checks that the role exists, that its trust policy allows <code>lambda.amazonaws.com</code>, and that you may pass it (<code>iam:PassRole</code>):</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="f">zip</span> function.zip lambda_function.py

ROLE=$(<span class="f">aws</span> iam create-role --role-name hello-role \
  --assume-role-policy-document <span class="s">'{"Version":"2012-10-17","Statement":[{"Effect":"Allow",
    "Principal":{"Service":"lambda.amazonaws.com"},"Action":"sts:AssumeRole"}]}'</span> \
  --query Role.Arn --output text)

<span class="f">aws</span> lambda create-function --function-name hello \
  --runtime python3.12 --handler lambda_function.lambda_handler \
  --role <span class="s">"$ROLE"</span> --zip-file fileb://function.zip</code></pre>
</div>
<p>Inside the container the function gets temporary credentials for its role and <code>AWS_ENDPOINT_URL</code> pointing back at HomeCloud, so boto3 or the JavaScript SDK called from the handler reaches your local S3, DynamoDB or SQS without code changes. The role's policies are enforced on those calls.</p>

<h2 id="invoke">3. Invoke it</h2>
<p>From the AWS CLI, with the last 4 KB of the log returned in the response:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="f">aws</span> lambda invoke --function-name hello \
  --cli-binary-format raw-in-base64-out --payload <span class="s">'{"name":"dev"}'</span> \
  --log-type Tail --query LogResult --output text out.json | <span class="f">base64</span> --decode
<span class="f">cat</span> out.json      <span class="c"># {"statusCode": 200, "body": "Hello, dev!"}</span></code></pre>
</div>
<p>The first invoke pulls the runtime image, which takes a while once. After that, an environment stays warm and is reused for later invokes, and is removed after 15 idle minutes. A code or configuration change replaces it, as on AWS.</p>
<p>From a test, boto3 1.28 and later read <code>AWS_ENDPOINT_URL</code>, so nothing in the client needs to change:</p>
<div class="code">
  <div class="code-bar"><span class="file">test_hello.py</span></div>
<pre><code><span class="k">import</span> json, boto3

<span class="k">def</span> <span class="f">test_hello</span>():
    lam = boto3.<span class="f">client</span>(<span class="s">"lambda"</span>)     <span class="c"># endpoint, keys and region from the environment</span>
    resp = lam.<span class="f">invoke</span>(FunctionName=<span class="s">"hello"</span>, Payload=json.<span class="f">dumps</span>({<span class="s">"name"</span>: <span class="s">"ci"</span>}))
    body = json.<span class="f">load</span>(resp[<span class="s">"Payload"</span>])
    <span class="k">assert</span> body[<span class="s">"statusCode"</span>] == <span class="n">200</span></code></pre>
</div>
<p>To start HomeCloud from the test itself, the <a href="/docs/integrations/#testcontainers-python">testcontainers-python module</a> gives you a session fixture; <code>homecloud.get_client("lambda")</code> returns a client already pointed at it. There is a Go module too.</p>
<p>Versions, aliases (<code>--function-name hello:live</code>), layers, async invokes, destinations, reserved concurrency and function URLs are supported. API Gateway HTTP APIs can proxy to a function with payload format 1.0 or 2.0.</p>

<h2 id="sqs">4. Trigger it from SQS</h2>
<p>Event source mappings poll a queue and invoke the function with batches, as on AWS:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code>QURL=$(<span class="f">aws</span> sqs create-queue --queue-name jobs --query QueueUrl --output text)
QARN=$(<span class="f">aws</span> sqs get-queue-attributes --queue-url <span class="s">"$QURL"</span> \
  --attribute-names QueueArn --query Attributes.QueueArn --output text)

<span class="f">aws</span> lambda create-event-source-mapping --function-name hello \
  --event-source-arn <span class="s">"$QARN"</span> --batch-size <span class="n">10</span> \
  --function-response-types ReportBatchItemFailures

<span class="f">aws</span> sqs send-message --queue-url <span class="s">"$QURL"</span> --message-body <span class="s">'{"name":"queue"}'</span></code></pre>
</div>
<p>Two differences from AWS to know about. The batch size is capped at 10 for SQS sources. And HomeCloud checks <code>sqs:ReceiveMessage</code> and <code>sqs:DeleteMessage</code> against the identity that creates the mapping, while AWS checks the function's execution role; grant the role those permissions anyway so the same setup works when you deploy. Failed messages follow the queue's redrive policy to its dead-letter queue. DynamoDB streams can trigger functions the same way; Kinesis and other sources are not available.</p>

<h2 id="logs">5. Read the logs</h2>
<p>Everything the function prints goes to CloudWatch Logs, in the group <code>/aws/lambda/&lt;name&gt;</code> with one stream per environment:</p>
<div class="code">
  <div class="code-bar"><span class="file">shell</span></div>
<pre><code><span class="f">aws</span> logs tail /aws/lambda/hello --since 10m
<span class="f">aws</span> logs filter-log-events --log-group-name /aws/lambda/hello --filter-pattern <span class="s">'"event:"'</span></code></pre>
</div>
<p>The web console at <code>127.0.0.1:8080</code> shows the same logs next to the function, with invocation metrics, an in-browser code editor and a test-event button. Logs Insights queries work on these groups as well. You can look around a <a href="/demo/lambda/">demo of the Lambda console</a> without installing anything.</p>

<h2 id="limits">Where it differs from AWS Lambda</h2>
<ul>
  <li>Functions run on your Docker host, so cold starts depend on your machine and on whether the image is cached. Do not use HomeCloud for performance numbers.</li>
  <li>Memory and timeout settings are applied to the environment, but there is no billing, no account concurrency quota and one region.</li>
  <li>Event sources are SQS and DynamoDB streams. API Gateway REST and WebSocket APIs are not supported; HTTP APIs are.</li>
</ul>
<p>The full list of supported operations is in <a href="/docs/aws-compat/">docs/aws-compat.md</a>. To deploy the same functions with Terraform, see <a href="/terraform-local-aws/">running Terraform against a local AWS</a>; to keep a Lambda-capable server running at home, see <a href="/self-hosted-s3-iam-lambda/">self-hosting S3, IAM and Lambda</a>.</p>

