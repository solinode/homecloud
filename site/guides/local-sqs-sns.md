---
{
 "title": "Run SQS and SNS locally with dead-letter queues · HomeCloud",
 "h1": "Run SQS and SNS locally",
 "description": "Test queues, topics, filter policies, retries and dead-letter queues on your own machine with the AWS CLI. FIFO queues and Lambda triggers work too.",
 "eyebrow": "Guide · Messaging",
 "group": "build",
 "order": 26,
 "home": false,
 "card": "Fan-out, filter policies, retries and dead-letter queues you can watch happen.",
 "lead": "Messaging code fails in the details: a filter that matches nothing, a message that is retried forever, a queue policy that blocks the topic. This page builds a small fan-out and lets you watch each of those.",
 "faq": [
  [
   "Do email and SMS subscriptions work?",
   "No messages are sent to the outside. Email subscriptions can be created, and the messages go to the server log."
  ],
  [
   "Are FIFO queues supported?",
   "Yes: FIFO queues and topics, with message groups and deduplication."
  ]
 ],
 "updated": "2026-12-26"
}
---
## A topic, a queue and a dead-letter queue

```sh
eval "$(homecloud aws-env)"
TOPIC=$(aws sns create-topic --name orders --query TopicArn --output text)
DLQ=$(aws sqs create-queue --queue-name billing-dlq --query QueueUrl --output text)
DLQ_ARN=$(aws sqs get-queue-attributes --queue-url "$DLQ" --attribute-names QueueArn \
  --query Attributes.QueueArn --output text)
```

The queue hides a received message for 2 seconds, and gives up on it after two attempts:

```sh
cat > queue.json <<EOF
{ "VisibilityTimeout": "2",
  "RedrivePolicy": "{\"deadLetterTargetArn\":\"$DLQ_ARN\",\"maxReceiveCount\":\"2\"}" }
EOF
Q=$(aws sqs create-queue --queue-name billing --attributes file://queue.json --query QueueUrl --output text)
Q_ARN=$(aws sqs get-queue-attributes --queue-url "$Q" --attribute-names QueueArn \
  --query Attributes.QueueArn --output text)
```

## Subscribe with a filter

Billing only wants paid orders:

```sh
aws sns subscribe --topic-arn "$TOPIC" --protocol sqs --notification-endpoint "$Q_ARN" \
  --attributes '{"RawMessageDelivery":"true","FilterPolicy":"{\"type\":[\"paid\"]}"}'

aws sns publish --topic-arn "$TOPIC" --message '{"id":1}' \
  --message-attributes '{"type":{"DataType":"String","StringValue":"paid"}}'
aws sns publish --topic-arn "$TOPIC" --message '{"id":2}' \
  --message-attributes '{"type":{"DataType":"String","StringValue":"draft"}}'
```

## Watch a message fail

Receive the message without deleting it, as a crashing consumer would:

```sh
for i in 1 2 3; do
  aws sqs receive-message --queue-url "$Q" --wait-time-seconds 1 --query 'Messages[].Body' --output text
  sleep 2
done
```

```text output
{"id":1}
{"id":1}
None
```

Order 2 never arrives, because the filter dropped it. Order 1 arrives twice and then disappears. It is now in the dead-letter queue:

```sh
aws sqs receive-message --queue-url "$DLQ" --query 'Messages[].Body' --output text     # {"id":1}
```

You can also see both queues, their depth and their metrics in the console.

## Go further

- **Trigger a function** from the queue with an event source mapping, as in [Test AWS Lambda locally](/test-aws-lambda-locally/).
- **Test the policy.** A queue that has a policy must allow `sns.amazonaws.com`, or deliveries are refused.
- **Route events** with EventBridge rules, or run something on a schedule with EventBridge Scheduler.

One difference to remember: on AWS, a queue without any policy does not accept messages from SNS. HomeCloud accepts them, because the subscription was authorized when you created it. Add the queue policy anyway, so that your setup also works on AWS.
