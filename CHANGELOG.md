# Changelog

## Unreleased — HoucineDev fork

### Platform
- **Kubernetes 1.37:** lite profile runs `rancher/k3s:v1.37.4-k3s1` with `kubectl v1.37.4`; the k3s data volume is now versioned per minor (`k3s-data-v137`) so an old datastore is never upgraded across several minors.
- **Web toolchain:** Vite 8 + Node 22 (`npm audit`: 0 vulnerabilities).
- **CI:** `gofmt` check added, `go test -race` restored for all packages.
- **Server:** session reset and session start no longer race; a quick reset → start could delete the new session's namespaces.
- **Tests:** unit tests for the WebSocket terminal framing (`internal/terminal`).
- **`scripts/live_lab_check.py`:** seeds, solves and grades labs on the real cluster.

### Content
- Domain weights for CKA, CKS, KCNA and KCSA aligned with the published Linux Foundation curricula; KCSA re-tagged into its six official domains, KCNA observability folded into Cloud Native Architecture.
- Lab fixes found by live verification: `ckad-lite` q06, q15, q16; `cka-lite` q06, q07, q21, q22, q40, q60; `cks-lab` q32; literal newlines in `jsonpath` output templates in 9 solutions.
- Fixed a dead Gateway API documentation link.

### Profiles
- **Stable node name:** the k3s node is now always `kf-node`. Before, every `down`/`up` registered a new node and left the previous one behind as `NotReady`; leftover stale nodes are removed at startup.
- **`full` profile:** no longer hides the built web UI behind an empty host mount. It still creates no cluster, so it is marked experimental and removed from the installer menus.

### Fork
- Installers, updater and docs point at `HoucineDev/kube-forge`; upstream Homebrew/Scoop/WASM-demo references and the `dev` channel removed; Podman removed from the Linux installer menu (the launcher needs the `docker` CLI); new banner.

## v0.7.1 — 2026-12-30

### Highlights
- **6 original exam banks / 243 questions (163 hands-on labs + 80 MCQs):**
  - Added **`banks/capstone-incidents/`** — **20** chained multi-file/multi-resource SEV-1 production outage simulations spanning Traffic & Gateway, Control Plane & Node Recovery, RBAC & Zero-Trust, Storage & Stateful Recovery, and Observability/Quota/Autoscaling.
  - Upgraded ALL **143** existing hands-on labs to **3-tier progressive hints** (`Where to look` → `How to inspect` → `Fix strategy`).
  - Aligned `exam.json` `weight == sum(checks.json.points)` across **100%** of hands-on labs (fixed 56 mismatches).
  - Passed strict **3-phase CI verification** across all **163/163** hands-on labs and alternate-seed template checks (`a1b2c3`, `deadbe`).
- **Behavioral & Format-Aware Grading Engine (`internal/grader/behavioral.go`):**
  - Added pure Go stdlib checks: `regex_match`, `json_key`, `yaml_key` (indentation-aware dot paths with array indices), `ini_value` / `systemd_directive`, `command_exit`, and `tcp_listen`, with `absent` and `minLines` anti-stub protection.
- **Live File Inspector, Unified Diff & `Δ N changed` (`internal/diff/diff.go`, `FileEditorModal.tsx`):**
  - Baseline snapshot tracking across start/reset/re-seed, `GET /api/system/file`, `PUT /api/system/file`, `GET /api/system/file/diff`, `GET /api/system/diff-summary`.
  - **View | Edit | Diff vs Initial** tabs with color-coded unified diff and **Save & Re-check**.
- **Global Modals, Settings & Custom Lab Builder:**
  - `CommandPaletteModal` (`⌘K`), `SettingsModal` (`⚙ Settings`: Guided/Strict presets, feature toggles, terminal font size slider, Dark/Light theme, Export/Import Notes & Bookmarks, **Check for Updates**), and **`+ Create Lab`** Custom Lab Builder (`.kubeforge-lab.json`).
  - Exact Pause/Resume timer (`pausedAtRef = Date.now()`) and **Export PIR (.md)** Post-Incident Review on Results.
- **Skill Trees, Spaced Repetition (SRS), Topology SVG & Chaos Drills:**
  - Chronological streak-based SRS scheduler (`1d → 3d → 7d → 14d → 30d`, `GET /api/srs/due`).
  - Career Skill Trees (`GET /api/roadmaps`) with downloadable `kube-forge-certificate.svg`.
  - Live interactive **Topology SVG** + one-click **Chaos Fault Drills & Heal All** (`GET /api/topology`, `POST /api/chaos/inject`, `POST /api/chaos/heal`).
  - Multi-service Docker stack in `deploy/topology/` (`./kf topology-up|topology-down|topology-status`).
- **Per-User OTA Update System (`internal/updater/`, `otaUser.ts`, `UpdateBanner.tsx`):**
  - Checks both GitHub Releases semver and branch commits (`updateReason: release | commit | preview`) with direct browser fallback.
  - Per-user `localStorage` snooze (**Remind Me Later (30m)**) and **Skip This Version**, 60s poll + `focus` + `visibilitychange`, and persistent bottom-right **`↑ Update vX.Y.Z`** floating pill.
- **CI & Automated Standalone Releases:**
  - Added `scripts/smoke_check.py`, `scripts/ui_smoke.mjs`, upgraded `.github/workflows/ci.yml`, added `.github/workflows/release.yml` publishing standalone `.tar.gz`/`.zip` bundles + raw binaries + `SHA256SUMS.txt` + macOS Gatekeeper notice.
  - Vite `manualChunks` code-splitting (`index.js` down to ~102 kB, zero >500 kB warnings).

## v0.5.0 — 2026-12-29
- Live-cluster lab conversion across CKA/CKAD/CKS, Retry Failed Tasks (fresh names & namespaces), Training history recording, direct OTA updates, Apple `container` support, Cloudflare Worker CORS registry mirror for Tabernetes WASM.

## v0.4.0 — 2026-12-28
- Automated installers/uninstallers for macOS, Linux, and Windows, Homebrew tap & Scoop bucket support, 220 original tasks.
