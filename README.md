# load-simulator

Generate system load on nodes for testing purposes

## Prerequisites
- [ko](https://ko.build/) - A tool for building and deploying Go applications to Kubernetes
- [kubectl](https://kubernetes.io/docs/tasks/tools/) - Command line tool for interacting with Kubernetes clusters
- [kind](https://kind.sigs.k8s.io/) - A tool for running local Kubernetes clusters using Docker container "nodes"

## Deploy to Kubernetes

```bash
KO_DOCKER_REPO=quay.io/kubescape ko apply -B -f config/
```

## Deploy to local kind cluster

```bash
KO_DOCKER_REPO=kind.local ko apply -f config/
```

## DNS load

`dnsRate` sets the number of DNS lookups per second. The lookups cycle through a fixed set of 100 `nip.io` names that
resolve to `192.0.2.0/24`, a range reserved for documentation. The names repeat on purpose: if the cluster reports to a
backend that checks the reputation of each new domain, random names would use up its lookup quota.
