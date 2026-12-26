---
{
 "title": "Run your own cloud at home on one server · HomeCloud",
 "h1": "Run your own cloud at home",
 "description": "Turn a mini PC, old desktop or VPS into a private cloud: storage, databases, functions, VMs, DNS and load balancers, with users, backups and a console.",
 "eyebrow": "Homelab",
 "group": "run",
 "order": 1,
 "card": "One spare machine becomes storage, databases, functions, VMs and a console.",
 "lead": "Most homelabs grow one container at a time, each with its own login, config file and backup plan. HomeCloud puts the common pieces behind one console and one set of users, on one machine you already own.",
 "faq": [
  [
   "What hardware do I need?",
   "2 vCPUs, 4 GB of memory and 30 GB of disk are enough to try it. 4 or more vCPUs, 8 to 16 GB and an SSD are comfortable. Both amd64 and arm64 work."
  ],
  [
   "Does it replace Proxmox?",
   "Not if virtual machines are most of what you run. Proxmox manages VMs and clusters far better. HomeCloud gives you managed services (databases, storage, functions, queues) and can run inside a Proxmox VM."
  ],
  [
   "Do I need to know AWS?",
   "No. The console and the <code>homecloud</code> CLI cover the usual tasks. If you do know AWS, or want to learn it, the same names, tools and policies apply."
  ],
  [
   "Is it free?",
   "Yes. It is AGPL-3.0, every feature is in the open code, and there is no paid tier or account."
  ]
 ],
 "updated": "2026-12-26",
 "home": true
}
---
## What you get on one machine

| You want | You get | What runs it |
|---|---|---|
| File and object storage | S3 buckets with versioning, lifecycle rules and share links | MinIO |
| Databases | PostgreSQL, MySQL, MariaDB, Redis, Valkey | The real engines, one container each |
| Small servers | Instances you can open a shell in, or full virtual machines | Containers, or QEMU with KVM |
| Scheduled jobs and automation | Functions on a schedule, on an upload or on a web request | AWS's Lambda runtime images |
| Internal names and HTTPS | DNS zones, load balancers and certificates | CoreDNS, nginx and a private CA |
| One place to look | Metrics, logs, alarms and a record of who did what | Built into HomeCloud |

Everything is in one web console and one CLI. State stays on disk, so it survives a reboot.

## Install it

On Ubuntu 24.04 or Debian 12 (other systemd distributions work the same way):

```sh
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker "$USER"     # log out and back in
curl -fsSL https://homecloud.drk1rd.com/scripts/install.sh | sh
homecloud doctor                    # checks Docker, memory and ports
```

Start it once so that it can create your account, then install it as a service:

```sh
homecloud serve --addr 0.0.0.0:8443 --public-host homelab.local --tls-self-signed
# copy the root password it prints, then press Ctrl-C
sudo homecloud service install --system
```

Open `https://homelab.local:8443` from another machine on your network. The address, host name and TLS setting are saved, so the service uses them on every start. For remote access, [Tailscale or a reverse proxy](/docs/install-server/#6-expose-it-safely) is safer than opening a port on your router.

## First things worth running

**A database for your apps.** Create it in the console under RDS, or from a terminal:

```sh
eval "$(homecloud aws-env)"
aws rds create-db-instance --db-instance-identifier notes --engine postgres \
  --db-instance-class db.t3.micro --allocated-storage 20 --db-name notes \
  --master-username app --master-user-password 'change-me-please' --publicly-accessible
aws rds wait db-instance-available --db-instance-identifier notes
```

You get a real PostgreSQL with an address, a port, snapshots and metrics. [More on databases](/self-hosted-rds-postgres/).

**A bucket for backups.** Any tool that speaks S3 can use it, such as restic, rclone or Nextcloud's external storage. Give each tool its own user, so one leaked key does not open everything:

```sh
aws s3 mb s3://laptop-backups
homecloud iam create-user restic --policy AmazonS3FullAccess
homecloud iam create-access-key restic      # the secret is shown once
```

**A small Linux server.** Pick an image and a size, then open a shell on it:

```sh
homecloud ec2 images
aws ec2 run-instances --image-id ami-ubuntu-24-04 --instance-type t3.small
homecloud ec2 ls
homecloud ec2 ssh i-0123456789abcdef0       # on the server itself
```

These instances are containers. When you need a separate kernel, use a [virtual machine](/self-hosted-virtual-machines/) instead.

## Keep it healthy

- **Back up** with `homecloud backup`. It saves the state, databases, S3 objects and volumes in one archive. The archive also contains the master key, so encrypt it and copy it off the machine. Instance root disks are not included.
- **Upgrade** with `sudo homecloud upgrade`. It checks the release's signature and takes a backup first, and `--rollback` puts the previous version back.
- **Watch it** with [Prometheus and Grafana](/docs/monitoring/), or the System status page in the console.

## What it will not do

- **It is one machine.** There is no cluster and no failover. If the server is off, your cloud is off.
- **It is not a security boundary between strangers.** Anyone with administrator access to HomeCloud controls the host. Share it with people you trust.
- **It is young.** The first release was in September 2026. Keep backups, and keep the only copy of anything precious somewhere else too.
