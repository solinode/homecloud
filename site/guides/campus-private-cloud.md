---
{
 "title": "A private cloud for a college or campus · HomeCloud",
 "h1": "A private cloud for a college or campus",
 "description": "Host student projects, department tools and AWS labs on a campus server: one login per student, no cloud bills, and it works on the internal network.",
 "eyebrow": "Colleges and campus",
 "group": "run",
 "order": 3.5,
 "card": "Student projects, department tools and AWS labs on hardware the college owns.",
 "lead": "Students need somewhere to run things: a database for a project, a site for a club, a place to practice cloud skills. HomeCloud lets a department offer that from one server, with no payment cards and no surprise bills.",
 "faq": [
  [
   "How many students can one server handle?",
   "It depends on what they run. Calls to S3, IAM, SQS and DynamoDB are light. Each database, function environment and instance is a container with its own memory. Start with one class, watch the memory, and grow from there."
  ],
  [
   "Does it work without internet access?",
   "Yes, once the container images are on the server. Run each exercise once while it is online. After that the console, the API and those services work on the internal network alone."
  ],
  [
   "Can students sign in with their college account?",
   "Not yet. There is no LDAP, SAML or SSO. You create users with a script, as shown on this page."
  ],
  [
   "Can several departments share one installation?",
   "They would share one account, so separate them with groups and name prefixes. For a stronger separation, give each department its own server or virtual machine with its own HomeCloud."
  ]
 ],
 "updated": "2026-12-26",
 "home": true
}
---
## What a campus can use it for

| Who | What they do with it |
|---|---|
| **Students** | Host a project's database, API and files. Learn the real AWS CLI, `boto3` and Terraform. |
| **Instructors** | Run cloud, networking and DevOps labs that reset in minutes. See the [teaching guide](/teach-aws-without-aws-account/). |
| **Research groups** | Share datasets and databases per project. See the [research lab guide](/research-lab-cloud/). |
| **Clubs and hackathons** | Give every team a bucket, a database and keys for the weekend. |
| **IT staff** | Run small internal tools with backups, metrics and an audit trail. |

## Start with one server

A retired desktop or a virtual machine with 16 GB of memory is enough for a pilot. Install HomeCloud as described in [Install on a server](/docs/install-server/), and make it reachable on the campus network only:

```sh
homecloud serve --addr 0.0.0.0:8443 --public-host cloud.cs.example.edu --tls-self-signed
```

If your IT department can issue a certificate, use it with `--tls-cert` and `--tls-key`, and browsers will not show a warning.

## Give each student a space of their own

One policy can serve everyone. `${aws:username}` is replaced by the name of whoever is calling, so each student gets a private corner:

```json student.json
{
  "Version": "2012-10-17",
  "Statement": [
    { "Effect": "Allow", "Action": "s3:ListAllMyBuckets", "Resource": "*" },
    { "Effect": "Allow", "Action": "s3:*",
      "Resource": ["arn:aws:s3:::${aws:username}-*", "arn:aws:s3:::${aws:username}-*/*"] },
    { "Effect": "Allow", "Action": "dynamodb:*",
      "Resource": "arn:aws:dynamodb:*:*:table/${aws:username}-*" }
  ]
}
```

```sh create the class
homecloud iam create-policy Student --document @student.json
while read -r name; do
  pw=$(openssl rand -base64 12)
  homecloud iam create-user "$name" --password "$pw" --policy Student
  echo "$name $pw" >> logins.txt
done < students.txt
```

Keep `logins.txt` private, and hand out each line separately. At the end of the term, `homecloud iam delete-user` removes an account.

## Run it responsibly

- **Set expectations.** It is a lab service on one machine, not the college's production hosting. Tell students to keep their code in Git.
- **Watch capacity.** There are no quotas per user yet. Let students use storage and tables freely, and create databases and instances for them on request.
- **Limit administrators.** Whoever administers HomeCloud controls the server under it. Students get IAM users, never the root password or a shell on the host.
- **Block access to other campus systems.** Set `HOMECLOUD_DENY_PRIVATE_TARGETS=1` for the service, so that webhooks and HTTP integrations cannot reach private addresses.
- **Back up every night** with `homecloud backup`, and store the archive somewhere safe. It contains the key that decrypts stored secrets.

## Why not use AWS directly?

Often you should do both. AWS is the real thing, and students should see it before they graduate. But it needs an account and usually a payment card per student, a forgotten resource can cost money, and it needs internet access. A campus server removes those obstacles for daily practice, and the commands students learn are the same.

HomeCloud covers about 30 services. EKS, Kinesis, Athena and several others are missing, and there is one region. Check the [compatibility reference](/docs/aws-compat/) against your syllabus first.
