// ==WindhawkMod==
// @id              journeys-edge-hide-taskbar
// @name            Journey's Edge: hide the taskbar
// @description     Keeps the Windows taskbar hidden on every monitor, for use with a custom bar like YASB
// @version         1.0
// @author          TheOreoTM
// @github          https://github.com/TheOreoTM
// @include         explorer.exe
// @architecture    x86-64
// @compilerOptions -lshell32 -lgdi32
// ==/WindhawkMod==

// ==WindhawkModReadme==
/*
# Journey's Edge: hide the taskbar

Hides the Windows taskbar (main and secondary monitors) and stops Explorer from
bringing it back, so a custom bar like YASB can own the screen edge.

- Turns on taskbar auto-hide so Windows doesn't reserve space for it.
- Blocks Explorer's attempts to show the taskbar (auto-hide hover, notifications, etc.).
- The Win key still opens Start.
- Disable or uninstall the mod to get the normal taskbar back.
*/
// ==/WindhawkModReadme==

#include <windows.h>
#include <shellapi.h>

static bool IsTaskbarWnd(HWND hWnd) {
    if (!hWnd) return false;
    WCHAR cls[64];
    if (!GetClassNameW(hWnd, cls, ARRAYSIZE(cls))) return false;
    return wcscmp(cls, L"Shell_TrayWnd") == 0 ||
           wcscmp(cls, L"Shell_SecondaryTrayWnd") == 0;
}

// ---- hooks: refuse to show taskbar windows -------------------------------

using ShowWindow_t = BOOL(WINAPI*)(HWND, int);
ShowWindow_t ShowWindow_Original;
BOOL WINAPI ShowWindow_Hook(HWND hWnd, int nCmdShow) {
    if (nCmdShow != SW_HIDE && IsTaskbarWnd(hWnd)) return TRUE;
    return ShowWindow_Original(hWnd, nCmdShow);
}

using ShowWindowAsync_t = BOOL(WINAPI*)(HWND, int);
ShowWindowAsync_t ShowWindowAsync_Original;
BOOL WINAPI ShowWindowAsync_Hook(HWND hWnd, int nCmdShow) {
    if (nCmdShow != SW_HIDE && IsTaskbarWnd(hWnd)) return TRUE;
    return ShowWindowAsync_Original(hWnd, nCmdShow);
}

using SetWindowPos_t = BOOL(WINAPI*)(HWND, HWND, int, int, int, int, UINT);
SetWindowPos_t SetWindowPos_Original;
BOOL WINAPI SetWindowPos_Hook(HWND hWnd, HWND after, int x, int y, int cx, int cy, UINT flags) {
    if ((flags & SWP_SHOWWINDOW) && IsTaskbarWnd(hWnd)) flags &= ~SWP_SHOWWINDOW;
    return SetWindowPos_Original(hWnd, after, x, y, cx, cy, flags);
}

// ---- apply / restore on existing taskbars --------------------------------

static void SetAutoHide(HWND tray, bool on) {
    APPBARDATA abd = { sizeof(abd) };
    abd.hWnd = tray;
    LPARAM state = (LPARAM)SHAppBarMessage(ABM_GETSTATE, &abd);
    bool isOn = (state & ABS_AUTOHIDE) != 0;
    if (isOn == on) return;
    abd.lParam = on ? (state | ABS_AUTOHIDE) : (state & ~ABS_AUTOHIDE);
    SHAppBarMessage(ABM_SETSTATE, &abd);
}

static void ForEachTaskbar(void (*fn)(HWND)) {
    HWND main = FindWindowExW(nullptr, nullptr, L"Shell_TrayWnd", nullptr);
    if (main) fn(main);
    HWND sec = nullptr;
    while ((sec = FindWindowExW(nullptr, sec, L"Shell_SecondaryTrayWnd", nullptr)) != nullptr) fn(sec);
}

static void HideOne(HWND hWnd) {
    // Empty region: even if something slips past the hooks, nothing is drawn or clickable.
    SetWindowRgn(hWnd, CreateRectRgn(0, 0, 0, 0), TRUE);
    ShowWindow_Original(hWnd, SW_HIDE);
}

static void ShowOne(HWND hWnd) {
    SetWindowRgn(hWnd, nullptr, TRUE);
    ShowWindow_Original(hWnd, SW_SHOWNA);
}

// ---- Windhawk entry points -----------------------------------------------

BOOL Wh_ModInit() {
    Wh_Log(L"Init");
    Wh_SetFunctionHook((void*)ShowWindow, (void*)ShowWindow_Hook, (void**)&ShowWindow_Original);
    Wh_SetFunctionHook((void*)ShowWindowAsync, (void*)ShowWindowAsync_Hook, (void**)&ShowWindowAsync_Original);
    Wh_SetFunctionHook((void*)SetWindowPos, (void*)SetWindowPos_Hook, (void**)&SetWindowPos_Original);
    return TRUE;
}

void Wh_ModAfterInit() {
    HWND main = FindWindowExW(nullptr, nullptr, L"Shell_TrayWnd", nullptr);
    if (main) SetAutoHide(main, true);
    ForEachTaskbar(HideOne);
}

void Wh_ModUninit() {
    Wh_Log(L"Uninit");
    ForEachTaskbar(ShowOne);
}
