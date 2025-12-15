# Fix WezTerm UTF-8 Encoding Issue

## Problem
Vietnamese characters with diacritics (ă, ắ, ặ, etc.) are corrupted when typed directly in WezTerm terminal.

Example:
- Typing "bắt" produces bytes: `[98 196 225 186 175 116]` (invalid UTF-8)
- Should produce bytes: `[98 225 186 175 116]` (valid UTF-8)

## Root Cause
WezTerm is not configured to use UTF-8 encoding for keyboard input.

## Solution

### Option 1: Configure WezTerm (Recommended)

Edit your WezTerm config file (`~/.wezterm.lua` or `~/.config/wezterm/wezterm.lua`):

```lua
local wezterm = require 'wezterm'

return {
  -- Ensure UTF-8 encoding
  set_environment_variables = {
    LANG = 'en_US.UTF-8',
    LC_ALL = 'en_US.UTF-8',
  },
  
  -- Optional: Check current encoding
  -- You can verify with: echo $LANG
}
```

Then restart WezTerm.

### Option 2: Set in Shell Profile

Add to your `~/.zshrc`:

```bash
export LANG=en_US.UTF-8
export LC_ALL=en_US.UTF-8
```

Then run: `source ~/.zshrc`

### Option 3: Workaround - Use Editor Input

For now, continue using the editor option (nano/vim) which correctly handles UTF-8:
- In test-telegram: Choose option 4 → option 2
- This opens nano with proper UTF-8 encoding

## Verify Fix

After applying the fix, test:

```bash
# Check locale
locale

# Should show:
# LANG=en_US.UTF-8
# LC_ALL=en_US.UTF-8
# LC_CTYPE=en_US.UTF-8

# Test in test-telegram
./tmp/test-telegram
# Option 4 → Option 1 → Type "bắt"
# Should show: UTF-8 valid (input): true
```

## Expected Bytes

Correct UTF-8 encoding for "bắt":
- 'b' = [98]
- 'ắ' = [225 186 175]
- 't' = [116]
- Total: 5 bytes (not 6)
