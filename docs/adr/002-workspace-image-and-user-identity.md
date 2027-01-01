# ADR 002: Workspace Image and In-Container User Identity

**Status:** Accepted; session startup superseded by [ADR 004](004-independent-sessions-and-workspace-lifecycle.md)

Direct SSH startup and the passwd home `/home/workspace` are specified in
[ADR 005](005-direct-ssh-backend.md).

**Date:** 2026-05-27

---

## Context

The initial workspace pod ran whatever image was configured (`shellImage`) with a
fixed shell command (`shellCommand`). This meant users always landed as `root` (or
the image's default user), regardless of who they were. There was no Homebrew or
other tooling pre-installed.

Two problems to solve:

1. **User experience** — running as `root` inside every workspace is surprising and
   unnecessary. The SSH username is already known at pod-creation time and should
   be reflected inside the container.
2. **Tooling** — a bare `ubuntu` image provides no package manager beyond `apt`.
   Users expect to be able to install tools without root friction.

## Decision

### Workspace image (`Dockerfile.workspace`)

A purpose-built workspace image is provided alongside the voidshell server image.
CI builds and publishes it alongside the server image. Local Docker build
instructions remain available for custom images.

The image:

- Bases on `ubuntu:26.04` (current LTS).
- Pre-installs Homebrew at `/home/linuxbrew/.linuxbrew` in a build stage using
  a dedicated `linuxbrew` user (UID/GID 900). Copies the installed prefix into
  the final image owned by the `voidshell` user and `brew` group. Matching
  repository ownership to the runtime UID satisfies Git checks without `safe.directory`
  exceptions. Group-write + setgid permissions allow package installation.
- Installs Git and OpenCode as Homebrew formulae and Codex, Claude Code, and Pi
  as Linux-compatible Homebrew casks. The image's [Pi cask](../../scripts/homebrew/voidshell-pi.rb)
  pins the upstream standalone release for each architecture, avoiding the
  standard formula's separate Node and Python toolchains. Update the cask
  version and both upstream checksums together. Pi extensions sourced from
  npm need a package manager available to the session. The image build
  checks all five binaries as the runtime user.
- Pre-bakes a `voidshell` user (UID 1000, member of the `brew` group) so the
  container starts directly as a non-root user.
- Uses `CMD ["/bin/bash", "-l"]` with no `ENTRYPOINT`; user setup happens at
  image build time, not at container start.

### Terminal capabilities

The image installs `ncurses-term` and compiles `xterm-ghostty` as a compatibility
name for Ubuntu's packaged `ghostty` definition. SSH preserves the client's
original `TERM`; system and Homebrew ncurses applications can resolve it using
the system terminfo database. A build-time `infocmp` check validates the alias.
No terminal emulator or global TERM override is needed. Fresh workspace pods are
required to adopt this image change.

### Env-var bridge: `VOIDSHELL_USER`

voidshell injects `VOIDSHELL_USER=<workspace_name>` into the pod container spec at
creation time. The workspace name is derived from the SSH selector after a
possible `persist.` prefix is removed; no new config field or API surface is
needed.

The logical workspace name is carried in `workspace.Identity.SSHUser`; the env
var is simply the transport that carries it from the Go process into the
container's runtime environment.

### Workspace user (`voidshell`, UID 1000)

A `voidshell` user is pre-baked into the image at UID 1000, a member of the
`brew` group. The image has no `ENTRYPOINT`; it uses `CMD ["/bin/bash", "-l"]`
for standalone image use. In workspace pods, ADR 004 replaces PID 1 with a
keepalive process and starts independent login shells through Kubernetes exec.

### Pod securityContext

voidshell sets `securityContext.runAsUser: 1000` and `runAsNonRoot: true` on the
workspace container. The container therefore never runs as root at any point
during its lifecycle.

### Prompt identity (`/etc/profile.d/voidshell-prompt.sh`)

Alongside `VOIDSHELL_USER`, voidshell injects `USER` and `LOGNAME` set to
`voidshell`, matching the Linux account for UID 1000. Tools such as Homebrew
resolve these variables through the passwd database, so a display-only workspace
name breaks package extraction. A `/etc/profile.d/voidshell-prompt.sh` script sets
`PS1` to `${VOIDSHELL_USER}@\h:\w\$`, so the connecting user sees their selected
workspace name in the prompt. `whoami` still returns `voidshell` (it resolves
UID 1000 from `/etc/passwd`), and `$USER` and `$LOGNAME` return `voidshell`.
Only `VOIDSHELL_USER` and the prompt carry the logical workspace name.

Homebrew is wired into all login shells via `/etc/profile.d/homebrew.sh`, which
is baked into the image at build time.

### UID strategy

All workspace users share UID 1000 inside the container. The username is a
display name; the UID determines file ownership. Persistent workspaces use a
dedicated PVC, while ephemeral workspaces receive a fresh `emptyDir` per pod.

## Consequences

- CI builds both images. Custom images can be built using `Dockerfile.workspace`.
- `shellCommand` configures each independent shell session, defaulting to
  `/bin/bash -l`; it no longer selects the pod main process (ADR 004).
- `/home/workspace` is an `emptyDir` for ordinary selectors and a PVC mount only
for `persist.<workspace>`. Files in both the container layer and an ordinary
workspace disappear when its pod is deleted.
- Homebrew packages installed via `brew install` are also in the container layer
  and therefore ephemeral. This is acceptable for the homelab use-case; users who
  need persistent packages should bake them into a derived image.

## Alternatives considered

- **Fixed non-root user + dynamic username display** — originally rejected because
  the username would be hardcoded and would not match what the user typed. Adopted
  after reconsidering: fixing UID 1000 is acceptable because each workspace has a
  dedicated PVC (no collision risk), and the SSH username is surfaced in the prompt
  via `PS1` and `VOIDSHELL_USER`. This also satisfies `runAsNonRoot`.
- **Kubernetes `securityContext.runAsUser` (dynamic UID)** — rejected because we
  do not know the numeric UID of the SSH user at pod-creation time; we only know
  the string name. The fixed UID 1000 strategy (above) sidesteps this limitation.
- **`useradd` in `shellCommand`** — rejected because it would require the
  `shellCommand` to be a shell script fragment, breaking the clean separation
  between "what image to run" and "what command to run".
- **`initContainer` for user setup** — would allow a dynamic username with a
  non-root main container by writing a modified `/etc/passwd` to a shared
  emptyDir volume. Rejected as over-engineered: a fixed UID 1000 with a
  prompt override delivers the same user experience with a much simpler pod spec.
- **`entrypoint.sh` with `gosu`** — was the initial implementation. Rejected
  because it requires the container to start as root in order to call `useradd`
  and `gosu`, which conflicts with `runAsNonRoot: true`.
