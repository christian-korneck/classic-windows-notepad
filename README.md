# start classic notepad.exe on Windows 11

This project provides the `classic` Windows CLI tool, which can be used to start a win32 executable (like `notepad.exe`), even if an app execution alias tries to redirect you to a "modern" app (UWP/MSIX/Metro).

![classic notepad](classic-windows-notepad.gif)

## Usage:

```powershell
# this will start modern notepad
PS> notepad.exe

# this will start classic notepad
PS> classic notepad.exe
```

## Installation
Download [latest release](https://github.com/christian-korneck/classic-windows-notepad/releases/latest) and extract to a location included in the `PATH` env var (i.e. `c:\windows\system32`).

## Features
- passing arguments to your executable should work (i.e. `classic notepad c:\file.txt` works)
- GUI and CLI apps should work
    - (stdin, stdout, stderr, TUI apps like `vim`, etc should work)

## How it works
Let's use `notepad` as example again: The classic `c:\windows\system32\notepad.exe` still exists on Windows 11 and is indeed the classic notepad app, but by default there is a new, separate "Modern" UWP/MSIX Notepad app (living in `C:\Program Files\WindowsApps\Microsoft.WindowsNotepad_<something>`). And there is an [app execution alias](https://www.tiraniddo.dev/2019/09/overview-of-windows-execution-aliases.html) (related to FS reparse points) that makes win32 APIs like `CreateProcess` to not start `c:\windows\system32\notepad.exe` even if you explicitly ask for that but start the modern app instead.    
    
We can cheat Windows by not using the regular file path but the [verbatim](https://github.com/rust-lang/cargo/issues/9770#issuecomment-993069234) localhost UNC path. So instead of `c:\windows\system32\notepad.exe` we're using `\\?\UNC\localhost\C$\Windows\System32\notepad.exe`.    
    
On a a vanilla Windows 11 Pro 24H2 system this works out of the box and also doesn't trigger a remote path security popup (results may vary if you change GPO security policies or windows firewall on localhost).    
    
# Limitations
- starting an executable from a UNC path so far not tested/supported
- GUI apps started from a always shell are blocking in the shell (was too lazy to fix it, but would be fixable)
- `classic` relies on access to `\\localhost\c$` to be working (which might be prevented by security policies or antimalware tools in your org)

