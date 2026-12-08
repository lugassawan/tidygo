package allowed

// Sink is allowlisted, so it is silent even though it does not match Write.
type Sink interface{ Write() }

// Names that are not allowlisted are still checked.
type Drain interface{ Write() } // want `single-method interface Drain should be named after its method Write \(e\.g\. Writer\)`
