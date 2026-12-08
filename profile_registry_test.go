package sandbox

import (
	"context"
	"sync"
	"testing"
)

func TestRegistryConcurrentCreateAndLateInstanceReceipt(t *testing.T) {
	store := &profileHTTPTestStore{revisions: map[string]int64{}, rows: map[string][]byte{}}
	a := profileRegistry{store: store, team: "a", endpoint: "sandbox.example"}
	b := profileRegistry{store: store, team: "a", endpoint: "https://SANDBOX.example:443/"}
	members := []profileMember{{CPU: 2, MemorySize: 4096, CloudName: "abx_report_2_4096_d"}}
	request := map[string]any{"name": "report"}
	ctx := context.Background()
	var wg sync.WaitGroup
	winners := make(chan *profileFamily, 2)
	for token, r := range map[string]profileRegistry{"one": a, "two": b} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f, e := r.BeginCreate(ctx, "report", token, request, members)
			if e == nil {
				winners <- f
			}
		}()
	}
	wg.Wait()
	close(winners)
	if len(winners) != 1 {
		t.Fatalf("got %d reservations", len(winners))
	}
	fam := <-winners
	scope, _ := a.scope()
	before := store.revisions[scope]
	if _, err := b.BeginCreate(ctx, "report", fam.Token, request, members); err != nil || store.revisions[scope] != before {
		t.Fatalf("replay changed the row: %v", err)
	}
	claim := func(f *profileFamily) {
		t.Helper()
		if ok, e := b.Claim(ctx, f.ID, f.OperationID, 0); e != nil || !ok {
			t.Fatalf("claim %v %v", ok, e)
		}
	}
	finish := func(f *profileFamily, id string) {
		t.Helper()
		if _, e := a.Finish(ctx, f.ID, f.OperationID, 0, "done", id, map[string]string{"http_status": "200"}); e != nil {
			t.Fatal(e)
		}
	}
	claim(fam)
	if _, e := a.Claim(ctx, fam.ID, fam.OperationID, 0); e == nil {
		t.Fatal("accepted an unconfirmed physical write")
	}
	finish(fam, "original")
	if e := b.CheckLaunch(ctx, fam.ID, fam.OperationID); e != nil {
		t.Fatal(e)
	}
	deletion, e := a.BeginChange(ctx, fam.ID, "delete", nil)
	if e != nil {
		t.Fatal(e)
	}
	if f, e := b.Lookup(ctx, "", "", fam.OperationID, ""); e != nil || f != nil {
		t.Fatal("stale create ID exposed a new operation")
	}
	if e := b.CheckLaunch(ctx, fam.ID, fam.OperationID); e == nil {
		t.Fatal("accepted new launch during delete")
	}
	claim(deletion)
	finish(deletion, "original")
	before = store.revisions[scope]
	if e := b.RecordInstance(ctx, fam.ID, "original", "s1"); e != nil {
		t.Fatal(e)
	}
	if e := b.RecordInstance(ctx, fam.ID, "original", "s1"); e != nil || before != store.revisions[scope] {
		t.Fatalf("instance receipt replaced Team state: %v", e)
	}
	replacement, e := b.BeginCreate(ctx, "report", "new-token", request, members)
	if e != nil {
		t.Fatal(e)
	}
	claim(replacement)
	finish(replacement, "replacement")
	if e := b.RecordInstance(ctx, replacement.ID, "replacement", "s1"); e == nil {
		t.Fatal("same-name replacement claimed an existing instance")
	}
	rows, e := a.Instances(ctx, []string{"s1", "missing"})
	if e != nil || len(rows) != 1 || rows["s1"].DefaultID != "original" {
		t.Fatalf("unexpected origins %v %v", rows, e)
	}
	b.team = "other"
	if f, e := b.Instance(ctx, "s1"); e != nil || f != nil {
		t.Fatal("cross-Team origin")
	}
}
