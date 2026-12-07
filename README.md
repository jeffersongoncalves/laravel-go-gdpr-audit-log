![Laravel Go GDPR Audit Log](banners/laravel-go-gdpr-audit-log.png)

# Laravel Go GDPR Audit Log

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-gdpr-audit-log?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-gdpr-audit-log/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-gdpr-audit-log/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-gdpr-audit-log/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-gdpr-audit-log?style=flat-square)](LICENSE.md)

GDPR audit trail (Arts. 5(2), 30 and 32) for [Laravel for Go](https://go.laravel.com): who viewed, changed, deleted or anonymized personal data. Column names only, never values; append-only and hash-chained in the [laravel-go-privacy](https://github.com/jeffersongoncalves/laravel-go-privacy) engine's `privacy_audit_logs`, so `gdpr:audit-verify` finds an entry altered, removed from the middle or inserted. The personal data is declared on [laravel-go-gdpr](https://github.com/jeffersongoncalves/laravel-go-gdpr).

Go port of [jeffersongoncalves/laravel-gdpr-audit-log](https://github.com/jeffersongoncalves/laravel-gdpr-audit-log).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-gdpr-audit-log
```

```go
laravel.Options{
	Packages: []laravel.Package{
		gdpr.New(func(cfg *privacy.Config) { cfg.Models = ... }), // the declared personal data
		gdprauditlog.New(),                                      // gdpr:audit-verify
	},
}
```

The chain is keyed with `GDPR_HASH_KEY` (then `PRIVACY_HASH_KEY`, then `APP_KEY`); rotating the key makes older entries fail verification.

## Usage

Anonymizations (DSAR erasure, retention) are logged by the engine on its own. Log the rest where it happens:

```go
ana := privacy.NewSubject("Customer", customer.ID)

entry, err := gdprauditlog.Viewed(r, ana, "Support ticket #42") // every declared column
entry.Actor = &staff
gdprauditlog.Record(r, entry.Request(r))                        // + IP and user agent

if entry, ok, err := gdprauditlog.Updated(r, ana, "email", "updated_at"); ok { // only "email" counts
	gdprauditlog.Record(r, entry)
}
gdprauditlog.Record(r, gdprauditlog.Deleted(ana))
gdprauditlog.Record(r, privacy.Entry{Action: "shared", Subject: &ana, Purpose: "payment processor"})

gdprauditlog.Verify(r) // id of the first broken entry, 0 when intact
```

```bash
your-app gdpr:audit-verify
```

Errors come back as `error` (undeclared model, no hash key, query errors). Differences from the PHP package: no model trait or observers (call the helpers), and the log lives in the engine's table.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
