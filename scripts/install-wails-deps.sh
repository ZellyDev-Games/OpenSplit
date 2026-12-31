#!/usr/bin/env bash
set -euo pipefail

# Go tests and lint also compile the Wails webview through cgo.
sudo apt-get update
sudo apt-get install -y build-essential pkg-config \
    libglib2.0-dev libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev \
    libx11-dev libxi-dev
