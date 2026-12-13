package cli

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// openReport відкриває щойно записаний HTML-файл у браузері Windows.
func openReport(filename string, stdout, stderr io.Writer) {
	if runtime.GOOS != "windows" || stdout != os.Stdout {
		return
	}
	info, err := os.Stdout.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return
	}
	path, err := filepath.Abs(filename)
	if err != nil {
		fmt.Fprintln(stderr, "Відкрийте HTML-файл вручну:", filename)
		return
	}
	target := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(path)}).String()
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", target)
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(stderr, "Відкрийте у браузері вручну:", target)
		return
	}
	cmd.Process.Release()
}
