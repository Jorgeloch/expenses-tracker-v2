package persistence_test

import (
	"errors"
	"testing"

	"github.com/jorgeloch/expreses_tracker/core/internal/application/actor"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/domainerr"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/entity"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/repository"
	"github.com/jorgeloch/expreses_tracker/core/internal/domain/valueobject"
	"github.com/jorgeloch/expreses_tracker/core/internal/infrastructure/persistence"
)

func TestTagRepositoryCreateAndFind(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")

	tag, _ := entity.NewTag(me.ID, "Luiza", "#a1b2c3", true)
	if err := repo.Create(ctx, tag); err != nil {
		t.Fatal(err)
	}
	got, err := repo.FindByID(ctx, me.ID, tag.ID)
	if err != nil || got != tag {
		t.Fatalf("FindByID = %+v, %v; want %+v", got, err, tag)
	}
	var row struct{ CreatedBy *string }
	db.Raw("SELECT created_by::text FROM tags WHERE id = ?", tag.ID.Value).Scan(&row)
	if row.CreatedBy == nil || *row.CreatedBy != me.ID.String() {
		t.Errorf("created_by = %v, want the acting user", row.CreatedBy)
	}
}

func TestTagRepositoryUniqueNameIgnoresCase(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")

	first := storedTag(t, db, ctx, me, "Ágata", false)
	for _, name := range []string{"ágata", "ÁGATA", "Ágata"} {
		dup, _ := entity.NewTag(me.ID, name, "", false)
		if err := repo.Create(ctx, dup); !errors.Is(err, domainerr.ErrConflict) {
			t.Errorf("duplicate %q should conflict, got %v", name, err)
		}
	}
	other := storedTag(t, db, ctx, me, "Other", false)
	other.Name = "ágata"
	if err := repo.Update(ctx, other); !errors.Is(err, domainerr.ErrConflict) {
		t.Errorf("renaming to a taken name should conflict, got %v", err)
	}

	if err := repo.SoftDelete(ctx, me.ID, first.ID); err != nil {
		t.Fatal(err)
	}
	again, _ := entity.NewTag(me.ID, "ágata", "", false)
	if err := repo.Create(ctx, again); err != nil {
		t.Errorf("the name should be reusable after a soft delete: %v", err)
	}

	// Another user can use the same name.
	ctx2, you := ownerContext(t, db, "you@example.com")
	theirs, _ := entity.NewTag(you.ID, "ágata", "", false)
	if err := repo.Create(ctx2, theirs); err != nil {
		t.Errorf("tag names are per user: %v", err)
	}
}

func TestTagRepositoryUserScope(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	_, you := ownerContext(t, db, "you@example.com")
	mine := storedTag(t, db, ctx, me, "mine", false)

	if _, err := repo.FindByID(ctx, you.ID, mine.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("another user's tag: %v", err)
	}
	if got, _ := repo.FindByIDs(ctx, you.ID, []valueobject.ID{mine.ID}); len(got) != 0 {
		t.Errorf("FindByIDs returned another user's tag: %+v", got)
	}
	changed := mine
	changed.UserID = you.ID
	if err := repo.Update(ctx, changed); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("Update of another user's tag: %v", err)
	}
	if err := repo.SoftDelete(ctx, you.ID, mine.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("SoftDelete of another user's tag: %v", err)
	}
}

func TestTagRepositoryFindByIDs(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	b := storedTag(t, db, ctx, me, "b", false)
	a := storedTag(t, db, ctx, me, "A", false)
	gone := storedTag(t, db, ctx, me, "gone", false)
	_ = repo.SoftDelete(ctx, me.ID, gone.ID)
	unknown, _ := valueobject.GenerateID()

	got, err := repo.FindByIDs(ctx, me.ID, []valueobject.ID{b.ID, a.ID, gone.ID, unknown})
	if err != nil || len(got) != 2 || got[0].ID != a.ID || got[1].ID != b.ID {
		t.Errorf("FindByIDs = %+v, %v; want a, b only", got, err)
	}
	if got, err := repo.FindByIDs(ctx, me.ID, nil); err != nil || len(got) != 0 {
		t.Errorf("FindByIDs(nil) = %+v, %v", got, err)
	}
}

func TestTagRepositoryListByUser(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	_, you := ownerContext(t, db, "you@example.com")
	storedTag(t, db, ctx, me, "carol", true)
	storedTag(t, db, ctx, me, "Alice", false)
	storedTag(t, db, ctx, me, "bob", true)
	_ = repo.Create(actor.WithUser(ctx, you.ID), mustTag(t, you, "zed"))

	page, err := repo.ListByUser(ctx, me.ID, repository.TagFilter{}, repository.Page{Offset: 0, Limit: 2})
	if err != nil || page.Total != 3 || len(page.Items) != 2 || page.Items[0].Name != "Alice" || page.Items[1].Name != "bob" {
		t.Errorf("page 1 = %+v, %v", page, err)
	}
	page, _ = repo.ListByUser(ctx, me.ID, repository.TagFilter{}, repository.Page{Offset: 2, Limit: 2})
	if len(page.Items) != 1 || page.Items[0].Name != "carol" {
		t.Errorf("page 2 = %+v", page)
	}
	yes, no := true, false
	persons, _ := repo.ListByUser(ctx, me.ID, repository.TagFilter{IsPerson: &yes}, repository.All)
	if persons.Total != 2 || len(persons.Items) != 2 {
		t.Errorf("persons = %+v", persons)
	}
	normal, _ := repo.ListByUser(ctx, me.ID, repository.TagFilter{IsPerson: &no}, repository.All)
	if normal.Total != 1 || normal.Items[0].Name != "Alice" {
		t.Errorf("normal = %+v", normal)
	}
}

func mustTag(t *testing.T, u entity.User, name string) entity.Tag {
	t.Helper()
	tag, err := entity.NewTag(u.ID, name, "", false)
	if err != nil {
		t.Fatal(err)
	}
	return tag
}

func TestTagRepositoryUpdate(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	tag := storedTag(t, db, ctx, me, "Luiza", false)

	name, color, person := "Lu", "#ffffff", true
	if err := tag.Change(entity.TagChanges{Name: &name, Color: &color, IsPerson: &person}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, tag); err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.FindByID(ctx, me.ID, tag.ID); got != tag {
		t.Errorf("after update = %+v, want %+v", got, tag)
	}
	missing := mustTag(t, me, "never stored")
	if err := repo.Update(ctx, missing); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("Update of an unknown tag: %v", err)
	}
}

func TestTagRepositorySoftDelete(t *testing.T) {
	db := openTestDB(t)
	repo := persistence.TagRepository{DB: db}
	ctx, me := ownerContext(t, db, "me@example.com")
	tag := storedTag(t, db, ctx, me, "gone", false)
	if err := repo.SoftDelete(ctx, me.ID, tag.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.FindByID(ctx, me.ID, tag.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("deleted tag still visible: %v", err)
	}
	if by := deletedBy(t, db, "tags", tag.ID.Value); by == nil || *by != me.ID.Value {
		t.Errorf("deleted_by = %v, want the acting user", by)
	}
	if err := repo.SoftDelete(ctx, me.ID, tag.ID); !errors.Is(err, domainerr.ErrNotFound) {
		t.Errorf("second delete: %v", err)
	}
}
