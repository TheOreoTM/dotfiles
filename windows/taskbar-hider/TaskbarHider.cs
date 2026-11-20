// Journey's Edge taskbar hider — keeps the Windows taskbar invisible while YASB is the bar.
// Tiny background app: listens for the taskbar being shown/moved (auto-hide reveals,
// Explorer restarts, notifications) and immediately hides it again. A few MB of RAM.
//
//   TaskbarHider.exe          run (stays in the background, one instance only)
//   TaskbarHider.exe --stop   stop any running copy and bring the taskbar back
//
// Written for the .NET Framework C# 5 compiler that ships with Windows (csc.exe).
using System;
using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;

static class TaskbarHider
{
    delegate void WinEventProc(IntPtr hook, uint evt, IntPtr hwnd, int idObject, int idChild, uint thread, uint time);
    delegate void TimerProc(IntPtr hwnd, uint msg, UIntPtr id, uint time);

    [StructLayout(LayoutKind.Sequential)] struct RECT { public int L, T, R, B; }
    [StructLayout(LayoutKind.Sequential)] struct POINT { public int X, Y; }
    [StructLayout(LayoutKind.Sequential)] struct MSG { public IntPtr hwnd; public uint message; public UIntPtr wParam; public IntPtr lParam; public uint time; public POINT pt; }
    [StructLayout(LayoutKind.Sequential)] struct APPBARDATA { public uint cbSize; public IntPtr hWnd; public uint uCallbackMessage; public uint uEdge; public RECT rc; public IntPtr lParam; }

    [DllImport("user32.dll")] static extern IntPtr SetWinEventHook(uint min, uint max, IntPtr mod, WinEventProc proc, uint pid, uint tid, uint flags);
    [DllImport("user32.dll")] static extern bool UnhookWinEvent(IntPtr hook);
    [DllImport("user32.dll")] static extern int GetMessage(out MSG msg, IntPtr hwnd, uint min, uint max);
    [DllImport("user32.dll")] static extern bool TranslateMessage(ref MSG msg);
    [DllImport("user32.dll")] static extern IntPtr DispatchMessage(ref MSG msg);
    [DllImport("user32.dll")] static extern UIntPtr SetTimer(IntPtr hwnd, UIntPtr id, uint ms, TimerProc proc);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern IntPtr FindWindowEx(IntPtr parent, IntPtr after, string cls, string title);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetClassName(IntPtr hwnd, StringBuilder sb, int max);
    [DllImport("user32.dll")] static extern bool ShowWindow(IntPtr hwnd, int cmd);
    [DllImport("user32.dll")] static extern bool IsWindowVisible(IntPtr hwnd);
    [DllImport("user32.dll")] static extern int SetWindowRgn(IntPtr hwnd, IntPtr rgn, bool redraw);
    [DllImport("user32.dll")] static extern int GetWindowRgn(IntPtr hwnd, IntPtr rgn);
    [DllImport("gdi32.dll")] static extern IntPtr CreateRectRgn(int l, int t, int r, int b);
    [DllImport("gdi32.dll")] static extern bool DeleteObject(IntPtr obj);
    [DllImport("shell32.dll")] static extern UIntPtr SHAppBarMessage(uint msg, ref APPBARDATA data);

    const uint EVENT_OBJECT_SHOW = 0x8002, EVENT_OBJECT_LOCATIONCHANGE = 0x800B;
    const uint WINEVENT_OUTOFCONTEXT = 0;
    const int OBJID_WINDOW = 0, NULLREGION = 1, SW_HIDE = 0, SW_SHOW = 5;

    // Kept in static fields so the garbage collector never frees the callbacks.
    static WinEventProc _onEvent;
    static TimerProc _onTimer;

    static bool IsTaskbar(IntPtr hwnd)
    {
        var sb = new StringBuilder(64);
        GetClassName(hwnd, sb, sb.Capacity);
        string c = sb.ToString();
        return c == "Shell_TrayWnd" || c == "Shell_SecondaryTrayWnd";
    }

    static void SetAutoHide(IntPtr tray, bool on)
    {
        var abd = new APPBARDATA();
        abd.cbSize = (uint)Marshal.SizeOf(typeof(APPBARDATA));
        abd.hWnd = tray;
        int state = (int)SHAppBarMessage(4 /* ABM_GETSTATE */, ref abd);
        bool isOn = (state & 1) != 0;
        if (isOn == on) return;
        abd.lParam = (IntPtr)(on ? (state | 1) : (state & ~1));
        SHAppBarMessage(10 /* ABM_SETSTATE */, ref abd);
    }

    // Empty region = nothing drawn, nothing clickable; plus SW_HIDE for good measure.
    static void Hide(IntPtr hwnd)
    {
        IntPtr probe = CreateRectRgn(0, 0, 0, 0);
        bool alreadyEmpty = GetWindowRgn(hwnd, probe) == NULLREGION;
        DeleteObject(probe);
        if (!alreadyEmpty) SetWindowRgn(hwnd, CreateRectRgn(0, 0, 0, 0), true);
        if (IsWindowVisible(hwnd)) ShowWindow(hwnd, SW_HIDE);
    }

    static void ForEachTaskbar(Action<IntPtr> act)
    {
        IntPtr main = FindWindowEx(IntPtr.Zero, IntPtr.Zero, "Shell_TrayWnd", null);
        if (main != IntPtr.Zero) act(main);
        IntPtr s = IntPtr.Zero;
        while ((s = FindWindowEx(IntPtr.Zero, s, "Shell_SecondaryTrayWnd", null)) != IntPtr.Zero) act(s);
    }

    static void HideAll()
    {
        IntPtr main = FindWindowEx(IntPtr.Zero, IntPtr.Zero, "Shell_TrayWnd", null);
        if (main != IntPtr.Zero) SetAutoHide(main, true);
        ForEachTaskbar(Hide);
    }

    static void ShowAll()
    {
        ForEachTaskbar(delegate (IntPtr h)
        {
            SetWindowRgn(h, IntPtr.Zero, true);
            ShowWindow(h, SW_SHOW);
        });
    }

    static int Main(string[] args)
    {
        if (args.Length > 0 && args[0] == "--stop")
        {
            int me = Process.GetCurrentProcess().Id;
            foreach (var p in Process.GetProcessesByName("TaskbarHider"))
            {
                if (p.Id == me) continue;
                try { p.Kill(); p.WaitForExit(2000); } catch { }
            }
            ShowAll();
            return 0;
        }

        bool created;
        var mutex = new Mutex(true, "Local\\JourneysEdgeTaskbarHider", out created);
        if (!created) return 0; // already running

        _onEvent = delegate (IntPtr hook, uint evt, IntPtr hwnd, int idObject, int idChild, uint thread, uint time)
        {
            if (idObject == OBJID_WINDOW && hwnd != IntPtr.Zero && IsTaskbar(hwnd)) Hide(hwnd);
        };
        _onTimer = delegate (IntPtr hwnd, uint msg, UIntPtr id, uint time) { HideAll(); };

        IntPtr h1 = SetWinEventHook(EVENT_OBJECT_SHOW, EVENT_OBJECT_SHOW, IntPtr.Zero, _onEvent, 0, 0, WINEVENT_OUTOFCONTEXT);
        IntPtr h2 = SetWinEventHook(EVENT_OBJECT_LOCATIONCHANGE, EVENT_OBJECT_LOCATIONCHANGE, IntPtr.Zero, _onEvent, 0, 0, WINEVENT_OUTOFCONTEXT);
        SetTimer(IntPtr.Zero, UIntPtr.Zero, 3000, _onTimer); // safety net, e.g. after Explorer restarts

        HideAll();

        MSG m;
        while (GetMessage(out m, IntPtr.Zero, 0, 0) > 0)
        {
            TranslateMessage(ref m);
            DispatchMessage(ref m);
        }

        UnhookWinEvent(h1);
        UnhookWinEvent(h2);
        GC.KeepAlive(mutex);
        return 0;
    }
}
