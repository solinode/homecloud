---
{
 "title": "Run DynamoDB locally, with streams, IAM and a console",
 "h1": "Run DynamoDB locally",
 "description": "A local DynamoDB with secondary indexes, transactions, PartiQL, TTL and streams that trigger Lambda, plus IAM checks and a table browser.",
 "eyebrow": "Guide · DynamoDB",
 "group": "build",
 "order": 25,
 "home": true,
 "card": "Indexes, transactions, PartiQL, TTL, and streams that trigger functions.",
 "lead": "If all you need is a table for unit tests, DynamoDB Local from AWS does the job. HomeCloud helps when the table is part of something larger: a stream that triggers a function, a role with limited access, or a console to look at the data.",
 "faq": [
  [
   "Should I use DynamoDB Local instead?",
   "For a single table in unit tests, often yes: it is made by AWS and it is small. It does not run your Lambda triggers or check IAM policies, though."
  ],
  [
   "Does it throttle like DynamoDB?",
   "No. Capacity settings are accepted and not applied, so load tests here say nothing about throttling or cost on AWS."
  ]
 ],
 "updated": "2026-12-26"
}
---
## Create a table

```sh
eval "$(homecloud aws-env)"
export AWS_DEFAULT_REGION=$AWS_REGION      # some boto3 versions read only this one

aws dynamodb create-table --table-name orders --billing-mode PAY_PER_REQUEST \
  --attribute-definitions AttributeName=customer,AttributeType=S \
      AttributeName=placed_at,AttributeType=S AttributeName=status,AttributeType=S \
  --key-schema AttributeName=customer,KeyType=HASH AttributeName=placed_at,KeyType=RANGE \
  --global-secondary-indexes 'IndexName=by-status,KeySchema=[{AttributeName=status,KeyType=HASH},{AttributeName=placed_at,KeyType=RANGE}],Projection={ProjectionType=ALL}'
```

## Use it from Python

```py app.py
import boto3
from boto3.dynamodb.conditions import Key
from botocore.exceptions import ClientError

orders = boto3.resource("dynamodb").Table("orders")
orders.put_item(Item={"customer": "ana", "placed_at": "2026-12-01", "status": "open", "total": 42})
orders.put_item(Item={"customer": "ana", "placed_at": "2026-12-09", "status": "shipped", "total": 17})

december = Key("customer").eq("ana") & Key("placed_at").begins_with("2026-12")
print(orders.query(KeyConditionExpression=december)["Count"])                      # 2

is_open = Key("status").eq("open")
print(orders.query(IndexName="by-status", KeyConditionExpression=is_open)["Items"][0]["total"])  # 42

try:                                       # conditional writes fail as they do on AWS
    orders.put_item(Item={"customer": "ana", "placed_at": "2026-12-01"},
                    ConditionExpression="attribute_not_exists(customer)")
except ClientError as e:
    print(e.response["Error"]["Code"])     # ConditionalCheckFailedException
```

The code has no local settings in it. The endpoint and keys come from the environment, so the same file runs on AWS.

## Query it with SQL

```sh
aws dynamodb execute-statement \
  --statement "SELECT placed_at, total FROM orders WHERE customer='ana'"
```

## Trigger a function from a stream

Turn on the stream, then connect a function to it, as on AWS:

```sh
aws dynamodb update-table --table-name orders \
  --stream-specification StreamEnabled=true,StreamViewType=NEW_AND_OLD_IMAGES
aws lambda create-event-source-mapping --function-name on-order --starting-position LATEST \
  --event-source-arn "$(aws dynamodb describe-table --table-name orders --query Table.LatestStreamArn --output text)"
```

To create the function itself, follow [Test AWS Lambda locally](/test-aws-lambda-locally/).

## What is different from AWS

- Capacity is not metered, so nothing is throttled.
- There is one region, so global tables are not available.
- Contributor Insights settings are stored, but no reports are produced.
