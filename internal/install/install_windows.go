package install

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Supported reports that jiracli installs itself on this OS.
const Supported = true

// DefaultDirs lists the install folders, preferred first. SAP endpoint
// protection may block unsigned programs in Local AppData; C:\SAPDevelop is
// allowed for the Developers group.
func DefaultDirs() []string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		if home, err := os.UserHomeDir(); err == nil {
			local = filepath.Join(home, "AppData", "Local")
		}
	}
	var dirs []string
	if local != "" {
		dirs = append(dirs, filepath.Join(local, "Programs", "jiracli"))
	}
	return append(dirs, `C:\SAPDevelop\jiracli`)
}

// AddToUserPath appends dir to the user's PATH in HKCU\Environment and tells
// running programs, so new terminals pick it up without signing out.
func AddToUserPath(dir string) (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return false, err
	}
	defer key.Close()
	current, valueType, err := key.GetStringValue("Path")
	if errors.Is(err, registry.ErrNotExist) {
		current, valueType = "", registry.EXPAND_SZ
	} else if err != nil {
		return false, err
	}
	updated, added := appendPath(current, dir, func(entry string) string {
		expanded, err := registry.ExpandString(entry)
		if err != nil {
			return entry
		}
		return expanded
	})
	if !added {
		return false, nil
	}
	if valueType == registry.SZ {
		err = key.SetStringValue("Path", updated)
	} else {
		err = key.SetExpandStringValue("Path", updated)
	}
	if err != nil {
		return false, err
	}
	broadcastEnvironmentChange()
	return true, nil
}

var procSendMessageTimeout = windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")

// broadcastEnvironmentChange sends WM_SETTINGCHANGE "Environment", which
// Explorer uses to refresh the environment of programs it starts next.
func broadcastEnvironmentChange() {
	const (
		hwndBroadcast   = 0xffff
		wmSettingChange = 0x001A
		smtoAbortIfHung = 0x0002
	)
	name, err := syscall.UTF16PtrFromString("Environment")
	if err != nil {
		return
	}
	var result uintptr
	_, _, _ = procSendMessageTimeout.Call(hwndBroadcast, wmSettingChange, 0,
		uintptr(unsafe.Pointer(name)), smtoAbortIfHung, 5000, uintptr(unsafe.Pointer(&result)))
}
