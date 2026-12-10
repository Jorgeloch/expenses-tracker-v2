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

func TestPurgeDeletedAccounts(t *testing.T) {
	a, b := newID(t), newID(t)
	data := &testsupport.InMemoryAccountData{DeletedUsers: []valueobject.ID{a, b}}
	tx := &txCounter{}
	uc := user.PurgeDeletedAccounts{AccountData: data, Tx: tx}
	cutoff := time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)

	out, err := uc.Execute(context.Background(), dto.PurgeDeletedAccountsRequestDTO{Before: cutoff})
	if err != nil || out.Purged != 2 {
		t.Fatalf("Execute = %+v, %v; want 2 purged", out, err)
	}
	if len(data.Purged) != 2 || data.Purged[0] != a || data.Purged[1] != b || tx.n != 2 {
		t.Errorf("purged %v in %d transactions, want both accounts, one transaction each", data.Purged, tx.n)
	}
	if !data.LastBefore.Equal(cutoff) {
		t.Errorf("cutoff = %v, want %v", data.LastBefore, cutoff)
	}
}

func TestPurgeDeletedAccountsStopsAtTheFirstError(t *testing.T) {
	boom := errors.New("boom")
	data := &testsupport.InMemoryAccountData{DeletedUsers: []valueobject.ID{newID(t), newID(t)}, PurgeErr: boom}
	uc := user.PurgeDeletedAccounts{AccountData: data, Tx: testsupport.NoTx{}}

	out, err := uc.Execute(context.Background(), dto.PurgeDeletedAccountsRequestDTO{Before: time.Now()})
	if !errors.Is(err, boom) || out.Purged != 0 || len(data.Purged) != 0 {
		t.Errorf("Execute = %+v, %v; want nothing purged and the error", out, err)
	}
}

func TestPurgeDeletedAccountsListError(t *testing.T) {
	boom := errors.New("boom")
	uc := user.PurgeDeletedAccounts{AccountData: &testsupport.InMemoryAccountData{ListErr: boom}, Tx: testsupport.NoTx{}}
	if _, err := uc.Execute(context.Background(), dto.PurgeDeletedAccountsRequestDTO{Before: time.Now()}); !errors.Is(err, boom) {
		t.Errorf("Execute = %v, want the list error", err)
	}
}
