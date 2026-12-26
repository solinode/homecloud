---
{
 "title": "Test IAM policies locally, with real AccessDenied · HomeCloud",
 "h1": "Test IAM policies locally",
 "description": "Check IAM users, roles and bucket policies on your own machine: allowed calls work, the rest return AccessDenied, and CloudTrail shows what was tried.",
 "eyebrow": "Guide · IAM",
 "group": "build",
 "order": 21,
 "card": "Allowed calls work, the rest return AccessDenied, and CloudTrail shows why.",
 "lead": "A missing permission usually shows up after you deploy. HomeCloud checks IAM policies on every call, so you can find it on your own machine first.",
 "faq": [
  [
   "Is this the same as testing on AWS?",
   "No. It is a good first check and not a security audit. HomeCloud supports a documented subset of condition keys and operators, and it has one account, so cross-account access and organization policies cannot be tested. Confirm anything security-critical on AWS."
  ],
  [
   "Can I turn IAM off?",
   "No. Every request must be signed with a real key and is checked. The root key that <code>homecloud aws-env</code> prints is allowed to do everything, much like root on AWS."
  ]
 ],
 "updated": "2026-12-26",
 "home": true
}
---
## See a policy say no

Start HomeCloud and point the AWS CLI at it:

```sh
homecloud serve                       # in one terminal
eval "$(homecloud aws-env)"           # in another
```

Create a bucket, and a user who may only read from it:

```json reader.json
{
  "Version": "2012-10-17",
  "Statement": [
    { "Effect": "Allow",
      "Action": ["s3:GetObject", "s3:ListBucket"],
      "Resource": ["arn:aws:s3:::reports", "arn:aws:s3:::reports/*"] }
  ]
}
```

```sh
aws s3 mb s3://reports
echo q4 > report.csv && aws s3 cp report.csv s3://reports/

aws iam create-user --user-name reader
aws iam put-user-policy --user-name reader --policy-name read-reports --policy-document file://reader.json
aws iam create-access-key --user-name reader
```

Export the new key in another terminal and try three things:

```sh as the reader user
aws s3 cp s3://reports/report.csv -            # q4
aws s3 cp report.csv s3://reports/new.csv      # AccessDenied: s3:PutObject
aws sqs create-queue --queue-name x            # AccessDenied: sqs:CreateQueue
```

The error names the user, the action and the resource, so you know exactly what to add:

```text
An error occurred (AccessDenied) when calling the CreateQueue operation:
User: arn:aws:iam::836708027506:user/reader is not authorized to perform:
sqs:CreateQueue on resource: arn:aws:sqs:us-east-1:836708027506:x
```

## Ask without trying

The policy simulator answers for any user and action:

```sh
aws iam simulate-principal-policy \
  --policy-source-arn "$(aws iam get-user --user-name reader --query User.Arn --output text)" \
  --action-names s3:GetObject s3:PutObject \
  --resource-arns arn:aws:s3:::reports/report.csv \
  --query 'EvaluationResults[].[EvalActionName,EvalDecision]' --output table
```

```text
|  s3:GetObject |  allowed       |
|  s3:PutObject |  implicitDeny  |
```

## Find the permissions your code needs

Run your tests as a user with few permissions, then list the calls that were refused:

```sh
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=Username,AttributeValue=reader \
  --query 'Events[].CloudTrailEvent' --output text | tr '\t' '\n' | grep AccessDenied
```

Add what is missing, and run them again. You end up with a policy that contains what the code uses and no more.

## What is checked

- **Identity policies**: managed, inline and group policies, permissions boundaries, and roles through `sts:AssumeRole`.
- **Resource policies**: S3 bucket policies, SQS queue policies, SNS topic policies and KMS key policies. An explicit `Deny` always wins.
- **`iam:PassRole`**, when you give a role to a function, task or instance.
- **Conditions** such as `aws:SourceIp`, `aws:PrincipalTag`, `s3:prefix` and `aws:SecureTransport`. The [full list](/docs/aws-compat/#policies-and-authorization) is in the reference.
- **Execution roles.** A Lambda function runs with its role's credentials, so a missing permission fails inside the function too.

## Put it in a test

```py test_permissions.py
import boto3, pytest
from botocore.exceptions import ClientError

def test_reader_cannot_write(reader_keys):
    s3 = boto3.client("s3", region_name="us-east-1", **reader_keys)
    with pytest.raises(ClientError) as e:
        s3.put_object(Bucket="reports", Key="new.csv", Body=b"x")
    assert e.value.response["Error"]["Code"] == "AccessDenied"
```

`reader_keys` holds `aws_access_key_id` and `aws_secret_access_key`, and `AWS_ENDPOINT_URL` comes from the environment. To run this on every push, see [AWS integration tests in CI](/aws-integration-tests-ci/).
