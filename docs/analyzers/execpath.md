# execpath

Reports `exec.Command`, `exec.CommandContext`, and `exec.LookPath` calls whose program name is a constant string without a path separator. Such a name is searched for in `PATH` at run time, so whatever controls `PATH` decides which binary is used (SonarLint S4036). The diagnostic is `exec.Command searches PATH for "git"; use an absolute path or one from configuration`, naming the function and program of the call.

This is a hardening signal, not a vulnerability. Since Go 1.19, a program found through a relative `PATH` entry, including an empty one or `.`, is refused with `exec.ErrDot`. What remains is an absolute `PATH` directory that another user can write to, or a `PATH` inherited from an environment the process does not control.

**This analyzer is off by default.** Enable it with `execpath.enabled`.

```go
// Bad
out, err := exec.Command("git", "status").Output()

// Good
out, err := exec.Command("/usr/bin/git", "status").Output()

// Good: the path comes from configuration
out, err := exec.Command(cfg.GitPath, "status").Output()
```

A literal absolute path is not portable, because the same tool sits in different places on different systems. Where that matters, take the path from configuration.

The following are not reported:

- Names containing `/` or `\`, such as `/usr/bin/git` or `./tool`. The analyzer treats `\` as a separator on every platform because Windows does, although Unix still searches `PATH` for such a name.
- The names `""`, `"."`, and `".."`, which `os/exec` rejects without searching `PATH`.
- Names that are not constants, such as variables, fields, and function results. Their values are not followed, so a configured value that is a bare name still searches `PATH`.
- Calls through a function value, such as `run := exec.Command; run("git")`.
- `exec.Cmd{Path: ...}` struct literals, which do not search `PATH`.
- Anything in files ending in `_test.go`.

## Options

| Option | Default | Description |
|---|---|---|
| `enabled` | `false` | Turns the analyzer on. |

```yaml
linters:
  settings:
    custom:
      tidygo:
        type: "module"
        settings:
          execpath:
            enabled: true
```
