package gdprauditlog_test

import (
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/jeffersongoncalves/laravel-go-gdpr"
	"github.com/jeffersongoncalves/laravel-go-gdpr-audit-log"
	"github.com/jeffersongoncalves/laravel-go-privacy"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestLogsColumnNamesAndDetectsTampering(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{
			gdpr.New(func(cfg *privacy.Config) {
				cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
					{Column: "name"}, {Column: "email", Anonymize: privacy.Hash},
				}}}
			}),
			gdprauditlog.New(),
		},
	}, laraveltest.Env(map[string]string{
		"APP_KEY":       "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"GDPR_HASH_KEY": "gdpr-test-key",
		"DATABASE_URL":  "sqlite::memory:",
	}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	ana := privacy.NewSubject("Customer", 1)
	support := privacy.NewSubject("User", 7)

	viewed := must(gdprauditlog.Viewed(ctx, ana, "Support ticket #42"))
	viewed.Actor = &support
	log := must(gdprauditlog.Record(ctx, viewed))
	if log.Action != "viewed" || *log.Purpose != "Support ticket #42" || !slices.Equal(log.Columns.V, []string{"name", "email"}) {
		t.Errorf("log = %+v", log)
	}

	if _, ok, err := gdprauditlog.Updated(ctx, ana, "updated_at"); ok || err != nil {
		t.Error("updated_at is not personal data")
	}
	entry, ok, err := gdprauditlog.Updated(ctx, ana, "email", "updated_at")
	if !ok || err != nil || !slices.Equal(entry.Columns, []string{"email"}) {
		t.Fatalf("updated = %+v %v %v", entry, ok, err)
	}
	must(gdprauditlog.Record(ctx, entry))
	must(gdprauditlog.Record(ctx, gdprauditlog.Deleted(ana)))
	if _, err := gdprauditlog.Viewed(ctx, privacy.NewSubject("Order", 1), "x"); err == nil {
		t.Error("Order is not declared")
	}

	if n := must(model.Query[privacy.AuditLog]().Count(ctx)); n != 3 {
		t.Errorf("entries = %d", n)
	}
	client.Command("gdpr:audit-verify").AssertSuccessful()

	if _, err := db.Table("privacy_audit_logs").Where("id", "=", 2).Update(ctx, db.Values{"action": "viewed"}); err != nil {
		t.Fatal(err)
	}
	if broken := must(gdprauditlog.Verify(ctx)); broken != 2 {
		t.Errorf("broken = %d", broken)
	}
	client.Command("gdpr:audit-verify").AssertFailed()
}
