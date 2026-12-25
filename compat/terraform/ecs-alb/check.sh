#!/usr/bin/env bash
# The load balancer's published port serves nginx from the Fargate task.
set -euo pipefail
lb=hc-elb-$($TF output -raw alb_name)
port=
for _ in $(seq 1 60); do
  # A new listener recreates the load balancer's container, so its port may not be there yet.
  port=$(docker port "$lb" 80/tcp 2>/dev/null | head -1 | sed 's/.*://') || true
  [ -n "$port" ] || { sleep 3; continue; }
  curl -fsS "http://localhost:$port/" 2>/dev/null | grep -q "Welcome to nginx" && { echo "ecs-alb ok"; exit 0; }
  sleep 3
done
echo "no nginx page behind the load balancer on port ${port:-(not published)}"; exit 1
