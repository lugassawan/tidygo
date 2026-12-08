package example

import "os/exec"

func ignoredInTest() {
	exec.Command("git")
}

//line production.go:1
func ignoredInPhysicalTestFile() {
	exec.Command("git")
}
