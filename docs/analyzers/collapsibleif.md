# collapsibleif

Reports an `if` nested directly inside another `if` when the conditions can be combined for readability.

```go
// Bad
if ready {
	if retries < 3 { // error: nested if can be merged with outer if
		retry()
	}
}

// Good
if ready && retries < 3 {
	retry()
}

// OK: an else prevents combining the conditions.
if ready {
	if retries < 3 {
		retry()
	} else {
		stop()
	}
}
```

The inner `if` must be the only statement in the outer body, and neither `if` may have an initializer or an `else`. Each eligible pair is reported separately, so three nested `if` statements can produce two reports. Parentheses are added around either condition when its top-level operator is `||`, preserving grouping and short-circuit evaluation order.

The diagnostic suggests text; it does not apply a fix. Preserve any comments when merging manually. This analyzer uses syntax only: if the conditions have different defined boolean types, a direct `&&` expression can be invalid and a manual conversion may be necessary. There are no settings.
