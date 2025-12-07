# GDG Devfest 2025 İstanbul

Welcome to the repository used for GDG Devfest 2025 İstanbul.

This repo contains demo projects and supporting material shown during session and workshop.

**Event**: [GDG Devfest 2025 İstanbul](https://devfest.istanbul/)

**Audience**: Developers, students, and tech enthusiasts interested in modern cloud-native development, Go, web technologies, and community projects.

---

**Contents of this repository**

- `demos/` — Example projects used in sessions.
  - `demos/demo-1/` — simple Go demo application.
  - `demos/demo-2/` — second Go demo with README and notes.

---

**Quick start (run demos locally)**

Prerequisites:
- Install Docker (for MongoDB)
- Install Go (recommended: Go 1.25+).
- A terminal (zsh recommended on macOS).

Run demo-1:

```bash
cd demos/demo-1
go run .
```

Run demo-2:

```bash
cd demos/demo-2
go run .
```

If you prefer to build binaries:

```bash
cd demos/demo-1
go build -o demo1
./demo1
```

---

**Contributing**

We welcome small fixes, clarifications, and demo improvements. If you want to contribute:

- Fork the repo, make your change, and open a pull request.
- Keep changes focused and include a short description of what you changed and why.