package sandbox

import (
	"fmt"
	"regexp"
)

var safeShellWord = regexp.MustCompile(`^[a-zA-Z0-9_@%+=:,./-]+$`)

func quoteShellWord(word string) string {
	if safeShellWord.MatchString(word) {
		return word
	}
	return gitWord(word)
}

// WaitForPort checks that a TCP or UDP listener exists on the exact port.
func WaitForPort(port int) ReadyCmd {
	return ReadyCmd(fmt.Sprintf(`[ -n "$(ss -Htuln sport = :%d)" ]`, port))
}

// WaitForFile checks that filename refers to a regular file inside the instance.
func WaitForFile(filename string) ReadyCmd {
	return ReadyCmd("[ -f " + quoteShellWord(filename) + " ]")
}

// WaitForProcess checks for a process matching the given pgrep pattern.
func WaitForProcess(processName string) ReadyCmd {
	return ReadyCmd("pgrep " + quoteShellWord(processName) + " > /dev/null")
}

// WaitForTimeout waits in whole seconds with a one-second minimum.
func WaitForTimeout(milliseconds int64) ReadyCmd {
	return ReadyCmd(fmt.Sprintf("sleep %d", max(int64(1), milliseconds/1000)))
}

// WaitForURL checks the HTTP status of a URL. A nil status code selects 200.
func WaitForURL(address string, statusCode *int) ReadyCmd {
	return ReadyCmd(fmt.Sprintf(`curl -s -o /dev/null -w "%%{http_code}" %s | grep -q "%d"`, quoteShellWord(address), overrideValue(statusCode, 200)))
}
