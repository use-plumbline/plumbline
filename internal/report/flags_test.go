package report

import "flag"

// update regenerates the golden file rather than comparing against it. It is
// declared here rather than beside its test so that adding a second golden
// test does not mean redeclaring the flag.
var update = flag.Bool("update", false, "rewrite the golden files in testdata/")
