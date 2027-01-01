package main

import (
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

func fail(msg string) {
	t, _ := windows.UTF16PtrFromString("DayZ Companion")
	m, _ := windows.UTF16PtrFromString(msg)
	windows.MessageBox(0, m, t, windows.MB_ICONERROR)
	os.Exit(1)
}

// appIcon is the icon's number in icon/winres.json.
const appIcon = 1

var shell32 = windows.NewLazySystemDLL("shell32.dll")

// setSmallIcon gives the title bar the version drawn for its size, instead of a
// shrunken copy of the taskbar one.
func setSmallIcon(hwnd uintptr) {
	const smCxSmIcon, smCySmIcon, imageIcon, wmSetIcon = 49, 50, 1, 0x80
	var self windows.Handle
	if windows.GetModuleHandleEx(0, nil, &self) != nil {
		return
	}
	metrics := user32.NewProc("GetSystemMetrics")
	cx, _, _ := metrics.Call(smCxSmIcon)
	cy, _, _ := metrics.Call(smCySmIcon)
	if icon, _, _ := user32.NewProc("LoadImageW").Call(uintptr(self), appIcon, imageIcon, cx, cy, 0); icon != 0 {
		user32.NewProc("SendMessageW").Call(hwnd, wmSetIcon, 0, icon)
	}
}

// refreshFileIcon tells Windows to read the program file's icon again. Updates
// replace the file under the same name, so Explorer may still show the old one.
func refreshFileIcon() {
	const updateItem, pathW = 0x2000, 0x5
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if p, err := windows.UTF16PtrFromString(exe); err == nil {
		shell32.NewProc("SHChangeNotify").Call(updateItem, pathW, uintptr(unsafe.Pointer(p)), 0)
	}
}

func main() {
	runtime.LockOSThread()
	conf, err := os.UserConfigDir()
	if err != nil {
		fail("Could not find your AppData folder: " + err.Error())
	}
	data := filepath.Join(conf, "DayZ Companion")
	var dirs []string
	// Ask Windows, because Documents may have been moved to OneDrive or another drive.
	if docs, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0); err == nil {
		dirs = append(dirs, filepath.Join(docs, "DayZ"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, "Documents", "DayZ"))
	}
	url, err := start(&Store{path: filepath.Join(data, "markers.json")}, dirs)
	if err != nil {
		fail("Could not start: " + err.Error())
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus:     true,
		DataPath:      filepath.Join(data, "window"),
		WindowOptions: webview2.WindowOptions{Title: "DayZ Companion", Width: 1280, Height: 860, Center: true, IconId: appIcon},
	})
	if w == nil {
		fail("Could not open the window. DayZ Companion needs Microsoft Edge WebView2, which is normally part of Windows 10 and 11.")
	}
	defer w.Destroy()
	setSmallIcon(uintptr(w.Window()))
	refreshFileIcon()
	w.Navigate(url)
	w.Run()
}
