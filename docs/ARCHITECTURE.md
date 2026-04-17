# mdock Technical Concepts

This document explains the core Linux and Go concepts used in `mdock`.

## 1) Process Isolation with Namespaces

When `mdock run` starts a container process, it uses namespace clone flags:

- `CLONE_NEWUTS` - isolated hostname/domain
- `CLONE_NEWPID` - isolated process tree (container sees its own PID 1)
- `CLONE_NEWNS` - isolated mount table
- `CLONE_NEWNET` - isolated network stack

Why this matters:

- The container process gets a separate view of system identity, processes, mounts, and network.
- Host and container state can differ while sharing one kernel.

## 2) Filesystem Isolation with `chroot`

In the child runtime path:

1. `chroot(rootfs)` changes the process root directory.
2. `chdir("/")` enters that new root.
3. `/proc` is mounted inside the container root.

Effect:

- Absolute paths (`/bin/sh`, `/etc/...`) are resolved from container rootfs, not host rootfs.

Important:

- `chroot` is not a full security boundary by itself.
- It is combined with namespaces to model container-like behavior.

## 3) OverlayFS for Writable Containers

Each container gets:

- `lowerdir`: image rootfs
- `upperdir`: container write layer
- `workdir`: OverlayFS work dir
- `merged`: mounted combined view

Read behavior:

- File exists in lower only -> read from lower

Write behavior:

- First write copies object to upper (`copy-up`)
- Future reads/writes use upper version

Benefit:

- Many containers can share one read-only base image while keeping isolated writes.

## 4) Image Build Model (`MdockFile`)

Current instructions:

- `FROM`
- `COPY`
- `RUN`
- `CMD`

Build flow:

1. `FROM` copies base image rootfs into target image rootfs.
2. `COPY` copies build-context files into image rootfs.
3. `RUN` executes inside image rootfs (`chroot ... /bin/sh -c ...`).
4. `CMD` is persisted in image config JSON.

Implementation details:

- Symlinks are preserved during copy to keep Linux rootfs semantics.
- File mode bits are preserved so executables remain executable.

## 5) Container Networking

### Core pieces

- Network namespace per container
- Bridge on host: `mdock0`
- One veth pair per container:
  - host end attached to bridge
  - peer moved into container netns as `eth0`

### Addressing

- Bridge/gateway: `10.200.0.1/24`
- Container IP: `10.200.0.x/24`
- Default route via `10.200.0.1`

### Outbound internet (NAT)

- Enables `net.ipv4.ip_forward=1`
- Adds NAT MASQUERADE for subnet `10.200.0.0/24` when iptables exists

If iptables missing:

- Isolation still works
- Outbound internet may fail

## 6) Resource Control with cgroups

Current code writes limits under `/sys/fs/cgroup/mydocker`:

- `memory.max`
- `pids.max`
- target process PID in `cgroup.procs`

This demonstrates core cgroup wiring, though currently shared path usage is simplistic.

## 7) Exec into Running Containers

`mdock exec` uses `nsenter` against target container PID and joins:

- mount namespace (`-m`)
- uts namespace (`-u`)
- pid namespace (`-p`)
- ipc namespace (`-i`)
- net namespace (`-n`)

Then executes requested command with connected stdio.

Result:

- Command runs in the running container's isolated context.

## 8) State and Metadata

Per-container metadata is stored in `containers/<id>/config.json` with fields like:

- `id`, `pid`, `status`
- `imageName`, `command`
- `ip`, `hostVeth`

Runtime updates status on exit, and `ps` reconciles stale running states by checking live PID.

## 9) Go-Specific Design Concepts Used

- Package-oriented separation (`image`, `container`, `network`, `runtime`, `overlay`, `cgroup`)
- Error-first control flow (`if err != nil`)
- `os/exec` for privileged Linux command integration (`ip`, `nsenter`, `iptables`)
- JSON marshaling for metadata
- `filepath`-safe path handling
- Defer-based cleanup for mount/network resources

## 10) Practical Caveats

- Many operations require root privileges.
- Namespace/mount/network behavior can differ across distros/kernels.
- Rootfs content and DNS files strongly affect `RUN` behavior during build.
- Improper shutdown can leave overlay mounts busy; manual unmount may be needed.
