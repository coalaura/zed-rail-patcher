//go:build bundled

package main

import _ "embed"

//go:embed bundle.dat
var bundle string
