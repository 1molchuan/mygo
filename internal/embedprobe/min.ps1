Add-Type -TypeDefinition @'
using System; using System.Text; using System.Runtime.InteropServices;
public static class Desk {
  delegate bool Enum(IntPtr h, IntPtr p);
  [DllImport("user32.dll")] static extern bool EnumWindows(Enum f, IntPtr p);
  [DllImport("user32.dll")] static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] static extern bool ShowWindow(IntPtr h, int c);
  public static void Minimize(string part) {
    EnumWindows((h, p) => {
      var s = new StringBuilder(512);
      GetWindowText(h, s, s.Capacity);
      if (IsWindowVisible(h) && s.ToString().Contains(part)) { Console.WriteLine("minimized " + s); ShowWindow(h, 6); }
      return true;
    }, IntPtr.Zero);
  }
}
'@
[Desk]::Minimize('hosted-compute-agent')
[Desk]::Minimize('GitHub\Host')
