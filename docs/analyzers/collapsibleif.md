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

The diagnostic suggests text; it does not apply a fix. Suggestions may abbreviate function and composite literals and are not always valid Go as displayed; use the original expressions when merging manually. Raw string literals containing line breaks can also make a diagnostic span lines. Preserve any comments when merging. This analyzer uses syntax only: if the conditions have different defined boolean types, a direct `&&` expression can be invalid and a manual conversion may be necessary. There are no settings.

Combining conditions may exceed the configured [`maxboolops`](maxboolops.md) limit. If so, consider extracting each condition into a predicate function and using `if outerOK() && innerOK()`; the inner function still runs only when the outer succeeds. Do not precompute the inner condition before the `if` when it depends on the outer guard or has side effects.
