package dotimport

import . "os/exec"

func reported() {
	Command("git") // want `exec\.Command runs "git" found via PATH`
}
