# Journey's Edge — hide the Windows taskbar completely (YASB replaces it).
#   .\hide-taskbar.ps1             hide it now
#   .\hide-taskbar.ps1 -Show       bring it back now
#   .\hide-taskbar.ps1 -Register   hide it now, and again at every login (+ every 10 min, in case Explorer restarts)
#   .\hide-taskbar.ps1 -Unregister remove the scheduled task and bring the taskbar back
# The Win key still opens Start. Turns on taskbar auto-hide so Windows doesn't reserve space for it.

param([switch]$Show, [switch]$Register, [switch]$Unregister)

$TaskName = "Journey's Edge Hide Taskbar"

if ($Unregister) {
    Unregister-ScheduledTask -TaskName $TaskName -Confirm:$false -ErrorAction SilentlyContinue
    Write-Host "Removed task '$TaskName'."
    $Show = $true
}

if ($Register) {
    $script   = $MyInvocation.MyCommand.Path
    $action   = New-ScheduledTaskAction -Execute 'conhost.exe' `
        -Argument "--headless powershell.exe -NoProfile -ExecutionPolicy Bypass -File `"$script`""
    $logon    = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
    $repeat   = New-ScheduledTaskTrigger -Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Minutes 10)
    $settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -AllowStartIfOnBatteries `
        -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 1) -MultipleInstances IgnoreNew
    Register-ScheduledTask -TaskName $TaskName -Action $action -Trigger @($logon, $repeat) `
        -Settings $settings -Description "Keeps the Windows taskbar hidden for the YASB bar." -Force | Out-Null
    Write-Host "Registered task '$TaskName'."
}

Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;

public static class JeTaskbar {
    [StructLayout(LayoutKind.Sequential)]
    struct RECT { public int Left, Top, Right, Bottom; }

    [StructLayout(LayoutKind.Sequential)]
    struct APPBARDATA {
        public uint cbSize; public IntPtr hWnd; public uint uCallbackMessage;
        public uint uEdge; public RECT rc; public IntPtr lParam;
    }

    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    static extern IntPtr FindWindowEx(IntPtr parent, IntPtr after, string cls, string title);
    [DllImport("user32.dll")]
    static extern bool ShowWindow(IntPtr hWnd, int cmd);
    [DllImport("shell32.dll")]
    static extern UIntPtr SHAppBarMessage(uint msg, ref APPBARDATA data);
    [DllImport("gdi32.dll")]
    static extern IntPtr CreateRectRgn(int l, int t, int r, int b);
    [DllImport("user32.dll")]
    static extern int SetWindowRgn(IntPtr hWnd, IntPtr hRgn, bool redraw);

    // An empty window region means nothing is drawn and nothing can be clicked,
    // so even when auto-hide slides the taskbar in, it stays invisible and
    // clicks fall through. A null region restores the normal shape.
    static void Apply(IntPtr h, bool show) {
        SetWindowRgn(h, show ? IntPtr.Zero : CreateRectRgn(0, 0, 0, 0), true);
        ShowWindow(h, show ? 5 : 0);
    }

    const uint ABM_GETSTATE = 4, ABM_SETSTATE = 10;
    const int ABS_AUTOHIDE = 1;

    static void SetAutoHide(IntPtr tray, bool on) {
        var abd = new APPBARDATA();
        abd.cbSize = (uint)Marshal.SizeOf(typeof(APPBARDATA));
        abd.hWnd = tray;
        int state = (int)SHAppBarMessage(ABM_GETSTATE, ref abd);
        bool isOn = (state & ABS_AUTOHIDE) != 0;
        if (isOn == on) return;
        abd.lParam = (IntPtr)(on ? (state | ABS_AUTOHIDE) : (state & ~ABS_AUTOHIDE));
        SHAppBarMessage(ABM_SETSTATE, ref abd);
    }

    // show=false hides every taskbar (main + other monitors); returns how many it touched.
    public static int Set(bool show) {
        int n = 0;
        IntPtr main = FindWindowEx(IntPtr.Zero, IntPtr.Zero, "Shell_TrayWnd", null);
        if (main != IntPtr.Zero) {
            if (!show) SetAutoHide(main, true);
            Apply(main, show);
            n++;
        }
        IntPtr s = IntPtr.Zero;
        while ((s = FindWindowEx(IntPtr.Zero, s, "Shell_SecondaryTrayWnd", null)) != IntPtr.Zero) {
            Apply(s, show);
            n++;
        }
        return n;
    }
}
"@ -ErrorAction SilentlyContinue

$count = [JeTaskbar]::Set([bool]$Show)
if ($Show) { Write-Host "Taskbar shown ($count)." } else { Write-Host "Taskbar hidden ($count)." }
