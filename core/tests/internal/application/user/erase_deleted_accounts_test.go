package user_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/user"
	"github.com/jorgeloch/expreses_tracker/core/internal/application/user/dto"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/tests/internal/testsupport"
)

func newID(t *testing.T) valueobject.ID {
	t.Helper()
	id, err := valueobject.GenerateID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// failOnSecondErase fails every Erase after the first one.
type failOnSecondErase struct {
	*testsupport.InMemoryAccountData
	err error
}

func (f *failOnSecondErase) Erase(ctx context.Context, id valueobject.ID) error {
	if len(f.Erased) >= 1 {
		return f.err
	}
	return f.InMemoryAccountData.Erase(ctx, id)
}

// txCounter counts the transactions it opens.
type txCounter struct{ n int }

func (c *txCounter) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	c.n++
	return fn(ctx)
}

func TestEraseDeletedAccounts(t *testing.T) {
	a, b, c := newID(t), newID(t), newID(t)
	data := &testsupport.InMemoryAccountData{DeletedUsers: []valueobject.ID{a, b, c}}
	tx := &txCounter{}
	uc := user.EraseDeletedAccounts{AccountData: data, Tx: tx}
	cutoff := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)

	out, err := uc.Execute(context.Background(), dto.EraseDeletedAccountsRequestDTO{Before: cutoff})
	if err != nil || out.Erased != 3 {
		t.Fatalf("Execute = %+v, %v; want 3 erased", out, err)
	}
	if len(data.Erased) != 3 || data.Erased[0] != a || data.Erased[2] != c || tx.n != 3 {
		t.Errorf("erased %v in %d transactions, want the 3 accounts in one transaction each", data.Erased, tx.n)
	}
	if !data.LastBefore.Equal(cutoff) {
		t.Errorf("cutoff = %v, want %v", data.LastBefore, cutoff)
	}
}

func TestEraseDeletedAccountsNothingToDo(t *testing.T) {
	uc := user.EraseDeletedAccounts{AccountData: &testsupport.InMemoryAccountData{}, Tx: testsupport.NoTx{}}
	out, err := uc.Execute(context.Background(), dto.EraseDeletedAccountsRequestDTO{Before: time.Now()})
	if err != nil || out.Erased != 0 {
		t.Errorf("Execute = %+v, %v; want 0, nil", out, err)
	}
}

func TestEraseDeletedAccountsStopsAtTheFirstError(t *testing.T) {
	a, b := newID(t), newID(t)
	boom := errors.New("boom")
	data := &testsupport.InMemoryAccountData{DeletedUsers: []valueobject.ID{a, b}}
	// Fails on the second account: the first one is already erased and counted.
	failing := &failOnSecondErase{InMemoryAccountData: data, err: boom}
	uc := user.EraseDeletedAccounts{AccountData: failing, Tx: testsupport.NoTx{}}

	out, err := uc.Execute(context.Background(), dto.EraseDeletedAccountsRequestDTO{Before: time.Now()})
	if !errors.Is(err, boom) || out.Erased != 1 {
		t.Errorf("Execute = %+v, %v; want 1 erased and the error", out, err)
	}
}

func TestEraseDeletedAccountsListError(t *testing.T) {
	boom := errors.New("boom")
	uc := user.EraseDeletedAccounts{AccountData: &testsupport.InMemoryAccountData{ListErr: boom}, Tx: testsupport.NoTx{}}
	if _, err := uc.Execute(context.Background(), dto.EraseDeletedAccountsRequestDTO{Before: time.Now()}); !errors.Is(err, boom) {
		t.Errorf("Execute = %v, want the list error", err)
	}
}
