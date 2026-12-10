# 0019. Shared tagging service in application/tagging, per-module tag use cases

- **Status:** Accepted
- **Date:** 2026-12-09

## Context
Four application modules need the same tag operations: expenses, incomes and recurring
expenses (run the rules on create, load the tags of a page, replace an item's tags, drop the
tags of a deleted item) and the invoice import (suggest tags in the preview, tag the confirmed
rows). The tag rules module needs the same "refresh the rule tags of these items" logic for
`POST /tag-rules/apply`. Application modules must not import each other, and each use case
must live in its own file in its module (CLAUDE.md, ADR 0003).

## Decision
- `internal/application/tagging` is a shared, non-module package holding `Tagger`, a plain
  struct over the three tag repository ports (`ITagRepository`, `ITagRuleRepository`,
  `ITagAssignmentRepository`). It has no use cases and no HTTP surface. It offers: `TagNew` /
  `Refresh` (run the rules), `Suggest` (preview only, saves nothing), `Load` / `LoadOne`
  (bulk-load tags for responses), `Set` (replace an item's tags), `Remove` (item deleted),
  and `ParseFilter` (listing filter). It never opens a transaction: callers run it inside
  theirs.
- `tagging.Item` describes an item for the rules and the share checks (ID, amount, rule
  subject). For a series it is built from the **latest** segment; the ID is the `SeriesID`.
- The three `PUT …/:id/tags` routes are one use case per item module
  (`expense/set_expense_tags.go`, `income/set_income_tags.go`,
  `recurringexpense/set_recurring_expense_tags.go`): each loads its item (404 for another
  user's), builds the `tagging.Item` and calls `Tagger.Set`. They return the item's DTO.
- DTOs shared by several modules (`ItemTagDTO`, `ShareDTO`, `TagRefDTO`,
  `SetItemTagsRequestDTO`, `TagFilterRequestDTO`) live in the global `application/dto`.
- The `tag/` and `tagrule/` modules own the CRUD of tags and rules and `ApplyTagRules`, which
  also goes through `Tagger.Refresh`.
- Removing a tag from the rules (tag deleted) is domain logic: `entity.TagRule.RemoveTag`,
  then `ITagRuleRepository.Update`; the repository only lists the rules of a tag
  (`ListByTag`).

## Alternatives considered
- A generic `tag.SetItemTags{Kind}` use case in the `tag/` module (the first plan): it must
  load expenses, incomes and recurring expenses, so `tag/` would depend on three item
  repositories and know how each resolves its series and amount; the item modules know that
  already.
- Each item module re-implementing the rule/merge logic: three copies of non-trivial code
  (dismissals, share overflow), bound to diverge.
- A `RemoveTag(tagID)` repository method doing the rule update in SQL: puts the "a rule left
  empty is disabled" rule in persistence and in the fakes twice.

## Consequences
- The item use cases gain a `Tagger tagging.Tagger` field; every place that builds them
  (`BuildDeps`, test fixtures) must set it, or the zero value panics on first use.
- `Tagger` is application code returning DTOs, so it is tested like a use case, with the
  in-memory fakes.
- `SetItemTagsRequestDTO` doesn't follow the `<UseCaseName>RequestDTO` naming, because three
  use cases share it.
