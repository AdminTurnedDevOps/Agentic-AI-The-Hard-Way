# Connect a kagent Agent to an MCP Server Running in an Actor

An MCP server doesn't have to run as a Deployment. It can run as its own Agent Substrate Actor, isolated and suspended when idle like any other Actor. This lab runs a small MCP server as an Actor and connects a kagent Agent to it.

A kagent Agent can't call an MCP server that runs as an Actor directly. The only way into an Actor is `atenet-router`, and the router admits a request only when:

- the caller presents an mTLS client certificate whose SPIFFE ID is on the router's allowlist, and
- the request carries `ate-target-actor: <atespace>/<actor>`.

A `RemoteMCPServer` accepts a URL and request headers. It has no setting for the router's mTLS client certificate. A small frontend proxy fills the gap: it uses its own pod certificate and sets the Actor target before forwarding MCP requests. It runs as a Kubernetes Deployment and ClusterIP Service.

```text
Agent Actor ──▶ atenet-egress ──▶ mcp-frontend Service ──mTLS + ate-target-actor──▶ atenet-router ──▶ MCP Actor (mcp/testmcp-1)
```

What it demonstrates:

- **An MCP server as an Actor.** The MCP server gets the same isolation, suspend, and snapshot behavior as an Agent.
- **How traffic gets into an Actor.** The router admits only allowlisted mTLS identities that name a target Actor.
- **Locking down the path.** The frontend always targets one Actor, and a NetworkPolicy limits who can call the frontend.

The code for this lab is in [`isolated-agent/mcp-in-actor/`](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/tree/main/isolated-agent/mcp-in-actor):

```text
mcp-in-actor/
├── testmcp/                 FastMCP server that runs in the Actor
├── mcp-template.yaml        ActorTemplate for the MCP Actor
├── frontend/                Go reverse proxy, Dockerfile, and deploy.yaml
└── agent-and-connect.yaml   RemoteMCPServer, Harness, AgentTemplate, and Agent
```

## Versions

| Component | Version | Notes |
| --- | --- | --- |
| Kubernetes | `1.37+` | Needs the PodCertificate and ClusterTrustBundle APIs |
| kagent | `1.0.x` | Installed with `kagent install` |
| Agent Substrate | `v1.0.0` | Installed by `kagent install` |
| `kubectl-ate` | `v1.0.0` or newer | For creating the MCP Actor |
| kagent API | `api.kagent.dev/v1alpha3` | `RemoteMCPServer`, `Harness`, `AgentTemplate`, `Agent` |
| testmcp image | `docker.io/adminturneddevops/testmcp:0.1.0` | Public, `linux/amd64` and `linux/arm64` |

## Prerequisites

- Kubernetes 1.37+ with the PodCertificate and ClusterTrustBundle APIs (GKE 1.37+, or kind with the gates enabled).
- kagent 1.0.x and its Agent Substrate runtime, installed with `kagent install` as shown in [Install kagent and Agent Substrate](installation.md). These steps assume kagent namespace `kagent`, Substrate release `substrate` in `ate-system`, and cluster DNS domain `cluster.local`.
- A ready `kagent/kagent-default` WorkerPool with capacity for the MCP Actor and the consuming Agent, and a working `default-model-config` in `kagent`.
- NetworkPolicy enforcement. The frontend relies on the ingress policy to restrict access to its unauthenticated HTTP endpoint. Verify enforcement before applying the Deployment, especially on GKE Standard clusters.
- `kubectl` compatible with your cluster, `kubectl ate`, `helm` with `get metadata`, `jq`, Docker Buildx, and a container registry the cluster can pull from and you can push to.
- A `kubectl ate` identity with permission to create atespaces and Actors.
- **Bash** in a terminal in the **root of this repository** (`Agentic-AI-The-Hard-Way`). Later steps use shell variables from earlier ones, so run every step in the same shell.

## Step 1: Meet the MCP server

[`testmcp`](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/tree/main/isolated-agent/mcp-in-actor/testmcp) is a small [FastMCP](https://gofastmcp.com) server for testing MCP on Agent Substrate. It serves MCP over Streamable HTTP at `/mcp` on port 80, plus a `/healthz` check. Its counter and start time live in process memory, so you can see whether an Actor came back from a memory snapshot (state kept) or a cold start (state reset).

| Tool | What it does |
|---|---|
| `echo(message)` | Returns the message |
| `add(a, b)` | Returns `a + b` |
| `increment(by=1)` | Adds to the in-memory counter, returns the new value |
| `get_count()` | Returns the counter |
| `server_info()` | Hostname, PID, start time, uptime |

The lab uses the published image, so you don't need to build it. To work on the server locally, you need Python 3.13, [uv](https://docs.astral.sh/uv/) 0.10+, and Docker 29+ with buildx:

```bash
cd isolated-agent/mcp-in-actor/testmcp
make setup   # create .venv and install pinned deps
make test    # pytest: in-memory and real HTTP tests
make lint    # mypy --strict
make smoke   # build the image, wait for its health check, call tools over HTTP
make run     # serve on http://localhost:8080/mcp
cd -
```

`HOST` and `PORT` env vars change the listen address (default `0.0.0.0:80`). The container runs as UID 65532. Docker and both Substrate sandbox classes let non-root processes bind port 80.

## Step 2: Create the MCP Actor

[`mcp-template.yaml`](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/mcp-in-actor/mcp-template.yaml) selects the `kagent/kagent-default` WorkerPool and uses the cluster-wide snapshot location. Confirm the pool is ready and has capacity for the MCP Actor and the consuming Agent. Use those WorkerPool labels or update `mcp-template.yaml` to match your pool.

```yaml
metadata:
  atespace: mcp
  name: my-mcp
workerSelector:
  matchLabels:
    kagent.dev/worker-pool-name: kagent-default
    kagent.dev/worker-pool-namespace: kagent
containers:
- name: mcp
  image: docker.io/adminturneddevops/testmcp:0.1.0@sha256:5c56cc1cf60d140eff36af59a57732ca6931c2d82373fbebf7e289ef6aaefa5d
  wakeupProbe:
    httpGet:
      path: /healthz
      port: 80
resources:
  limits:
    cpuMillicores: 500
    memoryBytes: 268435456   # 256Mi
snapshotConfig:
  preferredFidelity: SNAPSHOT_FIDELITY_MEMORY
```

Create the atespace, the template, and the Actor:

```bash
kubectl ate create atespace mcp
kubectl ate create actor-template -f isolated-agent/mcp-in-actor/mcp-template.yaml
kubectl ate get actor-template my-mcp -a mcp -o yaml
kubectl ate create actor testmcp-1 --template=my-mcp -a mcp
kubectl ate get actor testmcp-1 -a mcp
```

Skip `create atespace` if `mcp` already exists. The frontend's first MCP request can wake the Actor.

## Step 3: Build the frontend proxy

The [Go proxy](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/mcp-in-actor/frontend/main.go) does the following:

1. Forwards `GET`, `POST`, and `DELETE` on `/mcp` to `https://atenet-router.ate-system.svc:443`. The router's HTTPS path targets Actor port `80`.
2. Sets `ate-target-actor: mcp/testmcp-1` from its own configuration. It must overwrite any value the caller sent, or a caller could pick any Actor.
3. Presents the pod's podidentity certificate as its TLS client certificate. The kubelet rotates this certificate in place, so the proxy has to reload it, for example on every TLS handshake. The file is a single PEM bundle holding both the private key and the certificate chain.
4. Verifies the router's certificate against the `servicedns.podcert.ate.dev` trust bundle, with server name `atenet-router.ate-system.svc`.
5. Preserves MCP session and protocol headers and flushes streaming responses. It strips incoming `Authorization` before forwarding to `testmcp`.

The client certificate is reloaded on each new TLS handshake. The CA trust bundle is loaded at startup. Restart the frontend after a router CA rotation so it loads the updated bundle. An Envoy or Agentgateway implementation can also work with equivalent routing, certificate reload, and streaming behavior.

Build and push the image, then read its digest. Replace `FRONTEND_REPO` with your registry and repository.

```bash
FRONTEND_REPO=registry.example.com/my-project/mcp-frontend
build_metadata=$(mktemp)
docker buildx build --platform linux/amd64,linux/arm64 \
  --tag "$FRONTEND_REPO:demo" --metadata-file "$build_metadata" --push \
  isolated-agent/mcp-in-actor/frontend &&
  FRONTEND_DIGEST=$(jq -er '."containerimage.digest"' "$build_metadata")
```

## Step 4: Deploy the frontend

[`deploy.yaml`](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/mcp-in-actor/frontend/deploy.yaml) creates a namespace, dedicated ServiceAccount, NetworkPolicy, Deployment, and ClusterIP Service. Apply it with the image digest from Step 3.

```bash
test -n "$FRONTEND_DIGEST" &&
  sed "s|mcp-frontend:replace-me|$FRONTEND_REPO@$FRONTEND_DIGEST|" \
    isolated-agent/mcp-in-actor/frontend/deploy.yaml \
  | kubectl apply -f -
kubectl -n mcp-frontend rollout status deploy/mcp-frontend --timeout=5m
```

The ServiceAccount sets the frontend's SPIFFE ID, which the router allowlist needs in Step 5:

```text
spiffe://cluster.local/ns/mcp-frontend/sa/mcp-frontend
```

The Deployment mounts the same two projected volumes the kagent controller uses to reach the router ([`controller-deployment.yaml`](https://github.com/kagent-dev/kagent/blob/main/helm/kagent/templates/controller-deployment.yaml) in the kagent Helm chart):

```yaml
volumes:
- name: substrate-servicedns           # CA that signed the router's certificate
  projected:
    sources:
    - clusterTrustBundle:
        signerName: servicedns.podcert.ate.dev/identity
        labelSelector:
          matchLabels:
            podcert.ate.dev/canarying: live
        path: trust-bundle.pem
- name: substrate-podidentity          # this pod's client certificate and key
  projected:
    sources:
    - podCertificate:
        signerName: podidentity.podcert.ate.dev/identity
        keyType: ECDSAP256
        credentialBundlePath: credential-bundle.pem
```

The proxy reads the projected files at:

- `/run/substrate-servicedns/trust-bundle.pem` as the router CA.
- `/run/substrate-podidentity/credential-bundle.pem` as the client certificate and key.

The Service exposes port `8080`, matching the `RemoteMCPServer` in [`agent-and-connect.yaml`](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/mcp-in-actor/agent-and-connect.yaml):

```text
http://mcp-frontend.mcp-frontend.svc.cluster.local:8080/mcp
```

The readiness probe uses the frontend's local `/healthz` endpoint. Probing `/mcp` would send traffic through the router and wake the Actor.

## Step 5: Allowlist the frontend on the router

Add the frontend's SPIFFE ID to `atenetRouter.ingressAllowedSPIFFEIDs` in the Substrate chart. The list replaces the existing one, so start from the current values and keep every ID already there, including the kagent controller's:

```bash
helm -n ate-system get values substrate -o yaml
```

Write the full list to `allowlist.yaml`:

```yaml
atenetRouter:
  ingressAllowedSPIFFEIDs:
    - "spiffe://cluster.local/ns/kagent/sa/kagent-controller"   # keep the IDs you already have
    - "spiffe://cluster.local/ns/mcp-frontend/sa/mcp-frontend"
```

Upgrade the release at its current version:

```bash
chart_version=$(helm -n ate-system get metadata substrate -o json | jq -er .version) &&
  helm upgrade substrate oci://ghcr.io/kagent-dev/substrate/helm/substrate \
    --version "$chart_version" -n ate-system --reuse-values -f allowlist.yaml \
    --wait --timeout 5m
```

The chart's router NetworkPolicy admits traffic to its HTTPS pod port. The Service exposes it on `443`; the mTLS allowlist controls which pod identities may route to Actors. Keep the frontend ID in your Substrate install values if you rerun `kagent install`.

## Step 6: Restrict who can call the frontend

The router allowlist grants its members reachability to every Actor. The frontend always targets one Actor, so a caller of this frontend cannot select a different one. Its NetworkPolicy admits two workload types:

- Agent Actors, which reach it through `atenet-egress`.
- The kagent controller, which calls the URL directly from its own pod to discover tools for `status.discoveredTools` and the UI.

`deploy.yaml` already includes this policy, so there's nothing to apply in this step. Adjust the selectors if you changed the release names or labels:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: mcp-frontend-ingress
  namespace: mcp-frontend
spec:
  podSelector:
    matchLabels:
      app: mcp-frontend
  policyTypes:
  - Ingress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: ate-system
      podSelector:
        matchLabels:
          app: atenet-egress
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: kagent
      podSelector:
        matchLabels:
          app.kubernetes.io/name: kagent
          app.kubernetes.io/component: controller
    ports:
    - protocol: TCP
      port: 8080
```

The NetworkPolicy distinguishes the shared egress gateway from other pods. It does not distinguish individual Agent Actors. For per-Actor authorization, extend the proxy to validate the JWT signature, issuer, audience, and expiration and authorize the Actor identity before forwarding. Then set `actorJwt` on the `RemoteMCPServer`, for example `audiences: ["mcp-frontend"]`. `atenet-egress` attaches the calling Actor's JWT. Use the configured issuer's OIDC discovery and trust its ServiceDNS CA. With default values its JWKS endpoint is `https://idp.ate-system.svc/openid/v1/jwks`. Two side effects:

- `actorJwt` can't be combined with an `Authorization` header in `headersFrom`.
- The controller can't get an actor JWT, so with `actorJwt` set it doesn't discover tools. Tools are discovered inside the Agent's Actor at run time instead, and `status.discoveredTools` stays empty.

## Step 7: Point a RemoteMCPServer at the frontend and create the Agent

[`agent-and-connect.yaml`](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/mcp-in-actor/agent-and-connect.yaml) creates four resources:

- **RemoteMCPServer** `lab-mcp`: the frontend's URL.
- **Harness** `mcp-lab`: how the agent runs. The WorkerPool and snapshot location.
- **AgentTemplate** `mcp-lab`: what the agent is. Model, prompt, and the `add` and `echo` MCP tools.
- **Agent** `mcp-lab`: pairs the two.

```yaml
apiVersion: api.kagent.dev/v1alpha3
kind: RemoteMCPServer
metadata:
  name: lab-mcp
  namespace: kagent
spec:
  description: MCP server running as a Substrate Actor
  url: http://mcp-frontend.mcp-frontend.svc.cluster.local:8080/mcp
  protocol: STREAMABLE_HTTP
  timeout: 90s
---
apiVersion: api.kagent.dev/v1alpha3
kind: Harness
metadata:
  name: mcp-lab
  namespace: kagent
spec:
  kagent: {}
  substrate:
    workerPoolRef:
      name: kagent-default
    snapshotPolicy:
      location: s3://ate-snapshots/kagent/mcp-lab/
---
apiVersion: api.kagent.dev/v1alpha3
kind: AgentTemplate
metadata:
  name: mcp-lab
  namespace: kagent
spec:
  description: Call an MCP server running in a Substrate Actor.
  modelConfig:
    name: default-model-config
  systemPrompt: Use the add and echo MCP tools when the user asks to add numbers or echo a message.
  tools:
  - mcp:
      server:
        kind: RemoteMCPServer
        name: lab-mcp
      tools:
      - add
      - echo
---
apiVersion: api.kagent.dev/v1alpha3
kind: Agent
metadata:
  name: mcp-lab
  namespace: kagent
spec:
  template:
    ref:
      name: mcp-lab
  harnessRef:
    name: mcp-lab
```

Use the Service's full DNS name. Actor DNS only answers hostnames in the egress policy, so a short name like `mcp-frontend` doesn't resolve. kagent adds the frontend's origin to the Agent's egress policy when the Agent references the server. If you use a different cluster DNS domain, update `spec.url`. The Harness snapshot URI assumes bundled RustFS. For external storage, set `spec.substrate.snapshotPolicy.location` to your configured URI before applying.

```bash
kubectl apply -f isolated-agent/mcp-in-actor/agent-and-connect.yaml
kubectl -n kagent wait --for=condition=Accepted rmcps/lab-mcp --timeout=3m
kubectl -n kagent get rmcps lab-mcp -o jsonpath='{.status.discoveredTools[*].name}'
kubectl -n kagent wait --for=condition=Ready agent/mcp-lab --timeout=5m
```

Don't set `headersFrom` on this `RemoteMCPServer`. testmcp needs no auth, and the controller reads every `headersFrom` Secret itself. A missing Secret fails discovery with `failed to resolve RemoteMCPServer headers`.

## Step 8: Test it

`discoveredTools` from Step 7 should list `add`, `echo`, `get_count`, `increment`, and `server_info`. This confirms the frontend, router, and MCP Actor path from the controller.

To verify the Agent Actor path through `atenet-egress`, start a new `mcp-lab` conversation in the kagent UI and ask it to call `add` with `2` and `3`. Confirm the trace shows the MCP tool call returning `5`.

## Troubleshooting

| Symptom | Check |
|---|---|
| Frontend logs a TLS error | Check both projected volumes, the `PodCertificateRequest` API, the router certificate's DNS name, and the ServiceDNS CA |
| Router returns 403 | The frontend's SPIFFE ID is in `ingressAllowedSPIFFEIDs`, and the upgrade finished |
| `/mcp` returns 404 | Check for a router error and confirm the Actor exists (`kubectl ate get actor testmcp-1 -a mcp`). A 404 after initialization can also indicate an expired MCP session |
| Router returns 503 | Check the response for a pending resume, unavailable control plane, or lack of worker capacity (`kubectl ate get workers`) |
| `discoveredTools` is empty | Frontend logs, then `kubectl ate logs actor testmcp-1 -a mcp` |
| Actor is `CRASHED` | `kubectl ate revert actor testmcp-1 -a mcp` |

## Clean up

In the kagent UI, delete any `mcp-lab` chats. Deleting a session deletes its Actor. Then delete the kagent resources, the frontend, and the MCP Actor:

```bash
kubectl delete -f isolated-agent/mcp-in-actor/agent-and-connect.yaml
kubectl delete namespace mcp-frontend
kubectl ate delete actor testmcp-1 -a mcp
kubectl ate delete actor-template my-mcp -a mcp
kubectl ate delete atespace mcp
```

`delete atespace` fails if any Actors remain in `mcp`.

Finally, take the frontend's SPIFFE ID out of the router allowlist. Rewrite `allowlist.yaml` with every ID except `spiffe://cluster.local/ns/mcp-frontend/sa/mcp-frontend`, then rerun the `helm upgrade` from Step 5.
