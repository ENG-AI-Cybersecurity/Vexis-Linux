# 🚀 Vexis Linux - Cybersecurity Labs Platform

<div align="center">

```
 ██╗   ██╗███████╗██╗  ██╗██╗███████╗
 ██║   ██║██╔════╝╚██╗██╔╝██║██╔════╝
 ██║   ██║█████╗   ╚███╔╝ ██║███████╗
 ╚██╗ ██╔╝██╔══╝   ██╔██╗ ██║╚════██║
  ╚████╔╝ ███████╗██╔╝ ██╗██║███████║
   ╚═══╝  ╚══════╝╚═╝  ╚═╝╚═╝╚══════╝
```

**The Hybrid Cyber-Range Platform**  
*Professional Training • Secure Isolation • Dual Interfaces*

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-blue)](https://github.com/Vexis Linux/Vexis Linuxlinux)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)

</div>

---

## 🎯 One Brain, Two Faces

Vexis Linux offers a unique **Hybrid Architecture**:

| **The TUI (CLI)** 📟 | **The GUI (Desktop)** 🖥️ |
|-------------------|----------------------|
| Built for Speed & Servers | Built for Learning & Visuals |
| SSH Compatible | Drag & Drop Experience |
| 100% Keyboard Driven | Modern VS Code-like Design |
| **Available Now** | **Coming Soon (Wails)** |

---

## 🌟 Core Features

- **🔒 Secure Isolation**: Labs run in isolated environments (WSL2/KVM/VF)
- **⚡ High Performance**: Native virtualization integration
- **📦 Mission Packs**: Signed, DRM-protected training scenarios
- **🔄 Shared State**: Seamlessly switch between CLI and GUI


---

## 🛠️ Architecture

```
Vexis Linux/
├── cmd/
│   ├── Vexis Linux/              # Main CLI/TUI application
│   └── Vexis Linuxd/             # Background daemon (coming soon)
│
├── internal/
│   ├── engine/             # Platform-specific virtualization engines
│   │   ├── engine.go       # Engine interface (contract)
│   │   ├── wsl2_windows.go # Windows: WSL2 Direct API
│   │   ├── kvm_linux.go    # Linux: KVM/libvirt (planned)
│   │   └── vf_darwin.go    # macOS: Virtualization.framework (planned)
│   │
│   ├── security/           # Security and isolation
│   │   ├── isolation.go    # seccomp, capabilities, namespaces
│   │   └── drm.go          # License verification, hardware binding
│   │
│   └── labs/               # Lab management
│       ├── manager.go      # Lab lifecycle
│       ├── manifest.go     # Pack manifest parsing
│       └── registry.go     # Installed packs registry
│
├── ui/
│   └── tui/                # Terminal UI (Bubbletea)
│       └── app.go          # VS Code-like interface
│
└── packs/                  # Mission packs directory
```

---

## 🚀 Quick Start

### Prerequisites

- **Windows**: WSL2 enabled (`wsl --install`)
- **Linux**: KVM installed (`apt install qemu-kvm`)
- **macOS**: macOS 11+ (Big Sur or later)
- **Go 1.22+** for building from source

### Installation

```bash
# Clone the repository
git clone https://github.com/Vexis Linux/Vexis Linuxlinux.git
cd Vexis Linuxlinux

# Install dependencies
go mod download

# Build
go build -o Vexis Linux.exe ./cmd/Vexis Linux

# Or use make
make build-windows
```

### Usage

```bash
# Start TUI (recommended)
./Vexis Linux.exe

# Start CLI mode
./Vexis Linux.exe --cli

# Manage labs
./Vexis Linux.exe lab list
./Vexis Linux.exe lab create mylab
./Vexis Linux.exe lab start mylab

# Install mission packs
./Vexis Linux.exe pack install wifi-hacking.vx
```

---

## 🔧 Configuration

### Isolation Levels

| Level | Description | Use Case |
|-------|-------------|----------|
| `minimal` | Basic namespaces | Development, testing |
| `standard` | + seccomp, capabilities | Normal training |
| `strict` | + read-only root, network policy | Sensitive scenarios |
| `paranoid` | Full VM-like isolation | Maximum security |

```bash
# Set isolation level
./Vexis Linux.exe --isolation strict lab create secure-lab
```

---

## 📦 Mission Packs

Mission packs are `.vx` files containing:
- Pre-configured rootfs images
- Security tools (Aircrack, Hashcat, Metasploit, etc.)
- Training scenarios with challenges
- CTF-style flags

### Pack Manifest Example

```yaml
id: wifi-hacking-lab
name: WiFi Hacking Lab
version: 1.0.0
author: Vexis Linux Team
price: 15.00

requirements:
  min_ram: 512
  min_disk: 2048

rootfs: kali-wifi.tar.gz

tools:
  - aircrack-ng
  - hashcat
  - wifite

scenarios:
  - id: wep-crack
    name: Crack WEP Encryption
    difficulty: beginner
```

---

## 🛡️ Security

- **RSA-2048 Pack Signing**: All paid packs are cryptographically signed
- **Hardware Binding**: Licenses are bound to specific devices
- **Offline Grace Period**: 7 days of offline usage
- **Seccomp Filtering**: System call whitelist for labs
- **Capability Dropping**: Minimal privileges for containers

---

## 🗺️ Roadmap

- [x] WSL2 Engine (Windows)
- [x] TUI Interface
- [x] Lab Management
- [x] Pack System
- [ ] KVM Engine (Linux)
- [ ] Virtualization.framework (macOS)
- [ ] WebCodecs Streaming
- [ ] GUI (Tauri/Wails)
- [ ] Cloud Sync
- [ ] Marketplace

---

## 📄 License

MIT License - See [LICENSE](LICENSE) for details.

---

## 🤝 Contributing

Contributions are welcome! Please read our [Contributing Guide](CONTRIBUTING.md) for details.

---

<div align="center">

**Built with ❤️ for the cybersecurity community**

</div>
