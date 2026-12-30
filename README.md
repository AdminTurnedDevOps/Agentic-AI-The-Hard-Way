# Agentic AI The Hard Way

Prefer reading in a browser? Visit [agenticfieldguide.ai](https://agenticfieldguide.ai).

This tutorial contains full, real-world scenarios for Agentic infrastructure & workloads. As the industry moves from standard workloads and microservices to "AI all the things", having a few key scenarios that engineers can use to not only learn about Agentic AI, but get ideas on what they can implement.

**PLEASE NOTE:** This is currently a WIP and was started on 1/4/2026. If you click a link and it doesn't work or is blank, that is because this project is still being worked on.

![Agentic AI workloads architecture: AI agent, orchestrator, and task execution with feedback and human-in-the-loop review](images/banner.png)

- [Architecture Patterns](#architecture-patterns)
- [Hands-On Labs](#labs)
  - [Agentic Sandboxing & Infrastructure](#agentic-sandboxing--infrastructure)
  - [Running Agentic](#running-agentic)
- [Workstation Setup](#ai-workstation-setup)
- [Prerequisites](prerequisites.md)

## The Scenarios

There will be four scenarios that you can follow throughout this tutorial:

1. Platform Engineering Assistant
2. The Observer
3. Autonomous k8s Engineer
4. Isolated Agents

All projects have one goal - give you a real-world, production-grade experience for thinking about and implementing Agentic AI workflows from the Agent build to the runtime to the scalability, security, and everything in-between.

### Platform Engineering Assistant

The Platform Engineering assistant has a goal of helping DevOps, Platform Engineers, and SREs find a solid balance between helping with implementation from an autonomy perspective. The important thing to keep in mind is there are different levels on autonomy ranging from just about zero control of what the Agent can access and the actions it can perform to an Agent having full control of an environment.

The goal with an assistant, in this case, is to find a middle ground. You want the Agent to be able to perform actions, but with Human-In-The-Loop.

### The Observer

There's nothing like waking up at 2:00 AM to an alert and having to stay awake for 1.5 hours looking through logs with no end in sight to actually figuring out the issue. On the opposite, yet same spectrum, what if you're deploying a new application stack or piece of infrastructure and something goes wrong? Your first thought is to go look at logs, traces, metrics, only to be bogged down by it.

The Observer helps in all things monitoring and observability to help you figure out what an issue is or potentially what an issue could be even before it happens.

### The Autonomous k8s Engineer

The autonomous k8s engineer takes autonomy to a whole other level. It can figure out what is going on, fix the issue, deploy what is needed, and ensure the environment is running smooth all without you having to even know about it.

### Isolated Agents

Sandboxes are something that many organizations have implemented for workloads. The goal is whatever is running is the sandbox is isolated from everything EXCEPT what it needs to perform its action. No access to the outside world, files/folders, projects, teams, cloud providers, etc... In the world of Agentic AI, we're now seeing the idea around Agent Sandboxes pop up as well for the same thing - isolation, except for Agent runs. 

## Technology/Stack Details

You will be using the following technologies and platforms to set up an Agentic environment.

1. Kubernetes
    - The orchestration system used to run Agents.
2. Model Context Protocol (MCP)
    - MCP Servers expose specialized tools to Agents to perform particular tasks. For example, there is a k8s MCP Server that has tools for things like listing pods, looking at events, deploying workloads, and troubleshooting. This extends the capabilities of the Agent as its trained on general k8s data, but not specialized k8s needs.
3. CrewAI
    - One of the Agentic frameworks for building Agents, connecting to LLMs, and various other methods of Agentic workflows in Python. This is for "The Observer" scenario.
4. Kagent
    - An Agentic framework and runtime used to create Agents in a declarative method and deploy them on Kubernetes.
5. Agent Skills
    - Like an external RAG. Skills contain anything from code examples to PDFs to specialized prompts.
6. Monitoring and Observability
    - All things logs, traces, and metrics for Agentic traffic ranging from how the Agent is working to the traffic flowing within the gateway to agent identity for ensuring the correct Agent is is the workflow. Observability in AI ranges from figuring out issues to understanding token usage and cost.
7. AI Gateway
    - For all things monitoring, observability, and security from Agents to LLMs, MCP servers, and other agents. Regardless of where AI traffic is going, packets are flowing from one place to another. Those packets, at some point, will need to be looked at and secured. Think of it like the tunnel from point A to point B.
8. Large Language Models (LLM) both open-source (Llama) and provider-based (Claude)
    - LLMs are the "new wave Models" that many organizations are focused on. They are definitely the standard/default at this point. They differ though ranging from SaaS-based Models (like Claude, Gemini, GPT, etc.) to open-source Models that you can control, fine-tune, and run in your environment (like Deepseek and Llama)
9. AI Security
    - Rate limiting, prompt guards, authentication, authorization, and MCP security
10. Agent Substrate and kagent
    - Agent Substrate for Agentic sandboxing and kagent to interact with your sandbox environment.
11. Testing
    - Agent Evals
    - Performance testing


## Labs

Before going into the specific Agentic labs, there are a few prereqs.

[Prerequisites](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/prerequisites.md)

If you don't already have a Kubernetes cluster running, you can use the Terraform configurations below to create a cluster in Azure, AWS, or GCP.

[Kubernetes Cluster Creation](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/k8s-terraform/setup.md)

## Architecture Patterns

Start with a design question, then follow the linked labs to try the approach.

- [Agent Execution & Isolation](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/agent-execution-isolation.md)
  - Which parts of an agent run need their own sandbox?
  - [AAAP-002 · One sandbox per run](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/agent-execution-isolation/sandbox-per-run.md)
- [Identity & Security](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/identity-security.md)
  - Who can call an agent, and what can it access?
  - [AAAP-003 · Delegated authorization](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/identity-security/delegated-authorization.md)
- [MCP & Tool Infrastructure](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/mcp-tool-infrastructure.md)
  - Which tools should share a server?
  - [AAAP-004 · Privilege-separated MCP tools](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/mcp-tool-infrastructure/privilege-separated-tools.md)
- [AI Gateway & Inference](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/ai-gateway-inference.md)
  - Where should model requests and credentials meet?
  - [AAAP-005 · Gateway credential injection](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/ai-gateway-inference/credential-injection.md)
- [State & Memory](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/state-memory.md)
  - What needs to survive between turns?
  - [AAAP-006 · Versioned agent workspaces](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/state-memory/durable-workspace.md)
- [Reliability & Resilience](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/reliability-resilience.md)
  - What can an agent safely retry after a crash?
  - [AAAP-001 · Stateful agent recovery](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/reliability-resilience/stateful-agent-recovery.md)
  - [AAAP-008 · Bounded autonomous remediation](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/reliability-resilience/bounded-remediation.md)
- [Cost & Performance](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/cost-performance.md)
  - When is it worth keeping idle workers ready?
  - [AAAP-007 · Warm worker pools](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/cost-performance/warm-worker-pools.md)

## Pattern Resources

- [Field tests and results](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/field-tests.md)
- [Pattern template](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/architecture-patterns/template.md)

## AI Workstation Setup

As you embark down the journey of using AI, you may want your batttle rig to be set up in the best possible way to ensure maximum fun-ness when testing out, enjoying, and diving into AI.

Below are some ideas on what you can use to set up your AI workstation. However, what I will say is your setup should also be what feels right to you. If you see something in this section that you don't like, or that you want to replace, that's awesome. It should feel like "yours". There's no right or wrong way. These are just a few things I've picked up for maximizing my Agent workflows.

1. [Laptop](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/workstation-setup/laptop.md)
2. [Terminal/IDE](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/workstation-setup/terminal.md)
3. [LLM Provider Subscription/Runtime](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/workstation-setup/agent-runtime.md)
   - [Key Implementations](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/workstation-setup/a-few-key-features.md)

## Agentic Sandboxing & Infrastructure

These labs are about what Agents run on: isolating them in sandboxes (gVisor and microVMs) with Agent Substrate, and controlling what an Agent can reach, who can call it, and what it costs.

### Isolated Agents With kagent + Agent substrate

Agent Sandboxing and isolation has come a far away, and it's especially important after finding out just how "sneaky" an Agent can be (e.g, the OpenAI/Hugging Face breakout). Organizations small and large are implementing solutions to ensure Agents can, and should, only do what they're supposed to be able to do. The other reality is what is actually isolated (agent calls to LLMs, MCP Servers, other Agents, etc.), which also needs to be accounted for.

This section goes over using kagent + Agent Substrate, which is the way to perform both software and hardware-level isolation for all Agents in Kubernetes.

[prereq - learn Substrate](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/learn-substrate.md)
1. [Install Sandbox](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/installation.md)
2. [Using Kagent Substrate](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/kagent-substrate.md)
3. [Hermes With Kagent + Agent Substrate](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/byo-harness-hermes.md)
4. [Egress With Agentgateway For Substrate](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/inference-with-agw.md)
5. [Session and Storage Persistence With kagent](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/session-storage-persistence.md)
6. [Recover a kagent Session From Worker Loss](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/recover-session-worker-loss.md)
7. [Connect a kagent Agent to an MCP Server Running in an Actor](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent/connect-actor-to-mcp.md)

### Isolated Environments With Agent Substrate

The labs within this section go over Agent Substrate in a standalone fashion. No runtime on top of it. Raw Agent Substrate to understand the internals of Substrate and how it works underneath the hood.

1. [Substrate Components](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/components.md)
2. [Install Agent Substrate](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/installation.md)
3. [Your First Actor](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/first-actor.md)
4. [Multi-Tenant Actors](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/multi-tenancy-teleport.md)
5. [MicroVM As Your Isolation Layer](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/microvm.md)
6. [Request Parking](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/parking-autoscaling.md)
7. [Multiplexing Actors](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/multiplexing.md)
8. [Substrate Observability](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/observability.md)
9. [One Worker, Many Actors](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/worker-packing.md)
10. [ReBAC With OpenFGA and Substrate](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/openfga-permissions.md)
11. [Cost Optimization With Substrate](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/cost-comparison.md)
12. [Agentic RL With OpenEnv and Substrate](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/agentic-rl-openenv.md)
13. [Multi-Cluster Placement and Failover](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/multi-cluster-failover.md)
14. [Pick Up Where You Left Off: Suspend and Resume a Session](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/suspend-resume-workbench.md)
15. [Recover an Actor From Worker Loss](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/recover-worker-loss.md)
16. [Agent Workspaces That Outlive Their Worker](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/isolated-agent-substrate/external-volumes.md)

## Running Agentic

These labs are about building Agents and running them on Kubernetes: Models, MCP tools, an AI Gateway in front of the traffic, evals, and how much autonomy you hand over.

### Platform Engineering Assistant

These labs will use Llama for the LLM, Kubernetes for the Agent runtime, and a broken app that the PE assistant Agent will help you fix.

**prereq**: [Hardware decisions for running Models locally]()

1. [Deploy the broken app](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/tree/main/the-broken-apps/pe-assistant-app).
    - The app is intentionally broken, so the goal is to use Agentic AI to fix it.
2. [Deploy kagent](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/platform-engineering-assistant/deploy-kagent.md)
3. [vLLM and llm-d configuration](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/platform-engineering-assistant/vllm-llmd.md)
4. [Create an Agent](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/platform-engineering-assistant/create-agent.md)
5. Agentgateway installation & configuration:
    - [Deploy Agentgateway](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/platform-engineering-assistant/deploy-agw.md)
    - [Create a Gateway and update the Model Config](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/platform-engineering-assistant/gateway-creation-update-modelconfig.md)
    - [Prompt guards]()
    - [Inference routing]()
    - [Rate limiting]()
6. MCP Server configuration:
    - [Set Up MCP Server Tool](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/platform-engineering-assistant/mcp-server-tool-setup.md)
    - [Configuring MCP Server security (access policies and auth)]()
7. [Metrics and Traces for Agentic traffic]()
    - [Agent Identity]()
8. [Implementing Agent Registry for Shadow AI]()
9. [Researcher Agent + Agent Evals For Platform Engineering Tasks](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/platform-engineering-assistant/platform-assistant-agent-evals.md)

### The Observer

These labs will use DeepSeek R1 (`deepseek-r1:8b`) running locally with Ollama for the LLM.

1. [Create an Agent](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/tree/main/the-observer/create-agent)
2. [Test the Agent locally]()
3. [Set up long-term memory management]()
4. [Implementing web search/RAG]()
5. [Implement Agent Skills]()
6. [Adding agentgateway for an AI Gateway]()
7. [Implementing Agent Registry to store Skills and Prompts]()

### The Autonomous k8s Engineer

These labs will use an OpenAI GPT Model for the LLM (or any other [kagent supported provider](https://kagent.dev/docs/kagent/supported-providers)).

1. [Deploy kagent with OpenAI](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/autonomous-k8s-engineer/openai-install.md)
2. [Deploy demo app](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/autonomous-k8s-engineer/demo-app.md)
3. [Scale Pods down](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/autonomous-k8s-engineer/scale-down.md)
4. [Deploy the self-healing agent](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/autonomous-k8s-engineer/self-healing-agent.md)
5. [Log checks](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/autonomous-k8s-engineer/logs.md)
6. [Deploy the self-healing checker](https://github.com/AdminTurnedDevOps/Agentic-AI-The-Hard-Way/blob/main/autonomous-k8s-engineer/self-healing-checker.md)
