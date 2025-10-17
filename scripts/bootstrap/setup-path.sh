#!/bin/bash

echo "🔧 Setting up Go tools PATH"
echo "=========================="

GO_BIN_PATH="$(go env GOPATH)/bin"

# Check if already in PATH
if [[ ":$PATH:" == *":$GO_BIN_PATH:"* ]]; then
    echo "✅ Go bin directory already in PATH"
    exit 0
fi

echo "📂 Go bin path: $GO_BIN_PATH"
echo ""

# Detect shell
SHELL_NAME=$(basename "$SHELL")
case $SHELL_NAME in
    "bash")
        PROFILE_FILE="$HOME/.bashrc"
        if [[ "$OSTYPE" == "darwin"* ]]; then
            PROFILE_FILE="$HOME/.bash_profile"
        fi
        ;;
    "zsh")
        PROFILE_FILE="$HOME/.zshrc"
        ;;
    "fish")
        PROFILE_FILE="$HOME/.config/fish/config.fish"
        ;;
    *)
        PROFILE_FILE="$HOME/.profile"
        ;;
esac

echo "🐚 Detected shell: $SHELL_NAME"
echo "📝 Profile file: $PROFILE_FILE"
echo ""

# Add to PATH
PATH_EXPORT="export PATH=\$PATH:$GO_BIN_PATH"

if [ -f "$PROFILE_FILE" ]; then
    if grep -q "$(go env GOPATH)/bin" "$PROFILE_FILE"; then
        echo "✅ Go bin path already configured in $PROFILE_FILE"
    else
        echo "➕ Adding Go bin path to $PROFILE_FILE"
        echo "" >> "$PROFILE_FILE"
        echo "# Go tools" >> "$PROFILE_FILE"
        echo "$PATH_EXPORT" >> "$PROFILE_FILE"
        echo "✅ Added to $PROFILE_FILE"
    fi
else
    echo "📝 Creating $PROFILE_FILE"
    echo "# Go tools" > "$PROFILE_FILE"
    echo "$PATH_EXPORT" >> "$PROFILE_FILE"
    echo "✅ Created $PROFILE_FILE"
fi

echo ""
echo "🎉 PATH setup completed!"
echo ""
echo "To apply changes:"
echo "  source $PROFILE_FILE"
echo "  # OR restart your terminal"
echo ""
echo "To verify:"
echo "  which staticcheck"
echo "  which goimports"
