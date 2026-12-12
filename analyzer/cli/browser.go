package cli

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Відкриваємо тільки згенеровану адресу або власний новий файл, без командної оболонки.
func openInBrowser(target string, stdout, stderr io.Writer) {
	if runtime.GOOS != "windows" || stdout != os.Stdout {
		return
	}
	info, err := os.Stdout.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return
	}
	if !strings.HasPrefix(target, "http://127.0.0.1:") {
		path, err := filepath.Abs(target)
		if err != nil {
			fmt.Fprintln(stderr, "Відкрийте HTML-файл вручну:", target)
			return
		}
		target = (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(path)}).String()
	}
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", target)
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(stderr, "Відкрийте у браузері вручну:", target)
		return
	}
	cmd.Process.Release()
}
