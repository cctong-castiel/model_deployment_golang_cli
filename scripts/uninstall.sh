#!/usr/bin/env bash

set -e

INSTALL_PATH="$HOME/.local/bin/deploy-cli"

echo "Uninstalling deploy-cli..."

if [ -f "$INSTALL_PATH" ]; then
    rm -f "$INSTALL_PATH"
    echo "✓ Removed $INSTALL_PATH"
else
    echo "✓ No installation found at $INSTALL_PATH"
fi

echo "deploy-cli successfully uninstalled."