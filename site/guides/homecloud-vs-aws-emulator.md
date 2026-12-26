---
{
 "title": "HomeCloud vs AWS Emulator: which one do you need?",
 "h1": "HomeCloud vs AWS Emulator",
 "description": "AWS now has an official local emulator. How it differs from HomeCloud on coverage, IAM, state, console and long-running use, from both projects' own docs.",
 "eyebrow": "Comparison",
 "group": "compare",
 "order": 40,
 "card": "Amazon's own emulator is for test runs. HomeCloud is a cloud you keep running.",
 "lead": "In 2026 AWS published its own emulator, free and with a very wide range of services. For many test suites it is the right tool. HomeCloud has a different job: it is a cloud you install, share and keep running.",
 "faq": [
  [
   "Is AWS Emulator free?",
   "Yes. AWS charges no extra fee, and the code is under CC0, with a vendored part under Apache 2.0. Telemetry is on by default and can be turned off."
  ],
  [
   "Can I use both?",
   "Yes, and it makes sense: AWS Emulator for broad API tests, and HomeCloud where you need enforced policies, a console, or a server that stays up. Your code only sees a different <code>AWS_ENDPOINT_URL</code>."
  ],
  [
   "Which is closer to AWS?",
   "For API behavior across many services, expect AWS Emulator to be closer. AWS maintains it and publishes fidelity scores with each release. HomeCloud covers about 30 services and documents its differences."
  ]
 ],
 "updated": "2026-12-26",
 "home": true
}
---
We maintain HomeCloud, so read this with that in mind. Statements about AWS Emulator come from its [README](https://github.com/aws/aws-emulator) and [user guide](https://docs.aws.amazon.com/emulator/latest/userguide/what-is-service.html), read on 26 December 2026. It changes often, so check there before you decide.

## The short answer

- **Use AWS Emulator** to run tests against a wide range of AWS APIs, in CI or on a development machine, and to start clean each time.
- **Use HomeCloud** to keep a cloud running for yourself or other people, to test permissions, or to work with a console and data that survives a restart.

## Side by side

| | HomeCloud | AWS Emulator |
|---|---|---|
| Made for | Running a cloud, and testing against it | Building and testing. AWS says not to use it for production |
| Services | About 30 | Far more, with fidelity scores for each release |
| IAM policies | Checked on every call, with [documented differences](/docs/aws-compat/#policies-and-authorization) | Not evaluated the way AWS does. AWS says not to use it to test security |
| S3 bucket and KMS key policies | Enforced | Not checked |
| State | On disk, with backup and restore | In memory, deleted when it stops |
| Long-running use | What it is built for | Not tested for that. AWS recommends starting it for a test run and stopping it afterwards |
| Other people on the network | IAM users, TLS, reverse proxy | Meant for your machine only |
| Web console | Built in | None |
| Instances you can log in to | Containers and QEMU virtual machines | Check the current docs |
| Regions and accounts | One of each | Accepts any, but does not keep resources separate |
| Install | One binary plus Docker, on Linux, macOS and Windows | Linux packages; Docker on macOS and Windows |
| License | AGPL-3.0 | CC0, with vendored code under Apache 2.0 |
| Telemetry | None | On by default, can be turned off |

## When AWS Emulator is the better choice

- You use services that HomeCloud lacks, such as Kinesis or Athena.
- Your tests need exact validation errors for many operations.
- You write Rust and want an emulator inside the test process.
- You want something maintained by AWS.

## When HomeCloud is the better choice

- **You want a server and not a test tool.** Databases, files and functions are still there tomorrow. That is what a [homelab](/homelab-cloud/), a [research lab](/research-lab-cloud/) or a [campus](/campus-private-cloud/) needs.
- **Permissions matter.** AWS states that a request that AWS denies might succeed in its emulator. HomeCloud [refuses it with `AccessDenied`](/test-iam-policies-locally/), within the policy features it supports.
- **More than one person uses it.** Everyone gets their own user, keys and permissions, and CloudTrail shows who did what.
- **You want to see things.** The console shows resources, metrics and logs.

Neither one replaces a final test on AWS itself.
