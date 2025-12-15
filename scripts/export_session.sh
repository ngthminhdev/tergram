#!/bin/bash
# Export Telegram session for backup

SESSION_FILE="$HOME/.tergram/session.json"

if [ ! -f "$SESSION_FILE" ]; then
    echo "Error: Session file not found at $SESSION_FILE"
    exit 1
fi

echo "==================================="
echo "Telegram Session Backup"
echo "==================================="
echo ""
echo "Session file: $SESSION_FILE"
echo "File size: $(du -h "$SESSION_FILE" | cut -f1)"
echo "Last modified: $(stat -f "%Sm" -t "%Y-%m-%d %H:%M:%S" "$SESSION_FILE")"
echo ""
echo "AuthKey (keep SECRET!):"
jq -r '.Data.AuthKey' "$SESSION_FILE"
echo ""
echo "DC: $(jq -r '.Data.DC' "$SESSION_FILE")"
echo "Expires: $(date -r $(jq -r '.Data.Config.Expires' "$SESSION_FILE") 2>/dev/null || echo 'N/A')"
echo ""
echo "==================================="
echo "To restore on another machine:"
echo "  mkdir -p ~/.tergram"
echo "  cp session.json ~/.tergram/"
echo "==================================="
