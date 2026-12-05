module test

go 1.26.0

// The version doesn't matter here, as we're replacing it with the currently checked out code anyway.
require github.com/cirnetlab/cirnet-tcq-protocol v0.21.0

require (
	github.com/cirnetlab/cirnet-qpack v0.1.1-0.20261204160433-7a1cc0122d76 // indirect
	golang.org/x/crypto v0.54.0 // indirect
	golang.org/x/net v0.57.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.40.0 // indirect
)

replace github.com/cirnetlab/cirnet-tcq-protocol => ../../
