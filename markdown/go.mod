module github.com/larsartmann/go-output/markdown

go 1.27

toolchain go1.27.5

require (
	github.com/larsartmann/go-output v0.38.7
	github.com/larsartmann/go-output/escape v0.38.7
	github.com/larsartmann/go-output/testhelpers v0.38.7
)

require (
	github.com/larsartmann/go-branded-id v0.8.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/term v0.47.0 // indirect
)

replace (
	github.com/larsartmann/go-output => ../
	github.com/larsartmann/go-output/escape => ../escape
	github.com/larsartmann/go-output/testhelpers => ../testhelpers
)

replace github.com/larsartmann/go-output/tree => ../tree
