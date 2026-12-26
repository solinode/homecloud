---
{
 "title": "Run AWS CDK and Pulumi locally, without an AWS account",
 "h1": "Run AWS CDK and Pulumi locally",
 "description": "Deploy CDK and Pulumi stacks to your own machine: cdk bootstrap, deploy, diff and destroy, and pulumi up, with real queues, tables and functions.",
 "eyebrow": "Guide · CDK and Pulumi",
 "group": "build",
 "order": 24,
 "card": "cdk bootstrap, deploy and destroy, or pulumi up, on your own machine.",
 "lead": "The stock CDK CLI and the standard <code>@pulumi/aws</code> provider work against HomeCloud. You deploy the same stack, look at it in a console, and throw it away.",
 "faq": [
  [
   "Do I need a wrapper such as cdklocal?",
   "No. The normal <code>cdk</code> command works, because it reads <code>AWS_ENDPOINT_URL</code> like the AWS CLI does."
  ],
  [
   "Why does CDK need HTTPS?",
   "The bucket that <code>cdk bootstrap</code> creates has a policy that denies requests without TLS, and HomeCloud enforces it. <code>--tls-self-signed</code> is enough."
  ]
 ],
 "updated": "2026-12-26",
 "home": true
}
---
## AWS CDK

CDK needs HomeCloud on HTTPS. A self-signed certificate is fine:

```sh
homecloud serve --tls-self-signed                 # in one terminal

eval "$(homecloud aws-env)"                       # in another
export NODE_EXTRA_CA_CERTS="$AWS_CA_BUNDLE"       # Node.js does not read AWS_CA_BUNDLE
```

Then use CDK as usual. The [example app](https://github.com/solinode/homecloud/tree/main/examples/cdk/basic) has a queue that feeds a Lambda function, which writes to a DynamoDB table:

```sh
npx cdk bootstrap
npx cdk deploy
npx cdk diff
npx cdk destroy
```

`cdk deploy` creates a CloudFormation stack in HomeCloud. If something fails, the stack rolls back, and its events tell you why, in the console or with `aws cloudformation describe-stack-events`.

### What does not deploy yet

- Constructs that need custom resources: `autoDeleteObjects`, `BucketDeployment` and `logRetention`.
- Nested stacks, macros, and SAM's `AWS::Serverless` transform.
- Resource types that are not in the [supported list](/docs/aws-compat/#cloudformation). The stack fails with a message that names the type.

## Pulumi

Pulumi works over HTTP or HTTPS, with your state in a local folder:

```sh
eval "$(homecloud aws-env)"
pulumi login file://~/.pulumi-homecloud
pulumi stack init dev
pulumi up
```

The [example program](https://github.com/solinode/homecloud/tree/main/examples/pulumi/basic) creates a bucket, a queue, a table, an IAM role and a function triggered by the queue. `pulumi preview`, `refresh` and `destroy` run clean on it. Its README shows the provider settings to copy.

## Which one should I test with?

Use the tool you deploy with. HomeCloud's nightly suite runs Terraform, so [Terraform and OpenTofu](/terraform-local-aws/) have the widest coverage. CDK and Pulumi were verified by hand with the example stacks. If a construct you need fails, [open an issue](https://github.com/solinode/homecloud/issues/new/choose) with the stack's error.
