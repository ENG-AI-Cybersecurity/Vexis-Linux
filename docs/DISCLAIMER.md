# ⚠️ Vexis Linux Security Disclaimer

## Scope of Isolation

VEXIS provides **software-level isolation** using operating system features such as:
- WSL2 (Windows Subsystem for Linux)
- Linux namespaces
- seccomp filtering
- Capability restrictions

## What This Means

1. **Shared Kernel**: Labs run on the same kernel as your host system
2. **Not Air-Gapped**: This is NOT physical isolation
3. **Kernel Vulnerabilities**: A kernel exploit could potentially escape the sandbox

## Recommended Use Cases

✅ Learning and training environments
✅ Development and testing
✅ CTF practice

## NOT Recommended For

❌ Running actual malware samples
❌ Production security testing
❌ Handling sensitive data

## Your Responsibility

By using VEXIS, you acknowledge:
- The isolation is best-effort, not absolute
- You will not run truly malicious code
- VEXIS is not liable for any security incidents

---
*Last updated: 2026-01-21*
