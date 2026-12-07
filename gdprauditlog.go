// Package gdprauditlog is the GDPR audit trail (Arts. 5(2), 30 and 32) for Laravel for Go: who
// viewed, changed, deleted or anonymized personal data. Column names only, never values;
// append-only and hash-chained, so gdpr:audit-verify finds an entry altered, removed from the
// middle or inserted.
//
// Anonymizations (DSAR erasure, retention) are logged by the privacy engine on its own. Call
// Viewed, Updated and Deleted where it happens, then Record.
package gdprauditlog

import (
	"context"
	"fmt"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"github.com/jeffersongoncalves/laravel-go-privacy"
)

func declared(ctx context.Context, kind string) ([]string, error) {
	var columns []string
	for _, row := range privacy.From(ctx).Inventory() {
		if row["model"] == kind {
			columns = append(columns, row["column"])
		}
	}
	if columns == nil {
		return nil, fmt.Errorf("%w %q: declare it in privacy.Config.Models", privacy.ErrUnknownModel, kind)
	}
	return columns, nil
}

// Viewed is a "viewed" entry: the subject's data was shown, for purpose. No columns = every
// declared column. Set Actor (and .Request(r)) before Record.
func Viewed(ctx context.Context, subject privacy.Subject, purpose string, columns ...string) (privacy.Entry, error) {
	if len(columns) == 0 {
		var err error
		if columns, err = declared(ctx, subject.Kind); err != nil {
			return privacy.Entry{}, err
		}
	}
	return privacy.Entry{Action: "viewed", Subject: &subject, Columns: columns, Purpose: purpose}, nil
}

// Updated is an "updated" entry: of the changed columns, only declared personal data counts.
// ok is false when none of them is personal data (nothing to log).
func Updated(ctx context.Context, subject privacy.Subject, changed ...string) (entry privacy.Entry, ok bool, err error) {
	all, err := declared(ctx, subject.Kind)
	if err != nil {
		return privacy.Entry{}, false, err
	}
	var columns []string
	for _, column := range all {
		if slices.Contains(changed, column) {
			columns = append(columns, column)
		}
	}
	return privacy.Entry{Action: "updated", Subject: &subject, Columns: columns}, columns != nil, nil
}

// Deleted is a "deleted" entry: the subject's record was deleted.
func Deleted(subject privacy.Subject) privacy.Entry {
	return privacy.Entry{Action: "deleted", Subject: &subject}
}

// Record appends an entry to the chain (any action: exported, shared...). It fails without a
// hash key (GDPR_HASH_KEY / APP_KEY).
func Record(ctx context.Context, entry privacy.Entry) (privacy.AuditLog, error) {
	return privacy.From(ctx).Record(ctx, entry)
}

// Verify returns the id of the first entry where the chain breaks, 0 when intact.
func Verify(ctx context.Context) (int64, error) { return privacy.From(ctx).VerifyAudit(ctx) }

// VerifyCommand is gdpr:audit-verify: it fails when the chain is broken.
type VerifyCommand struct{}

func (VerifyCommand) Name() string { return "gdpr:audit-verify" }
func (VerifyCommand) Description() string {
	return "Check that the GDPR audit log hash chain is intact"
}
func (VerifyCommand) Run(ctx context.Context, out *console.Console) error {
	broken, err := Verify(ctx)
	if err != nil {
		return err
	}
	if broken != 0 {
		return fmt.Errorf("the audit log chain breaks at entry #%d: it or the entry before it was altered, removed or inserted", broken)
	}
	out.Success("The audit log is intact.")
	return nil
}

// Package registers gdpr:audit-verify.
type Package struct{}

// New returns the package.
func New() *Package { return &Package{} }

// Register adds the command.
func (*Package) Register(app *laravel.Registrar) error {
	app.Commands(VerifyCommand{})
	return nil
}
