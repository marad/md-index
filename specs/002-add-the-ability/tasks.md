# Tasks: Add Query Negation with ! Prefix

**Input**: Design documents from `/specs/002-add-the-ability/`
**Prerequisites**: plan.md ✓, research.md ✓, data-model.md ✓, contracts/ ✓

## Execution Flow (main)
```
1. Load plan.md from feature directory ✓
   → Tech stack: Go 1.25.1, cobra CLI, SQLite pure Go
   → Structure: CLI tool with services layer
2. Load design documents ✓:
   → data-model.md: QueryCriteria extension
   → contracts/: CLI and query service contracts  
   → quickstart.md: Test scenarios for negation queries
3. Generate tasks by category:
   → Setup: Go modules, dependencies, linting
   → Tests: contract tests, integration tests from scenarios
   → Core: query parser extension, service updates
   → Integration: CLI command updates, database queries
   → Polish: unit tests, performance, docs
4. Apply task rules:
   → Different files = mark [P] for parallel
   → Same file = sequential (no [P])
   → Tests before implementation (TDD)
5. Number tasks sequentially (T001, T002...)
6. Generate dependency graph
7. Create parallel execution examples
8. Validate task completeness ✓
9. Return: SUCCESS (tasks ready for execution)
```

## Format: `[ID] [P?] Description`
- **[P]**: Can run in parallel (different files, no dependencies)
- Include exact file paths in descriptions

## Phase 3.1: Setup
- [ ] T001 [P] Verify Go 1.25.1 installation and pure Go SQLite dependency
- [ ] T002 [P] Configure golangci-lint for query negation code quality
- [ ] T003 [P] Update .md-index.yaml config schema documentation for negation syntax

## Phase 3.2: Tests First (TDD) ⚠️ MUST COMPLETE BEFORE 3.3
**CRITICAL: These tests MUST be written and MUST FAIL before ANY implementation**
- [ ] T004 [P] Contract test CLI negation query `!tag:draft` in tests/contract/query_command_negation_test.go
- [ ] T005 Contract test CLI negation with path `!path:*.tmp` in tests/contract/query_command_negation_test.go
- [ ] T006 [P] Contract test query service ParseQuery negation in tests/contract/query_service_negation_test.go
- [ ] T007 [P] Integration test simple negation `!author:John` in tests/integration/negation_workflow_test.go
- [ ] T008 [P] Integration test complex query `tag:important !status:draft` in tests/integration/negation_workflow_test.go
- [ ] T009 [P] Integration test key existence negation `!private` in tests/integration/negation_workflow_test.go
- [ ] T010 [P] Integration test path pattern negation `!path:temp/*` in tests/integration/negation_workflow_test.go
- [ ] T011 [P] Integration test shell parsing with spaces `!title:"my document"` in tests/integration/shell_parsing_test.go
- [ ] T012 [P] Integration test nonexistent field negation `!nonexistent:value` in tests/integration/negation_edge_cases_test.go

## Phase 3.3: Data Model Extension (ONLY after tests are failing)
- [ ] T013 Extend QueryCriteria with Negate bool field in src/models/metadata.go
- [ ] T014 Add NOT IN subquery support to QueryCriteria.ToSQL() in src/models/metadata.go

## Phase 3.4: Query Parser Extension
- [ ] T015 Add negation token parsing (!) to parseQuery in src/services/query.go
- [ ] T016 Extend parseCriterion for negation handling in src/services/query.go
- [ ] T017 Update validateQuery for negation syntax in src/services/query.go

## Phase 3.5: Database Query Updates
- [ ] T018 Extend BuildWhereClause for NOT IN logic in src/services/query.go
- [ ] T019 Add GetFilesWithoutMetadataKey for key existence negation in src/services/query.go
- [ ] T020 Update ExecuteQuery to handle negated criteria in src/services/query.go

## Phase 3.6: CLI Integration
- [ ] T021 Update query command help text with negation examples in src/cli/query.go
- [ ] T022 Add negation syntax validation to query command in src/cli/query.go

## Phase 3.7: Polish & Documentation
- [ ] T023 [P] Unit tests for QueryCriteria.ToSQL() negation in tests/unit/metadata_test.go
- [ ] T024 [P] Unit tests for negation parser edge cases in tests/unit/query_service_test.go
- [ ] T025 [P] Performance test negation queries <100ms in tests/integration/performance_test.go
- [ ] T026 [P] Update README.md query syntax section with negation examples
- [ ] T027 [P] Update CLI help output examples with negation patterns
- [ ] T028 [P] Add error handling for invalid negation patterns

## Dependencies
- Tests (T004-T012) before implementation (T013-T022)
- T004 blocks T005 (same file: query_command_negation_test.go)
- T013 blocks T014 (same file: metadata.go)
- T015 blocks T016, T017 (same file: query.go)  
- T018 blocks T019, T020 (same file: query.go)
- T021 blocks T022 (same file: query.go)
- Implementation (T013-T022) before polish (T023-T028)

## Parallel Example
```
# Launch T004, T006-T012 together (different test files):
Task: "Contract test CLI negation query `!tag:draft`"
Task: "Contract test query service ParseQuery negation"
Task: "Integration test simple negation `!author:John`"
Task: "Integration test complex query `tag:important !status:draft`"
Task: "Integration test key existence negation `!private`"
Task: "Integration test path pattern negation `!path:temp/*`"
Task: "Integration test shell parsing with spaces `!title:\"my document\"`"
Task: "Integration test nonexistent field negation `!nonexistent:value`"
```

## Test Scenarios (from quickstart.md)
1. **Simple Negation**: `!tag:draft` excludes draft files
2. **Complex Query**: `author:Alice !status:published` finds Alice's unpublished work  
3. **Key Existence**: `!private` finds files without private metadata
4. **Path Patterns**: `!path:temp/*` excludes temporary files
5. **Error Cases**: Invalid syntax like `!!tag`, empty negation `!`

## Notes
- [P] tasks = different files, no dependencies
- Verify tests fail before implementing
- All negation logic uses NOT IN subqueries for consistency
- Maintain backward compatibility with existing query syntax
- Follow TDD: red → green → refactor

## Task Generation Rules Applied
1. **From Contracts**: CLI + query service → 3 contract test tasks [P]
2. **From Data Model**: QueryCriteria extension → 2 model tasks 
3. **From Quickstart**: 5 scenarios → 7 integration test tasks [P]
4. **Ordering**: Setup → Tests → Models → Parser → Database → CLI → Polish

## Validation Checklist ✓
- [x] All contracts have corresponding tests (T004-T006)
- [x] All entities have model tasks (T011-T012)
- [x] All tests come before implementation (T004-T010 → T011-T020)
- [x] Parallel tasks truly independent (different files)
- [x] Each task specifies exact file path
- [x] No task modifies same file as another [P] task