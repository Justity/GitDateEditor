package desktop

import (
	"bytes"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// BrowseForFolder opens a native OS folder-picker dialog and returns the
// selected path, or an empty string if the user cancelled. It relies only
// on tools that ship with the OS (or common desktop environments) so no
// CGO or extra dependencies are required beyond the webview itself.
func BrowseForFolder(title string) (string, error) {
	switch runtime.GOOS {
	case "windows":
		return browseWindows(title)
	case "darwin":
		return browseMac(title)
	default:
		return browseLinux(title)
	}
}

func runAndTrim(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	hideWindow(cmd) // no-op on non-Windows; prevents a flashing console box on Windows
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if err != nil {
		// Non-zero exit usually just means "user cancelled" for these tools.
		return "", nil
	}
	return strings.TrimSpace(out.String()), nil
}

func browseWindows(title string) (string, error) {
	script := fmt.Sprintf(`
Add-Type -AssemblyName System.Windows.Forms | Out-Null
$dialog = New-Object System.Windows.Forms.OpenFileDialog
$dialog.Title = "%s"
$dialog.ValidateNames = $false
$dialog.CheckFileExists = $false
$dialog.CheckPathExists = $true
$dialog.FileName = "Выберите папку"
$dialog.Filter = "Папки|*.*"
if ($dialog.ShowDialog() -eq 'OK') { 
    $path = $dialog.FileName
    # Убираем "Выберите папку" из пути
    if ($path -match "^(.*)\\Выберите папку$") {
        $path = $Matches[1]
    }
    Write-Output $path
}
`, strings.ReplaceAll(title, `"`, `'`))
	return runAndTrim("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
}

func browseMac(title string) (string, error) {
	script := fmt.Sprintf(`POSIX path of (choose folder with prompt "%s")`, strings.ReplaceAll(title, `"`, `'`))
	path, err := runAndTrim("osascript", "-e", script)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(path, "/"), nil
}

func browseLinux(title string) (string, error) {
	if _, err := exec.LookPath("zenity"); err == nil {
		return runAndTrim("zenity", "--file-selection", "--directory", "--title="+title)
	}
	if _, err := exec.LookPath("kdialog"); err == nil {
		return runAndTrim("kdialog", "--getexistingdirectory", ".", "--title", title)
	}
	if _, err := exec.LookPath("qarma"); err == nil {
		return runAndTrim("qarma", "--file-selection", "--directory", "--title="+title)
	}
	return "", fmt.Errorf("no folder-picker tool found (install zenity or kdialog), please paste the path manually")
}
