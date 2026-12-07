package main

import "context"

func runPlatformProbe(ctx context.Context) error {
	return probeWebView(ctx, "")
}
