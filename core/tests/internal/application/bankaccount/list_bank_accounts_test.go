package bankaccount_test

import (
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/bankaccount/dto"
	ts "github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func TestListBankAccountsOnlyShowsOwn(t *testing.T) {
	f := newFixture()
	mine, _ := ts.UserContext(t)
	theirs, _ := ts.UserContext(t)
	f.mustCreate(t, mine)
	f.mustCreate(t, theirs)

	got, err := ts.Items(f.list.Execute(mine, dto.ListBankAccountsRequestDTO{}))
	if err != nil || len(got) != 1 {
		t.Errorf("list = %+v, %v", got, err)
	}
}
