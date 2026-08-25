package service

import (
	"context"
	"testing"
	"time"

	"go05-charity-project/internal/model"
)

func TestRefundedDonationReceiptIsNoLongerValid(t *testing.T) {
	now := time.Date(2026, 8, 25, 9, 0, 0, 0, time.UTC)
	svc, st, hasher := testEnv(t, now)
	ctx := context.Background()
	orgUser := mustUser(t, st, hasher, "orgreceiptlife", "org123x", model.RoleOrg)
	_ = mustOrg(t, svc, st, orgUser)
	donor := mustUser(t, st, hasher, "receiptdonor", "pass123", model.RoleDonor)
	p := publishedProject(t, svc, st, orgUser, now)
	d, err := svc.Donation.Donate(ctx, donor, p.ID, model.DonateRequest{AmountCents: 20_000, Channel: model.ChannelWechat})
	if err != nil { t.Fatal(err) }
	if d.ReceiptCode == "" { t.Fatal("confirmed threshold donation did not issue receipt") }
	before, err := svc.Receipt.Verify(ctx, d.ReceiptCode)
	if err != nil { t.Fatal(err) }
	if !before.Valid { t.Fatal("receipt should be valid before refund") }
	if _, err := svc.Donation.Refund(ctx, donor, d.ID); err != nil { t.Fatal(err) }
	after, err := svc.Receipt.Verify(ctx, d.ReceiptCode)
	if err != nil { t.Fatal(err) }
	if after.Valid {
		t.Fatalf("refunded donation receipt still verifies as valid: code=%s amount=%d project=%q", after.Code, after.AmountCents, after.ProjectTitle)
	}
}
