# mdock

A lightweight container runtime written in Go to learn core container internals:

- Linux namespaces (`UTS`, `PID`, `MOUNT`, `NET`)
- `chroot`-based filesystem isolation
- OverlayFS writable container layers
- cgroup resource limits
- Image builds from a custom `MdockFile`
- Bridge + veth networking with per-container IPs
- Container lifecycle and `exec` into running containers

## What This Project Does

`mdock` implements a minimal Docker-like workflow:

- Build an image: `mdock build <image> <context-path>`
- Run a container: `mdock run <image> [command ...]`
- List containers: `mdock ps`
- Stop a container: `mdock stop <container-id>`
- Remove a container: `mdock rm <container-id>`
- Restart a container: `mdock restart <container-id>`
- Exec inside running container: `mdock exec <container-id> <command ...>`

## Repository Layout

- `cmd/mdock/main.go` - CLI entrypoint
- `internal/image/` - image metadata + `MdockFile` parser + image build logic
- `internal/container/` - run/stop/restart/list/remove/exec lifecycle
- `internal/runtime/child.go` - child process setup (`chroot`, mount `/proc`, exec user cmd)
- `internal/overlay/` - OverlayFS mount setup
- `internal/cgroup/` - cgroup limits setup
- `internal/network/` - bridge/veth/netns wiring + NAT setup
- `internal/paths/` - project-root-aware path resolution
- `images/` - built images
- `containers/` - runtime state (pid/config/overlay dirs)

## Requirements

- Linux host
- Go 1.22+ (or similar modern version)
- `sudo` / root privileges for most runtime commands
- Host tools:
  - `ip` (iproute2)
  - `nsenter`
  - `mount` with overlay support
  - `iptables` or `iptables-nft` (optional but needed for outbound NAT)

## Build

```bash
go build -o mdock ./cmd/mdock
```

Optional command setup:

```bash
sudo ln -sf /home/manohar/mdock/mdock /usr/local/bin/mdock
```

Full end-to-end machine setup instructions:

- `docs/SETUP.md`

## Quick Start (Flask Example)

Assume `project1/` has:

- `MdockFile`
- `program.py`

Build image:

```bash
sudo ./mdock build flask-app ./project1
```

Run container:

```bash
sudo ./mdock run flask-app
```

Find container IP:

```bash
sudo ./mdock ps
```

Access from host:

```bash
curl http://<container-ip>:5000/
curl http://<container-ip>:5000/health
```

Exec into container:

```bash
sudo ./mdock exec <container-id> /bin/sh
```

## `MdockFile` Syntax (Current)

Supported instructions:

- `FROM <base-image>`
- `COPY <src> <dst>`
- `RUN <command...>`
- `CMD <command...>`

Example:

```dockerfile
FROM alpine
RUN apk add --no-cache python3 py3-flask
COPY . .
CMD python3 program.py
```

Notes:

- Parsing is whitespace-based (no advanced quote/escape parser yet).
- `RUN` executes via `chroot <rootfs> /bin/sh -c "<command>"`.
- `COPY` destination is constrained to remain inside image rootfs.

## Runtime Architecture

High-level run flow:

1. Parse CLI and resolve image command (`run` arg or image `CMD`).
2. Create overlay mount (`lowerdir=image rootfs`, `upperdir/workdir` per container).
3. Spawn child process with namespaces (`UTS`, `PID`, `MOUNT`, `NET`).
4. Configure network:
   - ensure bridge `mdock0` exists (`10.200.0.1/24`)
   - create veth pair
   - move peer into container netns and rename to `eth0`
   - set container IP (`10.200.0.x`) + default route
   - configure NAT if iptables available
5. Apply cgroup limits.
6. Child enters `chroot`, mounts `/proc`, executes command.
7. On exit, status is updated and network/overlay cleanup is attempted.

## Networking Model

- Bridge: `mdock0`
- Subnet: `10.200.0.0/24`
- Gateway: `10.200.0.1`
- Container interfaces:
  - `lo`
  - `eth0` (veth peer)

Container metadata stores:

- `ip`
- `hostVeth`

If iptables is missing:

- network namespace isolation still works
- container-to-bridge communication still works
- outbound internet may not work

## cgroup Limits (Current Defaults)

Current setup writes in `/sys/fs/cgroup/mydocker`:

- `memory.max = 50000000`
- `pids.max = 20`

This is a global/simple setup today (not yet per-container isolated cgroup dirs).

## Troubleshooting

### 1) `overlay` or mount errors

- Ensure you run with `sudo`.
- Ensure kernel supports overlayfs.

### 2) `Device or resource busy` when deleting `containers/`

Unmount merged dirs first:

```bash
mount | grep '/home/manohar/mdock/containers/.*/merged'
sudo umount <merged-path>
# or lazy unmount:
sudo umount -l <merged-path>
```

### 3) `RUN apk ...` DNS issues in build

- Ensure base rootfs has valid `/etc/resolv.conf`.
- Docker-exported rootfs may contain resolver values that do not work outside Docker netns.

### 4) `nsenter: invalid option -- 'f'`

- Different distros ship different `nsenter` versions.
- Project now avoids non-portable flags by default.

### 5) Permission/ownership issues after running with sudo

```bash
sudo chown -R "$USER":"$USER" /home/manohar/mdock
```

## Current Limitations

- No image layer cache/dedup yet
- Simple `MdockFile` parser (no rich Dockerfile syntax)
- No port publishing (`-p`) yet
- No volumes (`-v`) yet
- Basic container status model
- Minimal security hardening

## Roadmap Ideas

- `logs` and `inspect` commands
- Port mapping (`-p host:container`)
- Volume mounts (`-v host:container`)
- Better restart policies
- Per-container cgroup directories
- Richer `MdockFile` (`ENV`, `WORKDIR`, better parser)

## Documentation

Deep technical explanation:

- `docs/ARCHITECTURE.md`
- Complete setup guide:
  - `docs/SETUP.md`
