module github.com/amezianechayer/corren-cli

go 1.21

require (
	github.com/amezianechayer/corren v0.2.2
	github.com/amezianechayer/corren-vm v0.1.13
	github.com/spf13/cobra v1.8.1
)

require (
	github.com/antlr/antlr4/runtime/Go/antlr v0.0.0-20210521184019-c5ad59b459ec // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/logrusorgru/aurora v2.0.3+incompatible // indirect
	github.com/spf13/pflag v1.0.5 // indirect
)

// Pin the mutually-dependent corren / corren-vm pair to a consistent point so
// module selection does not walk into incompatible historical versions.
replace (
	github.com/amezianechayer/corren => github.com/amezianechayer/corren v0.2.2
	github.com/amezianechayer/corren-vm => github.com/amezianechayer/corren-vm v0.1.13
)
