#!/usr/bin/env bash

set -e

INSTALL_PATH="$HOME/.local/bin/dsia-cli"

echo "Uninstalling dsia-cli..."

if [ -f "$INSTALL_PATH" ]; then
    rm -f "$INSTALL_PATH"
    echo "✓ Removed $INSTALL_PATH"
else
    echo "✓ No installation found at $INSTALL_PATH"
fi

echo "dsia-cli successfully uninstalled."