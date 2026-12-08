package ignored

// Expr is a marker method listed in ignored-methods, so it is silent.
type Expr interface{ Expr() }

// Methods that are not listed are still checked.
type Pos interface{ Position() } // want `single-method interface Pos should be named after its method Position \(e\.g\. Positioner\)`
