#!/usr/bin/env bash

set -e

INSTALL_DIR="$HOME/.local/bin"
SOURCE_BINARY="bin/deploy-cli"
TARGET_BINARY="$INSTALL_DIR/deploy-cli"

echo "Installing deploy-cli..."

# Verify source binary exists
if [ ! -f "$SOURCE_BINARY" ]; then
    echo "Error: $SOURCE_BINARY not found."
    exit 1
fi

# Create installation directory
mkdir -p "$INSTALL_DIR"

# Copy binary
cp "$SOURCE_BINARY" "$TARGET_BINARY"

# Make executable
chmod +x "$TARGET_BINARY"

echo "✓ Installed to $TARGET_BINARY"

# Check if ~/.local/bin is in PATH
if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
    echo
    echo "WARNING: $INSTALL_DIR is not in your PATH."
    echo "Add the following to your shell profile:"
    echo
    echo 'export PATH="$HOME/.local/bin:$PATH"'
    echo
fi

echo "Installation completed."