# fluxplane-browser

Browser automation contracts and Chrome DevTools Protocol implementation for
Fluxplane projects.

The root package defines the browser manager API and small injection points for
URL authorization and artifact persistence. The `cdp` package provides a
Chromedp-backed implementation without depending on Fluxplane core/runtime
packages.
