package dotimport

import . "os/exec"

func reported() {
	Command("git") // want `exec\.Command searches PATH for "git"`
}
