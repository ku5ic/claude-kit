---
name: audit-infra
description: Review a target's infrastructure files against the kit's checklists
argument-hint: "<file, directory, or none for the whole repo>"
allowed-tools:
  - Bash(git log *)
  - Bash(kit code-graph *)
  - Bash(kit scratch-dir *)
---

# /audit-infra

Review of the infrastructure files a target holds against the kit's own checklists.

## Run

Resolve a linked ticket or doc as `skills/investigate` step 0 describes, then work this file's procedure on the resolved arguments per `skills/kit-rules/reference/subagents.md` section 4, and write the report yourself. Then run the report-format skill's Runtime checks yourself, and reply per `skills/kit-rules/reference/output.md` section 3.

## Prerequisites

- Run `kit code-graph files <directory> > <raw>/files.tsv`, `<raw>` being the report's path without `.md`. Its `infra` rows are the files to review, and `fd` finds the shell scripts and cron jobs that provision or back up. With none of the kinds below, stop and say so.

## Procedure

1. Scan, when the tool is installed. Each hit is a candidate, so read its line before it's a finding, and report hits with one cause as one finding. The Scope line names a missing tool.
   - `trivy config --skip-check-update --quiet --format json --output <raw>/trivy.json <target>` covers Dockerfiles, Terraform and OpenTofu, Kubernetes, and Helm. When a `.tf` or `.tofu` file has a module `source` that isn't a local path, `trivy` downloads the module, so the scan goes under "Needs a runtime check".
   - `shellcheck -f json <scripts> > <raw>/shellcheck.json` covers the shell scripts. It exits 1 when it finds something.
2. For each kind present, load its skill and read its `reference/anti-patterns.md` first, or its Anti-patterns section where it has none, then every reference its table names for what the files do:

| Files | Skill |
| --- | --- |
| `Dockerfile*`, `*.dockerfile`, `compose*.y*ml`, `docker-compose*.y*ml`, `.dockerignore` | `docker-patterns` |
| `*.tf`, `*.tofu`, `*.tfvars`, `.terraform.lock.hcl` | `opentofu-patterns` |
| nginx config, systemd units, firewall rules, Ansible playbooks, cloud-init, provisioning scripts | `vps-provisioning`, and `bash-patterns` for a shell script |
| backup scripts, and the cron or systemd timer jobs that run them | `backup-patterns` |
| Kubernetes manifests, `kustomization.yaml`, Helm charts | none, so the report says the kit has no checklist for them. Check the pods against the Baseline policy of Kubernetes' Pod Security Standards, in Severity below |

3. Read each file and check it against the loaded references. A secret committed in one of these files is a `failure`, named redacted.
4. CI workflows are `/audit-ci`'s job. Name it as the next step when the repo has CI files.
5. Anything that needs the live system (an open port, a running container's user, the state file) goes under "Needs a runtime check". Run no `plan`, `apply`, `docker build`, or provisioning tool here; a `plan` can be offered afterwards as a runtime check.

## Not a finding

- A default password in a service only a dev profile or a dev-named file starts. Name it as `info`.
- A `trivy` hit on hardening nobody asked for, such as a missing CPU limit, a UID under 10,000, or a control only Kubernetes' stricter Restricted policy asks for. All of those on one file are one `info` finding.
- A rule the loaded reference marks optional or situational, when the file's own comment gives the reason.

## Severity

A loaded reference's rating for the rule a file breaks wins. Where it rates none:

- `failure`: a committed secret, a database or admin port open to every address, a container that runs as root and takes network input, or a pod that breaks the Baseline policy: privileged, a host network, PID, or IPC namespace, a `hostPath` volume, a host port, or an added capability such as `SYS_ADMIN` or `NET_ADMIN`.
- `warning`: an unpinned base image or provider version, or a service with no health check or restart policy. In Kubernetes, the health check is the pod's probes, not the image's `HEALTHCHECK`.
- `info`: hygiene with no exposure, such as a missing `.dockerignore` entry for docs.

## Output per finding

- What it is, with `file:line`
- Evidence: the quoted lines, and the reference rule they break or the scanner's rule id
- Severity: the loaded reference's rating, else the Severity section above, in the report-format skill's levels
- Fix: the replacement lines

## Output file

Load the report-format skill and use its format. Write to the path `kit scratch-dir infra <target-slug>` prints.

Arguments: `$ARGUMENTS`
