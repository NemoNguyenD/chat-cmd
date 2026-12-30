#!/usr/bin/env bash
# Dựng bản phát hành: ./dung.sh 1.0.0   -> ban-cai/
# GitHub Actions tự chạy file này khi có tag v*; chạy tay cũng được nếu máy có Go.
set -euo pipefail
cd "$(dirname "$0")/may-khach"
v="${1:?thieu phien ban, vi du: ./dung.sh 1.0.0}"
dc="$(tr -d '[:space:]' < dia-chi.txt)"
[[ "$v" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Phien ban phai co dang 1.0.0"; exit 1; }
[[ "$dc" =~ ^wss://[a-z0-9.-]+$ ]] || { echo "may-khach/dia-chi.txt chua co dia chi server. Chay dua-server-len.ps1 truoc."; exit 1; }
ra=../ban-cai; rm -rf "$ra"; mkdir -p "$ra"
dung() { CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags "-s -w -X main.phienBan=$v" -o "$ra/$3" .; }
dung windows amd64 chat-windows.exe
dung windows arm64 chat-windows-arm64.exe
dung windows 386   chat-windows-32bit.exe
dung darwin  arm64 chat-mac-arm64
dung darwin  amd64 chat-mac-x86_64
cd "$ra"; sha256sum chat-* > SHA256SUMS.txt; cat SHA256SUMS.txt
