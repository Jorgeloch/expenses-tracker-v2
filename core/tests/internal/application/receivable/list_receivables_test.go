package receivable_test

import (
	"errors"
	"testing"

	appdto "github.com/jorgeloch/expreses_tracker/core/internal/application/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/receivable/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListReceivablesAcceptanceExample(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	account := f.account(t, ctx)
	luiza := f.tag(t, ctx, "Luiza", true)
	f.purchase(t, ctx, account, "710.52", "2026-11-20", 3, ref(luiza.ID))

	page, err := f.list.Execute(ctx, dto.ListReceivablesRequestDTO{})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("list = %+v, %v", page, err)
	}
	got := page.Items[0]
	if got.TagID != luiza.ID || got.Name != "Luiza" || got.Due != "236.84" || got.Upcoming != "473.68" || got.Repaid != "0.00" || got.Balance != "236.84" {
		t.Errorf("receivable = %+v", got)
	}

	f.repayment(t, ctx, "236.84", "2026-12-09", ref(luiza.ID))
	page, _ = f.list.Execute(ctx, dto.ListReceivablesRequestDTO{})
	if got := page.Items[0]; got.Repaid != "236.84" || got.Balance != "0.00" || got.Due != "236.84" {
		t.Errorf("after the repayment = %+v", got)
	}
}

func TestListReceivablesListsEveryPersonTagByNamePaged(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	f.tag(t, ctx, "Zeca", true)
	f.tag(t, ctx, "Ana", true)
	f.tag(t, ctx, "Trip", false)
	f.tag(t, ctx, "Bia", true)

	page, err := f.list.Execute(ctx, dto.ListReceivablesRequestDTO{PageRequestDTO: appdto.PageRequestDTO{PageSize: ts.Ptr(2)}})
	if err != nil {
		t.Fatal(err)
	}
	if page.TotalItems != 3 || page.TotalPages != 2 || len(page.Items) != 2 || page.Items[0].Name != "Ana" || page.Items[1].Name != "Bia" {
		t.Errorf("page = %+v", page)
	}
	if z := page.Items[0]; z.Due != "0.00" || z.Upcoming != "0.00" || z.Repaid != "0.00" || z.Balance != "0.00" {
		t.Errorf("a person with nothing has zeros: %+v", z)
	}
	next, _ := f.list.Execute(ctx, dto.ListReceivablesRequestDTO{PageRequestDTO: appdto.PageRequestDTO{Page: ts.Ptr(2), PageSize: ts.Ptr(2)}})
	if len(next.Items) != 1 || next.Items[0].Name != "Zeca" {
		t.Errorf("page 2 = %+v", next.Items)
	}
}

func TestListReceivablesIgnoresOtherUsers(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	other, _ := ts.UserContext(t)
	account := f.account(t, ctx)
	luiza := f.tag(t, ctx, "Luiza", true)
	f.purchase(t, ctx, account, "100.00", "2026-11-20", 1, ref(luiza.ID))
	f.tag(t, other, "Luiza", true)

	page, err := f.list.Execute(other, dto.ListReceivablesRequestDTO{})
	if err != nil || len(page.Items) != 1 || page.Items[0].Due != "0.00" || page.Items[0].TagID == luiza.ID {
		t.Errorf("another user's view = %+v, %v", page, err)
	}
}

func TestListReceivablesErrors(t *testing.T) {
	f := newFixture()
	if _, err := f.list.Execute(t.Context(), dto.ListReceivablesRequestDTO{}); !errors.Is(err, domainerr.ErrUnauthorized) {
		t.Errorf("no actor = %v", err)
	}
	ctx, _ := ts.UserContext(t)
	if _, err := f.list.Execute(ctx, dto.ListReceivablesRequestDTO{PageRequestDTO: appdto.PageRequestDTO{PageSize: ts.Ptr(101)}}); !errors.Is(err, domainerr.ErrValidation) {
		t.Errorf("bad pageSize = %v", err)
	}
}

func TestListReceivablesSplitsSharedRepaymentWhateverThePage(t *testing.T) {
	f := newFixture()
	ctx, _ := ts.UserContext(t)
	luiza := f.tag(t, ctx, "Luiza", true) // created first: gets the odd cent
	bob := f.tag(t, ctx, "Bob", true)
	f.repayment(t, ctx, "100.01", "2026-12-01", ref(luiza.ID), ref(bob.ID))
	want := map[string]string{luiza.ID: "50.01", bob.ID: "50.00"}

	for _, size := range []int{1, 20} {
		for p := 1; p <= 2; p++ {
			page, err := f.list.Execute(ctx, dto.ListReceivablesRequestDTO{PageRequestDTO: appdto.PageRequestDTO{Page: ts.Ptr(p), PageSize: ts.Ptr(size)}})
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range page.Items {
				if r.Repaid != want[r.TagID] {
					t.Errorf("pageSize %d page %d: %s repaid %s, want %s", size, p, r.Name, r.Repaid, want[r.TagID])
				}
			}
		}
	}
}
