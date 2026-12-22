---
title: "Resume"
url: "/resume/"
description: "Resume of Brandon Patterson — Platform / SRE engineer focused on production observability for AI products, Kubernetes, GitOps, and Terraform."

---

{{< resume-download >}}

## BRANDON PATTERSON · PLATFORM ENGINEER | SRE

### Charlotte, NC | bpatterson@ark31.info | ark31.info | linkedin.com/in/pattersonbl2

Platform / SRE engineer with 6 years in DevOps and SRE, 5 of them running production Kubernetes on GCP and AWS. At Jasper.ai, one of three platform engineers supporting 30 engineers: cut infrastructure change time from about 30 hours to 10 minutes, reduced ArgoCD sync failures from about 60% to 10%, and helped cut cloud spend by $90K+. At Mozilla, ran multi-tenant Kubernetes serving 50M+ users and migrated services onto the shared GKE platform.

### CORE COMPETENCIES

**Platforms & IaC:** Kubernetes (GKE, K3s), Terraform, Atlantis, ArgoCD, Helm, GitHub Actions, Docker, GCP (Cloud Run, BigQuery, Cloud SQL), AWS  
**Observability & AI:** Datadog (SLOs, on-call, RUM), Prometheus/Grafana/Loki, LangSmith agent tracing, LLM golden signals (latency, cost, quality), FinOps / cloud cost optimization  
**Reliability & Security:** Incident response, CVE and supply-chain remediation, agent-driven triage, stability testing, and scaling/load validation  
**Networking:** VXLAN, Kubernetes networking, BGP, NGINX, DNS/TLS  
**Languages:** Python, Go, JavaScript/TypeScript, Bash

### PROFESSIONAL EXPERIENCE

**DevOps / Platform Engineer |** Jasper.ai | Remote | Dec 2025 – Dec 2026

- One of three platform engineers supporting 30 engineers and a production web platform split into 9 services.
- Cut infrastructure change time from about 30 hours to 10 minutes by designing and building an Atlantis pipeline that replaced local Terraform runs, with approval gates, drift detection, and tiered permissions.
- Cut production ArgoCD sync failures from about 60% to 10% by fixing CMP server and repo-server issues, reducing developer retries.
- Cleared false-positive ArgoCD app states, enabled auto-sync on all services, and added automated post-merge sync refresh, Helm-based RBAC, and Terraform Workload Identity Federation.
- Helped cut platform cloud spend by $90K+ over 12 months.
- Cut Datadog monitors from 820 to under 400, consolidating SLOs, standardizing alert routing, and shipping RUM dashboards.
- Established a starting point for service teams to own their services, with team-based on-call schedules.
- Built LangSmith tracing for AI agents, feeding latency, cost, error, and quality signals into Datadog SLOs and on-call.
- Built agent-driven triage that proposes root causes from logs and metrics, then runs targeted stability and load tests.
- Led urgent remediation of a compromised Trivy GitHub Action across Security and DevOps, alongside incident response and CVE patching.

**Site Reliability Engineer |** Mozilla | Remote | 2023 – 2025

- Operated multi-tenant Kubernetes clusters serving 50M+ users, maintaining availability and consistency at scale.
- Independently migrated two production services to Mozilla's shared GKE platform, moving from Jenkins to Argo-based deployments and cutting deployment time from about 1 hour to a couple of minutes.
- Adapted reusable Terraform templates to each app's needs, including a move to IAM database authentication, and rebuilt BigQuery monitoring within the application.
- Moved one service's SES email setup into its own account.
- Standardized deployments with Helm charts and GitHub Actions pipelines.
- Served as incident responder, driving root-cause analysis and reliability follow-through.

**Software Engineer, Hubs Support |** Mozilla | Remote | 2021 – 2023

- Owned GKE-based production infrastructure, improving operational efficiency across shared environments.
- Built internal QA tooling in TypeScript, cutting test cycle time 75% (one day to under two hours).
- Improved CI/CD pipelines with GitHub Actions, reducing deployment friction and supporting faster delivery.

**SysOps Administrator (Azure/AWS) |** Audacious Inquiry | 2020 – 2021

- Served as IAM SME for Azure AD, supporting secure access for 200+ users.
- Deployed AWS infrastructure with Terraform and automated onboarding workflows, cutting onboarding time 10%.

### SPECIAL PROJECTS

- **Personal Homelab Platform (2024 – Present)** Multi-node Kubernetes platform (Proxmox/K3s) with GitOps (ArgoCD/Terraform), VyOS gateway, Suricata, local LLM inference with Ollama, and full Prometheus/Grafana/Loki observability; agentic workflows read observed log errors and performance metrics to drive stability and scaling tests.
- **ark31.info (2025 – Present)** Personal site and portfolio: Hugo with a custom theme and a Go backend on GCP Cloud Run.

### CERTIFICATIONS

AWS Certified Solutions Architect – Associate

### EDUCATION

**Virginia Commonwealth University, Richmond, VA:** _Bachelor of Science, Sociology_
