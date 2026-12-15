---
title: "Resume"
url: "/resume/"
description: "Resume of Brandon Patterson — Platform / SRE engineer focused on production observability for AI products, Kubernetes, GitOps, and Terraform."

---

{{< resume-download >}}

## BRANDON PATTERSON · PLATFORM ENGINEER | SRE

### Charlotte, NC | bpatterson@ark31.info | ark31.info | linkedin.com/in/pattersonbl2

Platform / SRE engineer with 6 years in DevOps and SRE, 5 of them running production Kubernetes on GCP and AWS. At Jasper.ai, one of three platform engineers supporting 30 engineers across a 9-service production platform: built the Terraform delivery pipeline end to end, rebuilt Datadog observability and on-call, stabilized ArgoCD delivery, and helped cut cloud spend by $90K+. At Mozilla, ran multi-tenant Kubernetes serving 50M+ users and migrated services onto the shared GKE platform.

CORE COMPETENCIES

**Platforms & IaC:** Kubernetes (GKE, K3s), Terraform, Atlantis, ArgoCD, Helm, GitHub Actions, Docker, GCP (Cloud Run, BigQuery, Cloud SQL), AWS  
**Observability & AI:** Datadog (SLOs, on-call, RUM), Prometheus/Grafana/Loki, LangSmith agent tracing, LLM golden signals (latency, cost, quality), FinOps / cloud cost optimization  
**Reliability & Security:** Incident response, CVE and supply-chain remediation, agent-driven triage, stability testing, and scaling/load validation  
**Networking:** VXLAN, Kubernetes networking, BGP, NGINX, DNS/TLS  
**Languages:** Python, Go, JavaScript/TypeScript, Bash

PROFESSIONAL EXPERIENCE

**DevOps / Platform Engineer |** Jasper.ai | Remote | Dec 2025 – Dec 2026

- One of three platform engineers supporting 30 engineers and a production web platform split into 9 services.
- Designed and built the Terraform delivery pipeline end to end on Atlantis: PR-driven plan and apply with approval gates, drift detection, and tiered permission scopes that let developers ship infrastructure changes without waiting on the platform team.
- Rebuilt Datadog observability across multiple engineering teams: consolidated SLOs, standardized monitor tagging and routing, retired hundreds of low-signal alerts, and shipped RUM dashboards and team-based on-call schedules.
- Laid the groundwork for service-ownership mapping that the principal SRE extended into org-wide SRE metrics.
- ArgoCD SME: owned the GitOps delivery pipeline. Fixed the CMP server and repo-server failures behind production sync failures, cleared false-positive app states caused by auto-generated metadata, enabled auto-sync on all services, and added automated post-merge sync refresh, Helm-based RBAC, and Terraform Workload Identity Federation.
- Built production tracing for Jasper's AI agents in LangSmith, feeding latency, cost, error, and quality signals into Datadog SLOs and on-call.
- Built agent-driven triage that reads log errors and performance metrics, proposes root causes, and runs targeted stability and load tests to confirm fixes and capacity limits.
- Responded to critical production incidents, patched CVEs, and led urgent remediation of a compromised Trivy GitHub Action across Security and DevOps.
- Worked with forward-deployed engineers to keep their deployments in line with development patterns and reshape their deployment flows.
- Helped cut platform cloud spend by $90K+ over 12 months.

**Site Reliability Engineer |** Mozilla | Remote | 2023 – 2025

- Migrated two production services onto Mozilla's shared GKE platform as part of a move away from sprawled, per-service infrastructure: one moved to shared GKE with its SES email setup split into its own account, the other ported directly to the shared cluster.
- Built new GCP infrastructure from scratch, cutting deployment time from hours to seconds via reusable Terraform patterns.
- Operated multi-tenant Kubernetes clusters supporting 50M+ users, maintaining availability and platform consistency at scale.
- Built Helm charts and GitHub Actions pipelines standardizing deployments; served as incident responder driving root-cause analysis and reliability follow-through.

**Software Engineer, Hubs Support |** Mozilla | Remote | 2021 – 2023

- Owned GKE-based production infrastructure, improving operational efficiency across shared environments.
- Built internal QA tooling in TypeScript, cutting test cycle time 75% (one day to under two hours).
- Improved CI/CD pipelines with GitHub Actions, reducing deployment friction and supporting faster delivery.

**SysOps Administrator (Azure/AWS) |** Audacious Inquiry | 2020 – 2021

- Served as IAM SME for Azure AD, supporting secure access for 200+ users.
- Deployed AWS infrastructure with Terraform and automated onboarding workflows, cutting onboarding time 10%.

### SPECIAL PROJECTS

- **Personal Homelab Platform (2024 – Present)** Multi-node Kubernetes platform (Proxmox/K3s) with GitOps (ArgoCD/Terraform), full Prometheus/Grafana/Loki observability; agentic workflows read observed log errors and performance metrics to drive stability and scaling tests.
- **ark31.info (2025 – Present)** Personal site and portfolio: Hugo with a custom theme and a Go backend on GCP Cloud Run.

CERTIFICATIONS

AWS Certified Solutions Architect – Associate

EDUCATION

**Virginia Commonwealth University, Richmond, VA:** _Bachelor of Science, Sociology_
