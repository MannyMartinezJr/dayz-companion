package main

import (
	"os"
	"path/filepath"
	"runtime"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

func fail(msg string) {
	t, _ := windows.UTF16PtrFromString("DayZ Companion")
	m, _ := windows.UTF16PtrFromString(msg)
	windows.MessageBox(0, m, t, windows.MB_ICONERROR)
	os.Exit(1)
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
		WindowOptions: webview2.WindowOptions{Title: "DayZ Companion", Width: 1280, Height: 860, Center: true},
	})
	if w == nil {
		fail("Could not open the window. DayZ Companion needs Microsoft Edge WebView2, which is normally part of Windows 10 and 11.")
	}
	defer w.Destroy()
	w.Navigate(url)
	w.Run()
}
