#!/bin/bash
# Release GridShare
set -e

if [ -z "$1" ]; then
    echo "Usage: ./release.sh <version>"
    echo "Example: ./release.sh v0.1.0"
    exit 1
fi

VERSION=$1
echo "🚀 Releasing GridShare $VERSION"

# Validate version format
if [[ ! "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9.]+)?$ ]]; then
    echo "❌ Invalid version format. Use semantic versioning (e.g., v1.2.3 or v1.2.3-rc.1)"
    exit 1
fi

# Check for uncommitted changes
if ! git diff --quiet; then
    echo "❌ Uncommitted changes detected. Please commit or stash them first."
    exit 1
fi

# Build all components
echo "📦 Building all components..."
./scripts/build-all.sh

# Create git tag
echo "🏷️  Creating tag $VERSION..."
git tag -a "$VERSION" -m "Release $VERSION"

# Push tag
echo "📤 Pushing tag to remote..."
git push origin "$VERSION"

echo ""
echo "✅ Release $VERSION created!"
echo "GitHub Actions will automatically build and publish artifacts."
