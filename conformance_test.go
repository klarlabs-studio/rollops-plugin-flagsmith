package flagsmith

import (
	"net/url"
	"os"
	"testing"

	"go.klarlabs.de/rollops/pkg/flagconformance"
	"go.klarlabs.de/rollops/pkg/plugin"
)

func TestLiveConformance(t *testing.T) {
	if os.Getenv("FLAGSMITH_RUN_LOCAL_CONFORMANCE") != "1" {
		t.Skip("requires a disposable local Flagsmith server with reviewed publication")
	}
	ref := plugin.FlagRef{
		Flag:        os.Getenv("FLAGSMITH_TEST_FEATURE_ID"),
		Environment: os.Getenv("FLAGSMITH_TEST_ENVIRONMENT_ID"),
	}
	provider := FromEnv()
	endpoint, err := url.Parse(provider.BaseURL)
	if err != nil || endpoint.Hostname() != "127.0.0.1" || provider.Token == "" {
		t.Fatal("live conformance requires a disposable loopback Flagsmith server and a test API key")
	}
	flagconformance.RunReviewed(t, func(*testing.T) flagconformance.ReviewedFactory {
		return func(*testing.T) plugin.ReviewedFlagProvider { return FromEnv() }
	}, ref)
}
