package example

type node struct{ ok bool }
type first bool
type second bool

func check() bool { return true }
func use()        {}

func quoted(mode string, enabled bool) {
	if mode == "prod" {
		if enabled { // want `use if mode == "prod" && enabled`
			use()
		}
	}
}

func positives(a, b, c, d bool, p *node, ch <-chan bool, x first, y second) {
	if a {
		if b { // want `use if a && b`
			use()
		}
	}
	if a || b {
		if c { // want `use if \(a \|\| b\) && c`
			use()
		}
	}
	if a {
		if b || c { // want `use if a && \(b \|\| c\)`
			use()
		}
	}
	if a || b {
		if c || d { // want `use if \(a \|\| b\) && \(c \|\| d\)`
			use()
		}
	}
	if (a || b) && c {
		if !d { // want `use if \(a \|\| b\) && c && !d`
			use()
		}
	}
	if check() {
		if check() { // want `use if check\(\) && check\(\)`
		}
	}
	if a {
		if <-ch { // want `use if a && <-ch`
			use()
		}
	}
	if p != nil {
		if p.ok { // want `use if p != nil && p.ok`
			use()
		}
	}
	if x {
		if y { // want `use if x && y`
			use()
		}
	}
	if a {
		// keep this comment
		if b { // want `use if a && b`
			if c { // want `use if b && c`
				use()
			}
		}
	}
	if a {
		use()
		if b {
			if c { // want `use if b && c`
				use()
			}
		}
	}
	if a {
		use()
	} else if b {
		if c { // want `use if b && c`
			use()
		}
	}
	_ = func() {
		if a {
			if b { // want `use if a && b`
				use()
			}
		}
	}
	if x := a; x {
		if b {
			if c { // want `use if b && c`
				use()
			}
		}
	}
	if a {
		if b {
			if c { // want `use if b && c`
				use()
			}
		}
	} else {
		use()
	}
	if a {
		if func() bool { // want `use if a && func\(\) bool \{\n\treturn b\n\}\(\)`
			return b
		}() {
			use()
		}
	}
}

func negatives(a, b bool) {
	if x := a; x {
		if b {
			use()
		}
	}
	if a {
		if x := b; x {
			use()
		}
	}
	if a = b; a {
		if b {
			use()
		}
	}
	if a {
		if b = a; b {
			use()
		}
	}
	if a {
		if b {
			use()
		}
	} else {
		use()
	}
	if a {
		if b {
			use()
		} else {
			use()
		}
	}
	if a {
		if b {
			use()
		} else if a {
			use()
		}
	}
	if a {
	} else if b {
		use()
	} else {
		use()
	}
	if a {
	}
	if a {
		use()
	}
	if a {
		use()
		if b {
			use()
		}
	}
	if a {
		{
			if b {
				use()
			}
		}
	}
	if a {
	label:
		if b {
			goto label
		}
	}
}
