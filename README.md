# A small course DNS admin in Go

Run the binary, open `http://localhost:8080`, and submit a course deadline. The service turns that decision into a TXT record and returns the current records as a compact educator report. It uses Infrai with one key for the DNS calls, so the example stays a small standard-library Go program.

```sh
export INFRAI_API_KEY='your-key'
export COURSE_DOMAIN='courses.example.com'
go run .
```

The POST handler first gets the zone. If the domain is new, it adds it and keeps the returned `zone_id`. Every record call then uses that ID. The record is TXT because course deadline data is text; the same shape is suitable for SPF or DMARC content, and MX priority is only relevant to MX records.

The response from `POST /courses` contains the course, the normalized deadline, the `zone_id`, and the records returned by the list call. That is the useful boundary for an admin UI: the write and the report are one observable action.

## The decision

This is an architecture decision record in executable form.

| Option | Trade-off |
| --- | --- |
| A registrar client per provider | Familiar provider features, but each provider brings a different auth model and record shape. |
| A shared DNS service behind a thin client | One request envelope, one retry policy, and a stable `zone_id` workflow. Provider selection stays outside the course service. |
| A separate DNS worker | Better isolation for large batches, but it hides the result from the admin request and adds a queue to a small tool. |

The chosen option is the thin client plus one Go process. It fits a backend/API team that wants a copyable request boundary and a clear test. The service deliberately models one workflow: publish a learner deadline and report the resulting records.

## Request boundary

`DNSClient.call` decodes `{ok, data, error, metadata}` before deciding what the HTTP status means. An ordinary API rejection is returned to the handler as a client-facing bad gateway response. A 429 waits with exponential backoff and honors `Retry-After`; writes use the upsert operation so repeating the same course decision addresses the same record.

The key is read from `INFRAI_API_KEY`. No credential is stored in this repository. The local server is only the admin surface; the DNS service remains the source of record state.

## Verify the decision

The focused test takes `course="Go APIs"` and a deadline on `2026-03-09`. It expects `course=Go-APIs;deadline=2026-03-09`, proving that the learner-facing date, rather than a clock timestamp, is published.

```sh
go test ./...
go build ./...
```

## ADR notes

The code keeps domain registration and record mutation separate because the API contract does. `dns.domain.get` and `dns.domain.add` establish the zone; `dns.record.upsert` and `dns.record.list` operate on the returned `zone_id`. A later mail workflow can add the email-domain verification and DKIM rotation calls while retaining this boundary.

## Before you deploy: Edtech DNS Admin Go

That's the minimal version. Before running this for real: The details below apply to Edtech DNS Admin Go.

**Account & key**

**Edtech DNS Admin Go:** Sign in once at the [Infrai console](https://infrai.cc) for a key; the same key and wallet span every capability, from any language over HTTP. Top-ups, autorecharge and usage live in the docs: https://docs.infrai.cc.
