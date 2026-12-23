module github.com/timzifer/figure/backend/stilus

// forma requires Go 1.27, so this module does too. The core
// and the gg backend stay on their own floor; nothing here raises it for them.
go 1.27.1

require (
	github.com/timzifer/figure v0.15.0
	github.com/timzifer/forma v0.0.0-20261223113917-5940cb605a7e
	github.com/timzifer/forma/fonts v0.0.0-20261223113917-5940cb605a7e
	github.com/timzifer/forma/raster v0.0.0-20261223101310-f8a920e1c9cf
	github.com/timzifer/stilus v0.20.0
)
