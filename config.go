package flagsmith

import "os"

// FromEnv reads the Flagsmith server URL and API key from the plugin environment.
func FromEnv() Provider {
	return Provider{
		BaseURL: os.Getenv("FLAGSMITH_API_URL"),
		Token:   os.Getenv("FLAGSMITH_TOKEN"),
	}
}
