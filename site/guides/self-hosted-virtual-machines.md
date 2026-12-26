---
{
 "title": "Run EC2-style virtual machines on your own server · HomeCloud",
 "h1": "EC2-style virtual machines on your own hardware",
 "description": "Launch Ubuntu and Debian VMs, or lighter container instances, on your own server or Mac with the EC2 API: keys, cloud-init, security groups and volumes.",
 "eyebrow": "Virtual machines",
 "group": "run",
 "order": 7,
 "home": false,
 "card": "Ubuntu and Debian VMs, or lighter container instances, through the EC2 API.",
 "lead": "HomeCloud has two kinds of instances. Containers start in a moment and use little memory. Virtual machines have their own kernel and disk. Both are launched, tagged, stopped and firewalled through the same EC2 API.",
 "faq": [
  [
   "Can I use my own ISO or Windows?",
   "No. Virtual machines boot the Ubuntu 24.04 and Debian 12 cloud images. For other systems, Proxmox or plain QEMU is the better tool."
  ],
  [
   "Can I pass through a GPU or USB device?",
   "No, device passthrough is not supported."
  ],
  [
   "Does it work on a Mac?",
   "Yes. On Apple Silicon, install QEMU with <code>brew install qemu</code> and guests run with the Mac's own hardware virtualization. Without QEMU they are emulated, which is slow."
  ]
 ],
 "updated": "2026-12-26"
}
---
## Containers or virtual machines?

| | Container instance | Virtual machine |
|---|---|---|
| Image | `ami-ubuntu-24-04`, `ami-debian-12`, `ami-alpine-3-20` and more | `ami-ubuntu-24-04-vm`, `ami-debian-12-vm` |
| Kernel | Shared with the host | Its own |
| systemd, kernel modules, Docker inside | No | Yes |
| Good for | Quick shells, small services, tests | Anything that expects a real server |

`homecloud ec2 images` lists every image.

## Launch a virtual machine

Hardware acceleration matters. On Linux, check that `/dev/kvm` exists. On a rented VPS, that needs nested virtualization, which many providers do not offer.

```sh
ls -l /dev/kvm
eval "$(homecloud aws-env)"
aws ec2 import-key-pair --key-name me --public-key-material fileb://~/.ssh/id_ed25519.pub

aws ec2 run-instances --image-id ami-ubuntu-24-04-vm --instance-type t3.medium --key-name me \
  --block-device-mappings 'DeviceName=/dev/sda1,Ebs={VolumeSize=20}' \
  --user-data file://setup.yaml
```

`setup.yaml` goes to cloud-init unchanged, as on AWS:

```yaml setup.yaml
#cloud-config
packages: [nginx]
runcmd:
  - systemctl enable --now nginx
```

The first launch downloads the cloud image, about 600 MB. The instance stays `pending` until the guest has booted. `aws ec2 get-console-output` shows the boot log if something goes wrong.

## Day-to-day commands

```sh
homecloud ec2 ls
homecloud ec2 exec i-0123456789abcdef0 -- uptime
aws ec2 stop-instances --instance-ids i-0123456789abcdef0
aws ec2 create-image --instance-id i-0123456789abcdef0 --name golden
```

Security groups are enforced: a port is closed until a rule opens it. Extra volumes, snapshots and tags work too.

## Limits to know about

- One host, so there is no live migration or high availability.
- Attaching or detaching a volume reboots a virtual machine.
- `homecloud backup` does not include the root disks of container instances. Keep data on a volume, or make an image.
- On Ubuntu 24.04 hosts, guests fall back to NAT networking and have no private address of their own ([issue 90](https://github.com/solinode/homecloud/issues/90)).
