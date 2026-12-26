---
{
 "title": "AWS integration tests in GitHub Actions, no AWS account",
 "h1": "AWS integration tests in CI, without an AWS account",
 "description": "Run integration tests against AWS APIs in GitHub Actions or any CI with Docker. No cloud credentials, no bill, and nothing left behind.",
 "eyebrow": "Guide · CI",
 "group": "build",
 "order": 22,
 "card": "A GitHub Action, Testcontainers or the plain binary. No cloud credentials needed.",
 "lead": "Integration tests against a real AWS account need secrets in CI, cost money, and leave resources behind when a job dies. You can run them against a HomeCloud that starts with the job and disappears with it.",
 "faq": [
  [
   "Can jobs run in parallel?",
   "Yes, when each job has its own machine, as on GitHub-hosted runners. One Docker host can run only one HomeCloud at a time, so do not start several on a shared self-hosted runner."
  ],
  [
   "How long does it take to start?",
   "The server answers within seconds. The first use of a service also pulls its container image, for example MinIO for S3 or PostgreSQL for RDS, so the first test that needs one is slower."
  ],
  [
   "Should I still test on AWS?",
   "Yes, before a release. Use this for every push, and a short run on AWS for the final check."
  ]
 ],
 "updated": "2026-12-26",
 "home": true
}
---
## GitHub Actions

```yaml .github/workflows/test.yml
name: test
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: solinode/setup-homecloud@v1
        with:
          services-wait: s3
      - run: |
          aws s3 mb s3://artifacts
          aws sqs create-queue --queue-name jobs
          pytest
```

The [setup-homecloud action](https://github.com/solinode/setup-homecloud) downloads a release, verifies its signature and checksum, and starts the server. It then exports `AWS_ENDPOINT_URL`, the region and the keys. Later steps need no configuration, because `boto3`, the AWS CLI and Terraform read those variables. When the job ends, the action prints the server log and removes everything it started.

Pull requests from forks work too, because there are no secrets to protect.

## Terraform in CI

The same job can apply your configuration for real:

```yaml
      - uses: hashicorp/setup-terraform@v3
      - run: |
          terraform init
          terraform apply -auto-approve
          terraform plan -detailed-exitcode    # fails if a second plan is not empty
          terraform destroy -auto-approve
```

The provider needs `s3_use_path_style = true`. See [Run Terraform against a local AWS](/terraform-local-aws/).

## Any other CI

GitLab CI, Jenkins, Buildkite or a laptop work the same way, as long as Docker is available:

```sh
curl -fsSL https://homecloud.drk1rd.com/scripts/install.sh | sh
export HOMECLOUD_DATA_DIR=$(mktemp -d)
homecloud serve --data-dir "$HOMECLOUD_DATA_DIR" > homecloud.log 2>&1 &
until curl -fs http://127.0.0.1:8080/api/v1/health; do sleep 1; done
eval "$(homecloud aws-env)"
export AWS_DEFAULT_REGION=$AWS_REGION      # some boto3 versions read only this one
pytest
```

## From inside a test

With Testcontainers, the test itself starts HomeCloud. In Go:

```go store_test.go
hc, err := homecloud.Run(ctx, homecloud.DefaultImage)
testcontainers.CleanupContainer(t, hc)
if err != nil {
	t.Fatal(err)
}
client := s3.NewFromConfig(hc.AWSConfig(), func(o *s3.Options) { o.UsePathStyle = true })
```

There are modules for Go, Python, Java and Node.js. [Tests and CI](/docs/integrations/) shows how to install each one.

## Make the tests worth running

- **Use a user with few permissions**, not the root key. IAM is enforced, so the tests also cover your policies. See [Test IAM policies locally](/test-iam-policies-locally/).
- **Test the parts that break**: retries, dead-letter queues, migrations against a real PostgreSQL, a function's timeout.
- **Pin a version** (`version: v0.6.1`) if you want updates to be a decision.
