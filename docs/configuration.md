# Configuration

## Config Reference
| Field Name        | Description                                                                                 | YAML Key         | Data Type            | Optional |
|-------------------|---------------------------------------------------------------------------------------------|------------------|----------------------|----------|
| `SyncerImpl`      | The syncer implementation (currently only "rsync" is supported)                             | `"syncer_impl"`  | String               | No       |
| `Hooks`           | Defines hooks that are supposed to be run at certain stages                                 | `"hooks"`        | Array of Hooks       | Yes      |
| `EventSourceImpl` | An array of event source implementations. Valid choices are "kafka", "rabbitmq" and "ticker". Syncs can also be requested via the [API](#api) | `"events_impl"`  | Array of strings     | Yes      |
| `CooldownTimer`   | Minimum duration between the end of a sync and the start of the next one. Events received in the meantime are coalesced into a single follow-up sync. Defaults to 30s | `"cooldown_timer"` | Duration | Yes |
| `MetricsAddr`     | The metrics server address (optional, must be in the format "host:port").                   | `"metrics_addr"` | String (TCP Address) | Yes      |
| `Api`             | HTTP API to request syncs and read the history, see [API](#api)                             | `"api"`          | Api (see below)      | Yes      |
| `HistoryFile`     | Path of a [JSONL](https://jsonlines.org/) file every sync run is appended to. See [Sync History](#sync-history). | `"history_file"` | String (File Path) | Yes |
| `Rsync`           | Configuration for the Rsync syncer                                                          | `"rsync"`        | Object               | No       |
| `Kafka`           | Kafka event source configuration                                                            | `"kafka"`        | Kafka (see below)    | Yes      |
| `RabbitMQ`        | RabbitMQ event source configuration                                                         | `"rabbitmq"`     | RabbitMq (see below) | Yes      |
| `Ticker`          | Ticker event source configuration                                                           | `"ticker"`       | Ticker (see below)   | Yes      |

### Rsync Object
| Field Name          | Description                                                          | YAML Key                | Data Type            | Optional    |
|---------------------|----------------------------------------------------------------------|-------------------------|----------------------|-------------|
| `Host`              | The Rsync host.                                                      | `"host"`                | String               | Yes         |
| `LocalDir`          | The local directory (must end with "/").                             | `"local_dir"`           | String               | No          |
| `RemoteDir`         | The remote directory (must end with "/").                            | `"remote_dir"`          | String               | No          |
| `BandwidthLimit`    | The bandwidth limit for                                              | `"bwlimit"`             | String               | Yes         |
| `ExcludePattern`    | The pattern for excluding files during synchronization.              | `"exclude"`             | String               | Yes         |
| `RemoveSourceFiles` | Flag to remove source files after successful sync.                   | `"remove_source_files"` | Boolean              | Yes         |
| `RemoteShell`       | The remote shell command (optional). Can be used to set ssh options. | `"remote_shell"`        | String               | Yes         |
| `Chmod`             | Permissions of new files in rsync's `--chmod` syntax, see below.     | `"chmod"`               | String               | Yes         |

#### Chmod
fetcharr runs rsync without `--perms`, so new files and directories get the permissions of the source, limited by
fetcharr's umask or, if `local_dir` has one, by its default ACL. A file that is `0600` on the remote host is therefore
only readable by fetcharr's user, even if the umask or default ACL would allow more. `chmod` sets the permissions
instead, e.g. `Dug=rwx,Fug=rw,o=rX` for a group-writable library (`D` applies to directories, `F` to files). The umask
and default ACL still apply on top. Existing files are not changed.

## Sync History
If `history_file` is set, fetcharr appends one JSON object per sync run to that file. The directory must exist; the file
is created if needed and re-opened for every write, so it can be rotated externally (e.g. by logrotate).
If the [API](#api) is configured, the history is also available via `GET /api/v1/history`.

```json
{"started_at":"2026-12-01T10:00:00Z","finished_at":"2026-12-01T10:01:30Z","duration_s":90,"syncer":"rsync","triggered_by":["webhook"],"success":true,"num_files":4,"num_transferred_files":1,"num_created_files":1,"num_deleted_files":0,"total_transferred_file_size_bytes":104857600,"total_bytes_received":104883364,"total_bytes_sent":67,"files":["My.Movie.2024.mkv"]}
```

| Field                               | Description                                                                 |
|-------------------------------------|-----------------------------------------------------------------------------|
| `started_at`, `finished_at`         | Start and end of the sync (UTC, RFC 3339)                                   |
| `duration_s`                        | Duration of the sync in seconds                                             |
| `triggered_by`                      | Distinct sources of all events covered by this run (coalesced events included) |
| `success`, `error`                  | Whether the sync succeeded, and the error if it did not                     |
| `num_transferred_files`             | Number of files that were transferred                                       |
| `total_transferred_file_size_bytes` | Size of the transferred files                                               |
| `total_bytes_received`              | Bytes received over the wire, including protocol overhead                   |
| `files`                             | Names of the transferred files                                              |

Some examples using [jq](https://jqlang.org/):

```shell
# all transferred files
jq -r '.files[]?' history.jsonl
# failed runs
jq 'select(.success | not) | {started_at, error}' history.jsonl
# total bytes transferred per day
jq -rs 'group_by(.started_at[:10])[] | "\(.[0].started_at[:10]) \(map(.total_transferred_file_size_bytes) | add)"' history.jsonl
```

## API
fetcharr serves an HTTP API if `api.address` is set. It requests syncs, serves the sync history and has a
`/healthz` endpoint for probes. Metrics are served separately, see `metrics_addr`.

### Api Object
| Field Name      | Description                                                                        | YAML Key                | Data Type            | Optional     |
|-----------------|------------------------------------------------------------------------------------|-------------------------|----------------------|--------------|
| `Address`       | Address to listen on, e.g. `:9999`. The API is only served if set.                 | `"address"`             | String               | Yes          |
| `Secret`        | Shared secret clients must send as `Authorization: Bearer <secret>` to request a sync. Strongly recommended. | `"secret"` | String | Yes |
| `BaseUrl`       | Path prefix to serve the API under, e.g. `/fetcharr` when running behind a reverse proxy. Must start and must not end with "/". | `"base_url"` | String | Yes |
| `TrustedProxies` | IPs or CIDRs of reverse proxies allowed to set `X-Forwarded-For` and `X-Real-IP`. These headers are ignored for everyone else, the client is the connecting address. | `"trusted_proxies"` | Array of strings | Yes |
| `TlsCertFile`   | The TLS certificate file path (required if `TlsKeyFile` is set).             | `"tls_cert_file"`       | String (File Path)   | Yes          |
| `TlsKeyFile`    | The TLS key file path (required if `TlsCertFile` is set).                          | `"tls_key_file"`        | String (File Path)   | Yes          |

The endpoints are fixed and documented in the [OpenAPI spec](../api/openapi.yaml), which a running instance also
serves at `/api/v1/openapi.yaml`. The former `webhook_server` section and event source have been replaced by `api`,
fetcharr refuses to start and explains the migration if they are still configured.
With `base_url: /fetcharr`, all endpoints move below it, e.g. `POST /fetcharr/api/v1/sync`.

For liveness and readiness probes, `GET /healthz` returns `200` while running and `503` once shutting down. It is not
part of the API: it ignores `base_url` and is not in the spec.

A Go client is available in [pkg/client](../pkg/client), its types in [pkg/models](../pkg/models). Both, and the
server, are generated from the spec with `make generate`.

```go
c, err := client.New("https://proxy.tld/fetcharr", client.WithSecret(secret))
sync, err := c.RequestSyncWithResponse(ctx)
history, err := c.GetHistoryWithResponse(ctx, &models.GetHistoryParams{})
```

| Endpoint                   | Description                                                                    |
|----------------------------|--------------------------------------------------------------------------------|
| `POST /api/v1/sync`        | Requests a sync, returns `202 Accepted`. Requires the secret, if configured    |
| `GET /api/v1/history`      | Returns the most recent sync runs, newest first. Optional `limit` (1-1000, default 50). Requires `history_file` |
| `GET /api/v1/openapi.yaml` | The OpenAPI spec                                                               |

```shell
curl -X POST -H "Authorization: Bearer ${SECRET}" http://localhost:9999/api/v1/sync
curl "http://localhost:9999/api/v1/history?limit=10"
```

## Event Sources

### Kafka Object
| Field Name         | Description                                                                  | YAML Key                | Data Type            | Optional |
|--------------------|------------------------------------------------------------------------------|-------------------------|----------------------|----------|
| `Brokers`          | The list of Kafka brokers (required if `"kafka"` is in `EventSourceImpl`).   | `"brokers"`             | Array of strings     | No       |
| `Topic`            | The Kafka topic (required if `"kafka"` is in `EventSourceImpl`).             | `"topic"`               | String               | No       |
| `GroupId`          | The Kafka consumer group ID. Can not be used together with `Partition`.      | `"group_id"`            | String               | Yes      |
| `Partition`        | The Kafka partition to read from without a consumer group (default is 0).   | `"partition"`           | Integer              | Yes      |
| `TlsCertFile`      | The TLS certificate file path for Kafka (optional).                          | `"tls_cert_file"`       | String (File Path)   | Yes      |
| `TlsKeyFile`       | The TLS key file path for Kafka (optional).                                  | `"tls_key_file"`        | String (File Path)   | Yes      |
| `DisableTls`       | Connect to the brokers without TLS (default is false).                       | `"disable_tls"`         | Bool                 | Yes      |

### RabbitMq Object
| Field Name     | Description                                                                                              | YAML Key          | Data Type          | Optional |
|----------------|----------------------------------------------------------------------------------------------------------|-------------------|--------------------|----------|
| `Broker`       | Hostname of the RabbitMQ broker.                                                                         | `"broker"`        | String             | No       |
| `Port`         | Port of the RabbitMQ broker (default is 5672, or 5671 when using a client certificate).                 | `"port"`          | Integer            | Yes      |
| `QueueName`    | Name of the queue to consume sync requests from.                                                         | `"queue"`         | String             | No       |
| `Vhost`        | The virtual host to connect to.                                                                          | `"vhost"`         | String             | No       |
| `ConsumerName` | Consumer tag (default is "fetcharr").                                                                    | `"consumer"`      | String             | Yes      |
| `Username`     | Username to authenticate with (not required when using a client certificate).                           | `"username"`      | String             | Yes      |
| `Password`     | Password to authenticate with (not required when using a client certificate).                           | `"password"`      | String             | Yes      |
| `TlsCertFile`  | Client certificate file. If set together with `TlsKeyFile`, connects via TLS and authenticates with the certificate (SASL EXTERNAL). | `"tls_cert_file"` | String (File Path) | Yes      |
| `TlsKeyFile`   | Client key file for `TlsCertFile`.                                                                       | `"tls_key_file"`  | String (File Path) | Yes      |

### Ticker Object
| Field Name         | Description                                                | YAML Key       | Data Type            | Optional |
|--------------------|------------------------------------------------------------|----------------|----------------------|----------|
| `IntervalSeconds`  | Seconds between invocations of the syncer. Must be >= 300. | `"interval_s"` | Integer (Seconds)    | No       |

## Hooks

### Command Hook Object
| Field Name        | Description                                                                                                       | YAML Key              | Data Type          | Optional |
|-------------------|-------------------------------------------------------------------------------------------------------------------|-----------------------|--------------------|----------|
| `Name`            | The name of the hook. Used in logs and in metrics.                                                                | `"name"`              | String             | No       |
| `Stage`           | Hooks can run at different stages. This variable defines at which stage it should run.                            | `"stage"`             | Stage Enum         | No       |
| `Cmds`            | The command with its arguments that is supposed to be run                                                         | `"cmds"`              | Array of string    | No       |
| `ExitOnError`     | Whether a failure in this hook should be ignored or stop the application. Can only be used if the stage is `PRE`. | `"exit_on_error"`     | Bool               | Yes      |

###  Webhook Object
| Field Name        | Description                                                                                                       | YAML Key              | Data Type          | Optional |
|-------------------|-------------------------------------------------------------------------------------------------------------------|-----------------------|--------------------|----------|
| `Name`            | The name of the hook. Used in logs and in metrics.                                                                | `"name"`              | String             | No       |
| `Stage`           | Hooks can run at different stages. This variable defines at which stage it should run.                            | `"stage"`             | Stage Enum         | No       |
| `Endpoint`        | The endpoint to connect to                                                                                        | `"endpoint"`          | String             | No       |
| `Verb`            | The HTTP verb to use. Must be one of GET, POST, PATCH, HEAD.                                                      | `"verb"`              | String             | No       |
| `Data`            | The data to send to the endpoint                                                                                  | `"data"`              | String             | Yes      |
| `EncodedDataFile` | Path of a local file's content to send to the endpoint                                                            | `"encoded_data_file"` | String (File Path) | Yes      |
| `ExitOnError`     | Whether a failure in this hook should be ignored or stop the application. Can only be used if the stage is `PRE`. | `"exit_on_error"`     | Bool               | Yes      |

## Stages

### Stage Enum
| Field Name              | When is it executed?                                                            |
|-------------------------|---------------------------------------------------------------------------------|
| `PRE`                   | Before a sync is started                                                        |
| `POST_SUCCESS`          | After a successful sync happened (possibly no actual data has been transferred) |
| `POST_SUCCESS_TRANSFER` | After a successful sync happened where actual data has been transferred         |
| `POST_FAILURE`          | After a sync that was not successful                                            |
