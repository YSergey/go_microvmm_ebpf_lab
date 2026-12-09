# AGENTS.md — `go_microvmm_ebpf_lab` Operating Contract

## 1. Repository Role & Verification

`go_microvmm_ebpf_lab` is a Go experimentation repository for a minimal macOS `Hypervisor.framework` VMM and Linux eBPF experiments.

- Run tests from the repository root via `./scripts/test_hvf.sh`.
- **Strictly Forbidden**: Never execute any `git` command. All Git operations are performed exclusively by the human repository owner.

## 2. Hippocampal DB Search & Historical Archive Lookup

This repository maintains a local hippocampal SQLite database at `.neuro_harness/harness.db` (primary latest state mirrored to Cloudflare D1 `go-external-sandbox-prod-database`, `project_key = go_microvmm_ebpf_lab`).

- **Current code, graph & memory search**: Before raw `grep`/`rg`, query `.neuro_harness/harness.db` via `pydantic-neuro-harness code-search "<query>" --workspace .`, `code-graph "<symbol>" --workspace .`, `memory-search "<query>" --workspace .`, or `sqlite3 -readonly .neuro_harness/harness.db "<SQL>"`.
- **Past history lookup (AWS DynamoDB + Cloudflare R2)**: Historical snapshots are archived in Cloudflare R2 bucket `pydantic-neutal-harness-hippocampus-backup` (`snapshots/sandbox/go_microvmm_ebpf_lab/`) and cataloged in AWS DynamoDB table `go-external-sandbox-prod-manifest` under Partition Key `pk = PROJ#go_microvmm_ebpf_lab` (`sk = MANIFEST` / `SNAP#<seq>`).
  ```bash
  aws-vault exec <your-profile> -- pydantic-neuro-harness backup-list --workspace . --group sandbox --project-key go_microvmm_ebpf_lab
  aws-vault exec <your-profile> -- pydantic-neuro-harness backup-pull --workspace . --group sandbox --project-key go_microvmm_ebpf_lab --seq <N> --output /tmp/restored_microvmm_seq_<N>.db
  sqlite3 -readonly /tmp/restored_microvmm_seq_<N>.db "SELECT note_id, topic_key, title FROM memory_notes ORDER BY note_id DESC LIMIT 20;"
  ```
