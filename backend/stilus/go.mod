module github.com/timzifer/figure/backend/stilus

// go-opentype/fonts requires Go 1.27.1, so this module does too. The core
// and the gg backend stay on their own floor; nothing here raises it for them.
go 1.27.1

require (
	github.com/go-opentype/fonts v0.14.0
	github.com/timzifer/figure v0.15.0
	github.com/timzifer/forma v0.0.0-20261223110103-cf2ae606bf99
	github.com/timzifer/forma/raster v0.0.0-20261223101310-f8a920e1c9cf
	github.com/timzifer/stilus v0.20.0
)

require github.com/go-opentype/opentype v0.21.1 // indirect
