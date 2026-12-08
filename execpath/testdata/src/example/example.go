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
	exec.Command("git", "status")   // want `exec\.Command searches PATH for "git"`
	exec.CommandContext(ctx, "git") // want `exec\.CommandContext searches PATH for "git"`
	exec.LookPath("git")            // want `exec\.LookPath searches PATH for "git"`
	exec.Command(git)               // want `exec\.Command searches PATH for "git"`
	exec.Command(string(build))     // want `exec\.Command searches PATH for "make"`
	exec.Command("go" + "fmt")      // want `exec\.Command searches PATH for "gofmt"`
	exec.Command(("git"))           // want `exec\.Command searches PATH for "git"`
	osexec.Command("git")           // want `exec\.Command searches PATH for "git"`
}

func ignored(ctx context.Context, name string) {
	exec.Command("/usr/bin/git")
	exec.Command("./tool")
	exec.Command("bin\\tool")
	exec.Command("")
	exec.Command(".")
	exec.LookPath("..")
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
