# Setup Guide

This guide helps you set up `mdock` from scratch on Linux.

## 1) Install system dependencies

```bash
sudo apt update
sudo apt install -y golang-go iproute2 util-linux iptables
```

- `iproute2` provides `ip`
- `util-linux` provides `nsenter`
- `iptables` is needed for outbound NAT from containers

## 2) Clone/open project

```bash
cd ~
git clone <your-repo-url> mdock
cd mdock
```

## 3) Build mdock

```bash
go build -o mdock ./cmd/mdock
```

## 4) Optional: make `mdock` a global command

```bash
sudo ln -sf /home/manohar/mdock/mdock /usr/local/bin/mdock
```

## 5) Prepare base image rootfs (Alpine)

```bash
mkdir -p images/alpine/rootfs
cid="$(docker create alpine:latest)"
docker export "$cid" | sudo tar -C images/alpine/rootfs -xvf -
docker rm "$cid"
```

## 6) Fix DNS for build-time RUN commands

```bash
sudo cp /etc/resolv.conf images/alpine/rootfs/etc/resolv.conf
```

## 7) Build your app image

```bash
sudo ./mdock build flask-app ./project1
```

## 8) Run container

```bash
sudo ./mdock run flask-app
```

## 9) Get container ID and IP

```bash
sudo ./mdock ps
```

## 10) Access Flask app from host

```bash
curl http://<container-ip>:5000/
curl http://<container-ip>:5000/health
```

## 11) Exec into running container

```bash
sudo ./mdock exec <container-id> /bin/sh
```

## 12) Stop and remove container

```bash
sudo ./mdock stop <container-id>
sudo ./mdock rm <container-id>
```

## Useful cleanup

If old overlay mounts block deletion:

```bash
mount | grep '/home/manohar/mdock/containers/.*/merged'
sudo umount -l <merged-path-if-needed>
sudo rm -rf containers/*
```
