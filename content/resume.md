---
title: "Resume"
url: "/resume/"
description: "Resume of Brandon Patterson — Platform / SRE engineer focused on production observability for AI products, Kubernetes, GitOps, and Terraform."

---

{{< resume-download >}}

## BRANDON PATTERSON · PLATFORM ENGINEER | SRE

### Charlotte, NC | bpatterson@ark31.info | ark31.info | linkedin.com/in/pattersonbl2

Platform / SRE engineer with 6 years in DevOps and SRE, 5 of them running production Kubernetes on GCP and AWS. At Jasper.ai, one of three platform engineers supporting 30 engineers across a 9-service production platform: built Datadog SLOs, on-call, and LangSmith agent tracing, and helped cut cloud spend by $90K+. At Mozilla, ran multi-tenant Kubernetes serving 50M+ users and consolidated per-service GKE clusters onto a central platform. Strong GitOps (ArgoCD), Terraform, and incident response background.

CORE COMPETENCIES

**Platforms & IaC:** Kubernetes (GKE, K3s), Docker, Terraform, ArgoCD, Helm, GitHub Actions, GCP (Cloud Run, BigQuery, Cloud SQL), AWS  
**Observability & AI:** Datadog (SLOs, on-call, RUM), Prometheus/Grafana/Loki, LangSmith agent tracing, LLM golden signals (latency, cost, quality), FinOps / cloud cost optimization  
**Agentic Reliability:** Agentic workflows for log/metric-driven triage, stability testing, and scaling/load validation  
**Networking & Security:** VXLAN, Kubernetes networking, BGP, NGINX, DNS/TLS, supply-chain CI  
**Languages:** Python, Go, JavaScript/TypeScript, Bash

PROFESSIONAL EXPERIENCE

**DevOps / Platform Engineer |** Jasper.ai | Remote | Dec 2025 – Dec 2026

- One of three platform engineers supporting 30 engineers and a production web platform split into 9 services.
- Helped cut platform cloud spend by $90K+ over 12 months.
- Built production tracing for Jasper's AI agents in LangSmith, feeding latency, cost, error, and quality signals into Datadog SLOs and on-call.
- Overhauled Datadog observability across multiple engineering teams — consolidated SLOs, standardized monitor tagging/routing, and cut alert noise by retiring hundreds of low-signal alerts; shipped RUM dashboards and team-based on-call schedules.
- ArgoCD SME — owned the GitOps delivery pipeline; resolved repo-server timeouts and CMP stability issues causing production sync failures, and improved reliability via automated post-merge sync refresh, Helm-based RBAC, and Terraform Workload Identity Federation.
- Introduced Atlantis for PR-driven Terraform; plan review and approval gates let teams, and our agentic workflows, ship infrastructure changes quickly with strong guardrails.
- Built agent-driven triage that reads log errors and performance metrics, proposes root causes, and runs targeted stability and load tests to confirm fixes and capacity limits.
- Led urgent supply-chain remediation for a compromised Trivy GitHub Action, coordinating assessment and fix across Security and DevOps.

**Site Reliability Engineer |** Mozilla | Remote | 2023 – 2025

- Migrated production workloads from AWS to GCP using Terraform, reducing cloud spend and improving platform maintainability.
- Built new GCP infrastructure from scratch, cutting deployment time from hours to seconds via reusable Terraform patterns.
- Consolidated services that each ran their own GKE cluster onto a single central GKE platform.
- Operated multi-tenant Kubernetes clusters supporting 50M+ users, maintaining availability and platform consistency at scale.
- Built Helm charts and GitHub Actions pipelines standardizing deployments; served as incident responder driving root-cause analysis and reliability follow-through.

**Software Engineer, Hubs Support |** Mozilla | Remote | 2021 – 2023

- Owned GKE-based production infrastructure, improving operational efficiency across shared environments.
- Built internal QA tooling in TypeScript, cutting test cycle time 75% (one day to under two hours).
- Improved CI/CD pipelines with GitHub Actions, reducing deployment friction and supporting faster delivery.

**SysOps Administrator (Azure/AWS) |** Audacious Inquiry | 2020 – 2021

- Served as IAM SME for Azure AD, supporting secure access for 200+ users.
- Deployed AWS infrastructure with Terraform and automated onboarding workflows, cutting onboarding time 10%.

**Earlier:** IT Administrator, Single Stone Consulting (2019–2020) — hybrid cloud IT operations for consulting teams. Technical Support, DoD Windows 10 Migration (2018–2019) — deployed systems for 500 users.

### SPECIAL PROJECTS

- **Personal Homelab Platform (2024 – Present)** Multi-node Kubernetes platform (Proxmox/K3s) with GitOps (ArgoCD/Terraform), full Prometheus/Grafana/Loki observability; agentic workflows read observed log errors and performance metrics to drive stability and scaling tests.
- **ark31.info (2025 – Present)** Personal site and portfolio: Hugo with a custom theme and a Go backend on GCP Cloud Run.

CERTIFICATIONS

AWS Certified Solutions Architect – Associate

EDUCATION

**Virginia Commonwealth University, Richmond, VA:** _Bachelor of Science, Sociology_
