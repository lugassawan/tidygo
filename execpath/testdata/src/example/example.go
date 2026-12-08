package example

import (
	"context"
	"os/exec"
	osexec "os/exec"

	"fakeexec"
)

const git = "git"

type tool string

const build tool = "make"

func reported(ctx context.Context) {
	exec.Command("git", "status")   // want `exec\.Command runs "git" found via PATH`
	exec.CommandContext(ctx, "git") // want `exec\.CommandContext runs "git" found via PATH`
	exec.LookPath("git")            // want `exec\.LookPath runs "git" found via PATH`
	exec.Command(git)               // want `exec\.Command runs "git" found via PATH`
	exec.Command(string(build))     // want `exec\.Command runs "make" found via PATH`
	exec.Command("go" + "fmt")      // want `exec\.Command runs "gofmt" found via PATH`
	exec.Command(("git"))           // want `exec\.Command runs "git" found via PATH`
	osexec.Command("git")           // want `exec\.Command runs "git" found via PATH`
}

func ignored(ctx context.Context, name string) {
	exec.Command("/usr/bin/git")
	exec.Command("./tool")
	exec.Command("bin\\tool")
	exec.Command("")
	exec.Command(name, "git")
	exec.CommandContext(ctx, "/usr/bin/git", "git")
	exec.LookPath(toolName())
	exec.Command(nameAndArg())
	exec.CommandContext(contextAndName(ctx))
	Command("git")
	fakeexec.Command("git")
}

func toolName() string { return "git" }

func nameAndArg() (string, string) { return "git", "status" }

func contextAndName(ctx context.Context) (context.Context, string) { return ctx, "git" }

func Command(string) {}
