# SnippetCLI 💻

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go )](https://golang.org/ )
[![License](https://img.shields.io/badge/License-MIT-blue.svg )](https://opensource.org/licenses/MIT )

*Read this in [English](#english) | Leia em [Português](#português)*

---

## <a id="english"></a> 🇬🇧 English

**SnippetCLI** is a Local-First command-line tool and Web Dashboard designed to help developers save, search, and sync their most used terminal commands and code snippets.

Built with **Go** and **SQLite** for blazing-fast local performance, it features a two-way synchronization engine that pushes and pulls your snippets to a Cloud PostgreSQL database, making them accessible via a modern React Web Dashboard.

### ✨ Features

* **Local-First Architecture:** Works 100% offline. Saves data to a local SQLite database instantly.
* **Two-Way Sync:** Smart synchronization with the cloud using timestamps and Upsert conflict resolution.
* **Auto-Clipboard:** Searching for a snippet automatically copies the command to your clipboard.
* **Tagging System:** Organize your snippets with multiple tags.
* **Cross-Platform:** Compiles to a single, fast binary for Windows, macOS, and Linux.

### 🚀 Getting Started

**1. Build the CLI**

```bash
go build -ldflags="-s -w" -o snippet
