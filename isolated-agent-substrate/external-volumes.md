# Agent Workspaces That Outlive Their Worker

An Actor's process runs on a worker Pod, and that Pod can disappear. Snapshots carry the Actor's memory, root filesystem, and `durableDir` volumes to the next worker. An **external volume** is different. Substrate provisions a CSI volume for the Actor through the CSI driver, and the data lives in the storage system, never in a snapshot. Whichever worker the Actor resumes on mounts the same volume.

This lab runs a small agent as an Actor named `schrodingers-cat`, with an NFS-backed external volume mounted at `/workspace`:

1. **Prepare Substrate.** Turn on the `ExternalVolumes` preview gate and install the demo NFS CSI driver.
2. **Write to the volume.** Send the agent a prompt. It asks Claude and saves the answer to `/workspace/answer.md`.
3. **Replace the worker.** Suspend the Actor, delete its worker Pod, and resume it on the replacement.
4. **Read it back.** The answer comes back from the Actor and straight from the NFS server, with the same SHA-256.

```text
 step 5   POST /prompt ─▶ first resume provisions the volume ─▶ answer.md on NFS
                                                                 (volume V, sha256 H, pod P1)
 step 6   suspend --mode=sync ─▶ delete pod P1 ─▶ replacement pod P2 ─▶ resume
          GET /answer            ─▶ volume V, sha256 H, pod P2
          sha256sum on NFS server ─▶ sha256 H
```

What it demonstrates:

- **The volume is provisioned on the Actor's first resume** and recorded as an `ExternalVolume` in the atespace, with the CSI volume ID and the Actor that owns it.
- **It survives worker replacement.** Same volume ID, same answer and hash, different worker Pod UID.
- **Snapshots work as usual.** The template uses Substrate's default snapshot settings: memory snapshots and a golden snapshot. The only difference is the external volume, which no snapshot contains. Reading the file on the NFS server shows that.
- **The volume belongs to the Actor.** Deleting the Actor deletes the volume and its directory on the NFS server. You see this in [Clean up](#clean-up).

> **Status:** External volumes are a **preview** feature, and the APIs here (`CsiDriver`, `ExternalVolumeClass`, `ExternalVolume`) are only on Substrate's `main` branch, not in a release. Commands target `agent-substrate/substrate` commit **`30ee07cfb`**. Steps 3 to 6 were run on AKS against a source build of that commit. The kind install changes in Step 1 and Clean up have not been run end to end.

## Versions

| Component | Version | Notes |
| --- | --- | --- |
| Agent Substrate | `main` at `30ee07cfb` | Built from source with `--preview=ExternalVolumes` |
| `kubectl-ate` | Same commit | Older CLIs, including the `v1.0.0` binary, have no `csi-driver` or `external-volume-class` commands |
| Kubernetes | 1.37 or later | Serves `certificates.k8s.io/v1` PodCertificateRequest and ClusterTrustBundle |
| NFS CSI driver | `csi-driver-nfs` `v4.13.4` | Installed by `ate-setup setup csi nfs` in Step 1 |
| Agent image | Built in this lab | Source: [`isolated-agent-substrate/workspace-agent/`](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/tree/main/isolated-agent-substrate/workspace-agent) |
| Model | `claude-sonnet-5` | Set `CLAUDE_MODEL` in the template's `env` to use another |

## Prerequisites

- A fresh kind cluster set up with [Install Agent Substrate (Standalone)](installation.md), with the changes in Step 1 below. The `atenet-client` allowlist entry from that install is what lets `kubectl ate proxy actor` reach the Actor.
- Linux nodes whose kernel provides `nfsd`, for the demo NFS server. Step 1 checks this.
- Docker with Buildx, `curl`, `jq`, [`yq`](https://github.com/mikefarah/yq) v4, and an Anthropic API key.
- A clone of this repository (`Agentic-AI-The-Hard-Way`). Step 2 builds the agent image from its [`isolated-agent-substrate/workspace-agent/`](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/tree/main/isolated-agent-substrate/workspace-agent) folder.
- **Bash** in a terminal in the **root of this repository**, except Step 1, which runs in the Substrate clone. Later steps use shell variables from earlier ones, so run Steps 2 to 6 in the same shell. On macOS, run `bash` first, because the default shell is zsh. You need a second terminal for the proxy.

## Step 1: Install Substrate with external volumes

Follow [Install Agent Substrate (Standalone)](installation.md) Steps 1 to 4, with two changes. In Step 1, clone Substrate at commit `30ee07cfb`, not `v1.0.0`:

```bash
git clone https://github.com/agent-substrate/substrate.git
cd substrate
git checkout 30ee07cfb
```

In Step 3, add `--preview=ExternalVolumes` to the install:

```bash
export ATE_INSTALL_KIND=true

go run ./cmd/ate-setup deploy ate-system \
  --credential-provider='{"name":"k8s.io"}' \
  --ingress-allowed-spiffe-ids=spiffe://cluster.local/ns/ate-system/sa/atenet-client,spiffe://cluster.local/ns/ate-lab/sa/router-client \
  --preview=ExternalVolumes
```

Step 4's `go install ./cmd/kubectl-ate` then builds the CLI from this commit. Check that it has the volume commands:

```bash
kubectl ate get external-volume-class --help
```

Still in the Substrate clone, install the demo NFS CSI driver and the counter demo. The counter demo's worker image is reused in Step 2:

```bash
go run ./cmd/ate-setup setup csi nfs
go run ./cmd/ate-setup deploy demo counter
```

`setup csi nfs` deploys an NFS server in `default` and the NFS CSI driver in `kube-system`, and registers the driver with Substrate as the `CsiDriver` `csi-nfs`. The NFS server keeps its data in an `emptyDir`, so leave its Pod running for the whole lab.

```bash
kubectl ate get csi-driver csi-nfs
kubectl -n default rollout status deployment/nfs-server --timeout=2m
```

The NFS server Pod can report ready even when the NFS service inside it didn't start, because its startup script doesn't check the result. Check that the kernel NFS server has threads and is registered on port 2049:

```bash
kubectl -n default exec deploy/nfs-server -- cat /proc/fs/nfsd/threads
kubectl -n default exec deploy/nfs-server -- sh -c 'rpcinfo -p | grep nfs'
```

The first command should print a number above `0`, and the second should list `nfs`. If it prints `0` and lists no `nfs`, start the NFS service, then run both checks again:

```bash
kubectl -n default exec deploy/nfs-server -- /usr/sbin/rpc.nfsd -G 10 -V 3 8
```

Without it, provisioning the Actor's volume hangs, and the first request in Step 5 fails with a `504`, then `500`s.

## Step 2: Get the images

From the root of this repository, reuse the worker image the counter demo resolved:

```bash
export WORKER_IMAGE=$(kubectl get workerpool counter -n ate-demo-counter -o jsonpath='{.spec.workerImage}')
echo "${WORKER_IMAGE}"
```

The agent's source is in this repository, in [`isolated-agent-substrate/workspace-agent/`](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/tree/main/isolated-agent-substrate/workspace-agent):

| File | What it is |
| --- | --- |
| `main.go` | The agent: the HTTP endpoints, the Claude call, and reading and writing `/workspace/answer.md` |
| `main_test.go` | Unit tests against a fake Anthropic API. Run them with `go test ./...` from that folder |
| `Dockerfile` | Builds a static binary, then copies it onto a distroless base that runs as UID `1000`, GID `500` |
| `go.mod`, `go.sum` | The Go module and its pinned dependencies, including the Anthropic Go SDK |

Build and push the agent. The build reads that folder, so run it from the root of your clone of this repository. Set `PLATFORM` to your worker nodes' architecture: `linux/arm64` for kind on Apple Silicon, `linux/amd64` for most cloud nodes.

```bash
export PLATFORM=linux/arm64
export AGENT_TAG=localhost:5001/workspace-agent:demo

build_metadata=$(mktemp)
docker buildx build --platform "${PLATFORM}" --push -t "${AGENT_TAG}" \
  --metadata-file "$build_metadata" isolated-agent-substrate/workspace-agent &&
  digest=$(jq -er '."containerimage.digest"' "$build_metadata") &&
  export AGENT_IMAGE="${AGENT_TAG%:*}@$digest"
rm -f "$build_metadata"
echo "${AGENT_IMAGE}"
```

Substrate only accepts template images pinned by digest, so `AGENT_IMAGE` uses the digest the push recorded.

The agent is a small Go program on a distroless base, running as UID `1000`, GID `500`:

| Endpoint | What it does |
| --- | --- |
| `POST /prompt` | Sends `{"prompt": "..."}` to Claude and writes the answer to `/workspace/answer.md` |
| `GET /answer` | Reads `/workspace/answer.md` back and returns it with its SHA-256 |
| `GET /readyz` | The wakeup probe. Returns the Actor's name, UID, and GID |

It sends `x-api-key: placeholder` to Anthropic. The egress gateway swaps in the real key, so the key never enters the Actor.

## Step 3: Deploy the pool, volume class, and template

One worker in its own namespace and atespace:

```bash
kubectl apply -f - <<EOF
apiVersion: v1
kind: Namespace
metadata:
  name: ate-demo-workspace
---
apiVersion: ate.dev/v1
kind: WorkerPool
metadata:
  name: workspace
  namespace: ate-demo-workspace
  labels:
    workload: ate-demo-workspace
spec:
  replicas: 1
  workerImage: ${WORKER_IMAGE}
  sandboxClasses:
  - name: gvisor
  template:
    resources:
      requests:
        cpu: 250m
        memory: 2Gi
      limits:
        cpu: "1"
        memory: 2Gi
EOF

kubectl ate create atespace ate-demo-workspace
kubectl wait -n ate-demo-workspace --for=jsonpath='{.status.readyReplicas}'=1 workerpool/workspace --timeout=5m
```

The `ExternalVolumeClass` tells Substrate how to provision volumes: which `CsiDriver` to call, and the parameters to pass to its `CreateVolume`. It's global and can't be changed after it's created. `onDelete: delete` makes the NFS driver remove an Actor's directory when its volume is deleted:

```bash
kubectl ate --preview create external-volume-class -f - <<'EOF'
metadata:
  name: workspace-nfs
csi:
  csiDriver:
    name: csi-nfs
  parameters:
    server: nfs-server.default.svc.cluster.local
    share: /
    onDelete: delete
  mountOptions:
  - nfsvers=4.1
EOF
```

The template mounts two volumes:

- `workspace` is the external volume. `external.template` provisions one per Actor from `workspace-nfs`.
- `system-info` gives the agent two files. `name` holds the Actor's name. `trust-bundle.pem` holds the egress gateway's CA: the gateway terminates TLS for `api.anthropic.com` to swap in the key, and `SSL_CERT_FILE` makes Go trust it.

It leaves `snapshotConfig` unset, so snapshots use Substrate's defaults. Creating a template with an external volume needs `--preview`:

```bash
kubectl ate --preview create actor-template -f - <<EOF
metadata:
  atespace: ate-demo-workspace
  name: workspace
workerSelector:
  matchLabels:
    workload: ate-demo-workspace
resources:
  limits:
    cpuMillicores: 1000
    memoryBytes: 1073741824
containers:
- name: agent
  image: ${AGENT_IMAGE}
  env:
  - name: SSL_CERT_FILE
    value: /run/ate-lab/trust-bundle.pem
  wakeupProbe:
    timeoutSeconds: 30
    httpGet:
      path: /readyz
      port: 8080
  volumeMounts:
  - name: workspace
    mountPath: /workspace
  - name: system-info
    mountPath: /run/ate-lab
volumes:
- name: workspace
  external:
    template:
      capacityBytes: "1073741824"
      externalVolumeClass:
        name: workspace-nfs
- name: system-info
  systemInfo:
    dataSources:
    - actorMetadata:
        items:
        - field: ACTOR_METADATA_FIELD_NAME
          path: name
    - trustBundle:
        names: [egress-mitm.ate.dev, system-roots.ate.dev]
        path: trust-bundle.pem
EOF
```

Substrate builds the template's golden snapshot in the background. The `GOLDEN TAG` column fills in when it's ready:

```bash
kubectl ate get actor-templates -a ate-demo-workspace
```

## Step 4: Give the Actor Anthropic access and create it

Store the API key in the lab namespace. `read -rs` keeps it out of your shell history, and piping it to `--from-file` keeps it out of the process list:

```bash
printf 'Anthropic API key: '
read -rs anthropic_key
printf '\n'
printf '%s' "$anthropic_key" | kubectl -n ate-demo-workspace create secret generic anthropic \
  --from-file=api-key=/dev/stdin
unset anthropic_key
kubectl -n ate-demo-workspace label secret anthropic lab=ate-demo-workspace
```

The credential provider is default-deny: no Actor can use any Secret until its namespace policy grants it. Add a grant for atespace `ate-demo-workspace`, limited to Secrets in namespace `ate-demo-workspace` with the label `lab=ate-demo-workspace`. This keeps any existing grants and is safe to run twice:

```bash
policy=$(kubectl -n ate-system get configmap k8s-credential-provider-namespace-policy \
  -o jsonpath='{.data.namespace-policy\.yaml}' |
  yq '.policies = ((.policies // []) + [{"atespace": "ate-demo-workspace", "allowedNamespaces": ["ate-demo-workspace"], "secretSelector": {"matchLabels": {"lab": "ate-demo-workspace"}}}] | unique_by(.atespace))') &&
kubectl -n ate-system patch configmap k8s-credential-provider-namespace-policy --type merge \
  -p "$(jq -n --arg p "$policy" '{data: {"namespace-policy.yaml": $p}}')"
```

The provider reloads the ConfigMap once Kubernetes propagates it, which can take a minute. On a Helm install, set the grant in the chart's `credentialProvider.namespacePolicies` value instead, because `helm upgrade` resets this ConfigMap.

Create the Actor and its egress policy. The policy allows only `api.anthropic.com`, and replaces the placeholder `x-api-key` with the key from the Secret:

```bash
kubectl ate --preview create actor schrodingers-cat -a ate-demo-workspace --template workspace &&
kubectl ate create egress-policy schrodingers-cat -a ate-demo-workspace -f - <<'EOF'
rules:
- https:
    hostnames: [api.anthropic.com]
    effects:
      replaceHeaders:
      - header: x-api-key
        credentialUri: ate-secret://k8s.io/default/ate-demo-workspace/anthropic/api-key
EOF
kubectl ate get actor schrodingers-cat -a ate-demo-workspace
```

The Actor starts suspended, and it has no volume yet.

In a **second terminal**, start the proxy and leave it running:

```bash
kubectl ate proxy actor schrodingers-cat 8081:8080 -a ate-demo-workspace
```

## Step 5: Write to the volume

The first request wakes the Actor. Substrate provisions its volume on that first resume, so it can take a while, and `curl --retry` covers a slow start. Keep the response:

```bash
space=ate-demo-workspace
url=http://127.0.0.1:8081

before=$(curl -fsS --retry 5 --retry-delay 1 -X POST "$url/prompt" \
  -H 'Content-Type: application/json' \
  -d '{"prompt": "Explain the Schrodinger cat thought experiment in two sentences."}' | jq -ceS .)
jq . <<<"$before"
```

`path` is the file on the external volume, and `uid` and `gid` are `1000` and `500`: a non-root process wrote it. If the request fails, check the NFS server (Step 1) and the Actor's logs with `kubectl ate logs actor schrodingers-cat -a "$space" --source containers`.

The volume now exists. Note its `VOLUME ID`:

```bash
kubectl ate get external-volumes -a "$space"
```

## Step 6: Replace the worker and read it back

Save the Actor's worker assignment while it's running, because a suspended Actor has none. Then suspend it and wait for the snapshot upload:

```bash
assignment=$(kubectl ate get actor schrodingers-cat -a "$space" -o json | jq -ce --arg space "$space" '
  .status | select(.state == "ACTOR_STATE_RUNNING")
  | .workerAssignment | select(.workerNamespace == $space)
')
kubectl ate suspend actor schrodingers-cat -a "$space" --mode=sync
kubectl ate get actor schrodingers-cat -a "$space"
```

Keep the proxy idle while the Actor is suspended, because a request through it wakes the Actor.

Delete the worker Pod. Before deleting, confirm the Pod still has the saved UID and belongs to the pool, so the command can't hit the wrong Pod. Then wait for the replacement:

```bash
pod=$(jq -er '.workerPod' <<<"$assignment")
old_uid=$(jq -er '.workerPodUid' <<<"$assignment")

kubectl get pod "$pod" -n "$space" -o json | jq -e --arg uid "$old_uid" '
  .metadata.uid == $uid and .metadata.labels["ate.dev/worker-pool"] == "workspace"
' &&
kubectl delete pod "$pod" -n "$space" --timeout=5m &&
kubectl wait -n "$space" --for=condition=Ready pod -l ate.dev/worker-pool=workspace --timeout=5m
```

Resume the Actor on the replacement worker and read the answer back:

```bash
kubectl ate resume actor schrodingers-cat -a "$space"
after=$(curl -fsS --retry 5 --retry-delay 1 "$url/answer" | jq -ceS .)
new_uid=$(kubectl ate get actor schrodingers-cat -a "$space" -o json | jq -er '
  .status | select(.state == "ACTOR_STATE_RUNNING") | .workerAssignment.workerPodUid
')

kubectl ate get external-volumes -a "$space"
printf 'Before: %s\nAfter:  %s\n' "$(jq -r .sha256 <<<"$before")" "$(jq -r .sha256 <<<"$after")"
printf 'Old pod UID: %s\nNew pod UID: %s\n' "$old_uid" "$new_uid"
[[ "$(jq -r .answer <<<"$before")" == "$(jq -r .answer <<<"$after")" &&
   "$(jq -r .sha256 <<<"$before")" == "$(jq -r .sha256 <<<"$after")" &&
   -n "$old_uid" && -n "$new_uid" && "$new_uid" != "$old_uid" ]] &&
  printf 'Verified: same answer on the same volume, on a replacement worker.\n'
```

The Actor resumed from a memory snapshot. To show the answer lives on the volume and not in that snapshot, read the file on the NFS server directly. The NFS driver records the Actor's directory on the server as `subdir` in the volume's context:

```bash
subdir=$(kubectl ate get external-volumes -a "$space" -o json | jq -er '
  .externalVolumes[] | select(.status.ownerActor.name == "schrodingers-cat")
  | .status.csi.volumeContext | to_entries[] | select((.key | ascii_downcase) == "subdir")
  | .value | select(test("^[a-zA-Z0-9][a-zA-Z0-9._-]*$"))
')
kubectl -n default exec deploy/nfs-server -- cat "/exports/$subdir/answer.md"
kubectl -n default exec deploy/nfs-server -- sha256sum "/exports/$subdir/answer.md"
```

What you should see:

- The same `VOLUME ID` as in Step 5.
- The same answer and SHA-256 from the Actor, and the same SHA-256 from the file on the NFS server.
- A different worker Pod UID: a replacement worker, even if it landed on the same node.

## What changes in production

- **External volumes are a preview feature.** Their APIs only exist on `main` and may change before a release. Pin the Substrate commit you test against.
- **A volume lives exactly as long as its Actor.** You can't attach an existing volume to a new Actor or share one between Actors yet. That's in progress upstream as [shared volumes](https://github.com/agent-substrate/substrate/pull/2567).
- **Substrate calls the CSI controller itself.** There are no PersistentVolumes or PersistentVolumeClaims. `ate-api-server` dials the driver's controller over gRPC, so the controller needs a Service it can reach, ideally behind an mTLS proxy. A driver whose controller you can't run in the cluster can't be used. See the upstream [CSI deployment guide](https://github.com/agent-substrate/substrate/blob/main/docs/guides/csi-deployment.md).
- **The demo NFS server isn't storage.** It keeps data in an `emptyDir`, and its NFS service can fail to start silently. Use real storage behind the CSI driver.

## Clean up

Stop the proxy with Ctrl-C. Delete the Actor first: that deletes its external volume, and the NFS driver removes the Actor's directory. Wait for the volume to disappear:

```bash
kubectl ate delete actor schrodingers-cat -a ate-demo-workspace
for ((attempt=0; attempt<60; attempt++)); do
  [[ "$(kubectl ate get external-volumes -a ate-demo-workspace -o json | jq '.externalVolumes // [] | length')" == 0 ]] && break
  sleep 2
done
kubectl ate get external-volumes -a ate-demo-workspace
```

If you still have `subdir` from Step 6, confirm the directory is gone from the NFS server:

```bash
kubectl -n default exec deploy/nfs-server -- test ! -e "/exports/$subdir" && echo "NFS directory removed"
```

Remove the template, atespace, class, and namespace:

```bash
kubectl ate delete actor-template workspace -a ate-demo-workspace
kubectl ate delete atespace ate-demo-workspace
kubectl ate delete external-volume-class workspace-nfs
kubectl delete namespace ate-demo-workspace
```

Remove the lab's grant from the credential provider, keeping any others:

```bash
policy=$(kubectl -n ate-system get configmap k8s-credential-provider-namespace-policy \
  -o jsonpath='{.data.namespace-policy\.yaml}' |
  yq '.policies = ((.policies // []) | map(select(.atespace != "ate-demo-workspace")))') &&
kubectl -n ate-system patch configmap k8s-credential-provider-namespace-policy --type merge \
  -p "$(jq -n --arg p "$policy" '{data: {"namespace-policy.yaml": $p}}')"
```
