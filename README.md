# rollops-plugin-flagsmith

A reviewed feature flag provider for Rollops v1. Rollops starts the plugin as
a subprocess and uses it to inspect a Flagsmith flag, update exposure during
a canary or promotion, and restore the reviewed baseline on rollback.
[Rollops feature flag guide](https://github.com/klarlabs-studio/rollops/blob/main/docs/feature-flags.md)

## Backend requirements

This prototype requires a self-hosted Flagsmith server with the experimental
reviewed publication endpoint and environment feature versioning v2 enabled.
It supports flags with a single environment default, no scheduled updates or
overrides, and an environment that allows direct publication. The default's
string value holds the percentage from `0` to `100`. The application uses
that value and the enabled state to decide exposure.

The server checks the reviewed revision and records the request receipt in
the same transaction as the update. A stale revision blocks the update.
Retrying the same request returns its original receipt.

## Build and configure

```bash
make build
make checksum
```

Install the binary in a trusted directory and pin its SHA-256 digest in the
Rollops provider registration. Use positive numeric Flagsmith IDs for both
`flag` and `environment` in the registration. Use the same IDs in the target's
`featureFlag.key` and `featureFlag.environment` settings. The registration's
`environmentId` is the Rollops catalog environment ID.
[Rollops v1 configuration guide](https://github.com/klarlabs-studio/rollops/blob/main/docs/api-v1.md#reviewed-feature-flags)

| Plugin environment variable | Value |
|---|---|
| `FLAGSMITH_API_URL` | Root URL of the Flagsmith server, such as `https://flags.example.com`. Local testing also supports HTTP on a loopback IP. |
| `FLAGSMITH_TOKEN` | Flagsmith master API key supplied through the plugin process environment. |

Add both variables to `ROLLOPS_PLUGIN_ALLOWED_ENV` and allow the server's
`host:port` in `ROLLOPS_PLUGIN_ALLOWED_HOSTS`. Keep the API key out of the
target configuration and provider registration.

## License

MIT.
