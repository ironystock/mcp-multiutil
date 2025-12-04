#!/bin/bash
# Simple test script to verify the build

echo "Building mcp-multiutil..."
go build -o mcp-multiutil .

if [ $? -eq 0 ]; then
    echo "✓ Build successful!"
    echo ""
    echo "Binary created: ./mcp-multiutil"
    echo "Database will be created at: multiutil.db"
    echo ""
    echo "The server is ready to run with MCP-compatible clients via stdio."
else
    echo "✗ Build failed!"
    exit 1
fi
