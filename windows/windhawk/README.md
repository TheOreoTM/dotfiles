# Windhawk: invisible taskbar

YASB replaces the Windows taskbar. The taskbar is kept but made invisible and 2px tall.

| Piece | Where | Setting |
|---|---|---|
| Windows auto-hide | Settings > Personalization > Taskbar > Taskbar behaviors | "Automatically hide the taskbar" ON |
| Windows 11 Taskbar Styler (official, Ramen Software) | Windhawk > mod > Details > Advanced > Mod settings | paste `taskbar-styler.json` |
| Taskbar height and icon size (official) | Windhawk > mod > Settings | Taskbar height = 2 |

Known limit: the bottom 2px still belong to the taskbar (that strip is what triggers auto-hide), so clicking the very bottom edge of YASB hits the invisible taskbar. Click slightly higher.

Why not a custom mod or script: Smart App Control blocks unsigned, locally compiled code (both a custom TaskbarHider.exe and a custom Windhawk mod DLL were blocked). Don't turn Smart App Control off; it can only be re-enabled by resetting Windows.

Revert: disable both mods in Windhawk (instant), then untick auto-hide if you want the normal taskbar back.
