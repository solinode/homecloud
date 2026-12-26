---
{
 "title": "LocalStack alternatives in 2026: AWS emulators compared",
 "h1": "AWS emulators and local clouds compared",
 "description": "LocalStack archived its open-source repository in March 2026. Here is how AWS Emulator, Floci, MiniStack, moto and HomeCloud differ, and which to pick.",
 "eyebrow": "Comparison",
 "group": "compare",
 "order": 41,
 "card": "AWS Emulator, LocalStack, Floci, MiniStack, moto and HomeCloud, by what you need.",
 "lead": "For years the answer to \"how do I run AWS locally\" was LocalStack. In March 2026 its open-source repository was archived, and several projects now fill the gap. They look alike, but they are built for different jobs.",
 "faq": [
  [
   "Is LocalStack still free?",
   "LocalStack offers a free Hobby plan for non-commercial use, with an account. The open-source repository is archived and read-only. Check its pricing page for current terms."
  ],
  [
   "What is the closest drop-in replacement for LocalStack?",
   "Floci and MiniStack both use port 4566 and aim at existing LocalStack setups. HomeCloud uses its own port and real access keys, so moving to it takes a few changes."
  ],
  [
   "Which one enforces IAM?",
   "HomeCloud checks IAM on every call by default. AWS says that its emulator should not be used to test security. For the others, read their current documentation."
  ]
 ],
 "updated": "2026-12-26",
 "home": true
}
---
We maintain HomeCloud, one of the tools on this page. What we say about the others comes from their own repositories and documentation, read on 26 December 2026. All of them move fast, so follow the links before you decide.

## Pick by what you need

| You need | Start with |
|---|---|
| Broad AWS API coverage for tests, maintained by AWS | [AWS Emulator](https://github.com/aws/aws-emulator) |
| To keep an existing LocalStack setup with few changes | [Floci](https://github.com/floci-io/floci) or [MiniStack](https://github.com/ministackorg/ministack) |
| Fast unit tests in Python, without a server | [moto](https://github.com/getmoto/moto) |
| A supported commercial product | [LocalStack](https://www.localstack.cloud/pricing) |
| A cloud that stays up, with users, permissions, a console and backups | [HomeCloud](/homelab-cloud/) |

## What happened to LocalStack

The `localstack/localstack` repository was archived on 23 March 2026. Its README says that development moved to a single unified image, and points to plans that include a free Hobby plan for non-commercial use. LocalStack the product continues. What ended is the open-source community edition.

If your CI depends on it, you can stay and create an account, pin an old image that no longer gets fixes, or move to another tool.

## The tools in a few words

**AWS Emulator** is published by AWS under CC0. It covers many services and publishes fidelity scores. State is in memory, there is no graphical interface, and AWS says not to use it for production or to test security. [Compared with HomeCloud](/homecloud-vs-aws-emulator/).

**Floci** is an MIT-licensed emulator on port 4566, described as a drop-in replacement for LocalStack. It has sister projects for Azure, Google Cloud and Oracle Cloud.

**MiniStack** is an MIT-licensed emulator, also on port 4566, with more than 60 services. It keeps accounts and regions separate, and can start real containers for RDS and ElastiCache.

**moto** is a Python library that replaces AWS calls inside your test process. It starts at once and resets between tests.

**LocalStack** is the most mature commercial option, with wide coverage and support. [Compared with HomeCloud](/homecloud-vs-localstack/).

**HomeCloud** is a self-hosted cloud that speaks the AWS APIs. It covers fewer services, about 30, and runs them on real engines, with IAM on every call, a web console and state on disk.

## Two kinds of tools

The useful question is whether you need an **emulator** or a **server**.

An emulator starts with your tests and forgets everything afterwards. It should be quick to start and cover many APIs. Most of the tools here are emulators, and they are good at it.

A server stays up. Other people log in to it, it holds data you care about, and it needs backups, upgrades and access control. HomeCloud is built as a server that you can also test against, which is why it starts more slowly than an emulator and covers fewer services.

## How to decide

1. List the AWS services and operations your code really calls.
2. Remove every tool that lacks one of them.
3. Run your own test suite against what is left.

Your test suite is a better judge than any comparison page, including this one.
