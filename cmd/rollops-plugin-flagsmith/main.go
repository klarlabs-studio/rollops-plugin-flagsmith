// Command rollops-plugin-flagsmith serves the reviewed Flagsmith v1 provider.
package main

import (
	"fmt"
	"os"

	flagsmith "github.com/klarlabs-studio/rollops-plugin-flagsmith"
	"go.klarlabs.de/rollops/pkg/plugin"
)

// version is overwritten at build time via -ldflags.
var version = "dev"

func main() {
	provider := flagsmith.FromEnv()
	host, err := provider.NetworkHost()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	safety := plugin.Safety{
		NetworkHosts: []string{host},
		EnvVars:      []string{"FLAGSMITH_API_URL", "FLAGSMITH_TOKEN"},
		RiskClass:    plugin.RiskActive,
	}
	if err := plugin.ServeReviewedFlagProvider("klarlabs/flagsmith", version, provider, safety); err != nil {
		fmt.Fprintln(os.Stderr, "rollops-plugin-flagsmith:", err)
		os.Exit(1)
	}
}
