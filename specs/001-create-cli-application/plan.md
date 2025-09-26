
# Implementation Plan: CLI YAML Frontmatter Indexer

**Branch**: `001-create-cli-application` | **Date**: 2025-09-25 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-create-cli-application/spec.md`

## Execution Flow (/plan command scope)
```
1. Load feature spec from Input path
   → If not found: ERROR "No feature spec at {path}"
2. Fill Technical Context (scan for NEEDS CLARIFICATION)
   → Detect Project Type from context (web=frontend+backend, mobile=app+api)
   → Set Structure Decision based on project type
3. Fill the Constitution Check section based on the content of the constitution document.
4. Evaluate Constitution Check section below
   → If violations exist: Document in Complexity Tracking
   → If no justification possible: ERROR "Simplify approach first"
   → Update Progress Tracking: Initial Constitution Check
5. Execute Phase 0 → research.md
   → If NEEDS CLARIFICATION remain: ERROR "Resolve unknowns"
6. Execute Phase 1 → contracts, data-model.md, quickstart.md, agent-specific template file (e.g., `CLAUDE.md` for Claude Code, `.github/copilot-instructions.md` for GitHub Copilot, `GEMINI.md` for Gemini CLI, `QWEN.md` for Qwen Code or `AGENTS.md` for opencode).
7. Re-evaluate Constitution Check section
   → If new violations: Refactor design, return to Phase 1
   → Update Progress Tracking: Post-Design Constitution Check
8. Plan Phase 2 → Describe task generation approach (DO NOT create tasks.md)
9. STOP - Ready for /tasks command
```

**IMPORTANT**: The /plan command STOPS at step 7. Phases 2-4 are executed by other commands:
- Phase 2: /tasks command creates tasks.md
- Phase 3-4: Implementation execution (manual or via tools)

## Summary
CLI tool that recursively scans directories for files with YAML frontmatter, extracts metadata, builds a SQLite index, and provides querying capabilities. Single-user CLI application with focus on performance and reliability for large directory structures.

## Technical Context
**Language/Version**: Go 1.21+  
**Primary Dependencies**: cobra, yaml.v3, modernc.org/sqlite, viper, slog (stdlib)  
**Storage**: SQLite database  
**Testing**: go test with testify, fstest, exec (stdlib)  
**Target Platform**: Cross-platform (Linux, macOS, Windows) with static linking (CGO_ENABLED=0)
**Project Type**: single - determines source structure  
**Performance Goals**: Must handle large directories efficiently without hard size limits  
**Constraints**: Must skip corrupted files gracefully, log warnings appropriately  
**Scale/Scope**: Must scale to handle any directory size, single generic user

## Constitution Check
*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Initial Assessment**: All constitutional principles can be satisfied. No violations identified.

**Post-Design Re-evaluation**:

**I. Specification-First Development**: ✅ PASS - Complete specification exists at spec.md with all clarifications resolved

**II. Test-Driven Development (NON-NEGOTIABLE)**: ✅ PASS - Designed comprehensive test strategy including contract tests (CLI interface), integration tests (quickstart scenarios), and unit tests (business logic). Tests will be written before implementation.

**III. Constitutional Compliance**: ✅ PASS - This planning phase validates adherence to all principles, design documents reference constitutional requirements

**IV. Structured Planning Process**: ✅ PASS - Following specification → planning → task generation → implementation workflow. All Phase 1 artifacts completed.

**V. Documentation-Driven Architecture**: ✅ PASS - Created comprehensive design documents (data-model.md, contracts/, quickstart.md) with rationale for all decisions. System contracts explicitly defined.

**VI. Static first**: ✅ PASS - Go implementation with static linking (CGO_ENABLED=0) confirmed in research.md. Single binary with minimal OS dependencies.

**Final Assessment**: All constitutional principles satisfied. Ready for Phase 2 planning.

## Project Structure

### Documentation (this feature)
```
specs/[###-feature]/
├── plan.md              # This file (/plan command output)
├── research.md          # Phase 0 output (/plan command)
├── data-model.md        # Phase 1 output (/plan command)
├── quickstart.md        # Phase 1 output (/plan command)
├── contracts/           # Phase 1 output (/plan command)
└── tasks.md             # Phase 2 output (/tasks command - NOT created by /plan)
```

### Source Code (repository root)
```
# Option 1: Single project (DEFAULT)
src/
├── models/
├── services/
├── cli/
└── lib/

tests/
├── contract/
├── integration/
└── unit/

# Option 2: Web application (when "frontend" + "backend" detected)
backend/
├── src/
│   ├── models/
│   ├── services/
│   └── api/
└── tests/

frontend/
├── src/
│   ├── components/
│   ├── pages/
│   └── services/
└── tests/

# Option 3: Mobile + API (when "iOS/Android" detected)
api/
└── [same as backend above]

ios/ or android/
└── [platform-specific structure]
```

**Structure Decision**: Option 1 (Single project) - This is a CLI application with no web or mobile components

## Phase 0: Outline & Research
1. **Extract unknowns from Technical Context** above:
   - For each NEEDS CLARIFICATION → research task
   - For each dependency → best practices task
   - For each integration → patterns task

2. **Generate and dispatch research agents**:
   ```
   For each unknown in Technical Context:
     Task: "Research {unknown} for {feature context}"
   For each technology choice:
     Task: "Find best practices for {tech} in {domain}"
   ```

3. **Consolidate findings** in `research.md` using format:
   - Decision: [what was chosen]
   - Rationale: [why chosen]
   - Alternatives considered: [what else evaluated]

**Output**: research.md with all NEEDS CLARIFICATION resolved

## Phase 1: Design & Contracts
*Prerequisites: research.md complete*

1. **Extract entities from feature spec** → `data-model.md`:
   - Entity name, fields, relationships
   - Validation rules from requirements
   - State transitions if applicable

2. **Generate API contracts** from functional requirements:
   - For each user action → endpoint
   - Use standard REST/GraphQL patterns
   - Output OpenAPI/GraphQL schema to `/contracts/`

3. **Generate contract tests** from contracts:
   - One test file per endpoint
   - Assert request/response schemas
   - Tests must fail (no implementation yet)

4. **Extract test scenarios** from user stories:
   - Each story → integration test scenario
   - Quickstart test = story validation steps

5. **Update agent file incrementally** (O(1) operation):
   - Run `.specify/scripts/bash/update-agent-context.sh opencode`
     **IMPORTANT**: Execute it exactly as specified above. Do not add or remove any arguments.
   - If exists: Add only NEW tech from current plan
   - Preserve manual additions between markers
   - Update recent changes (keep last 3)
   - Keep under 150 lines for token efficiency
   - Output to repository root

**Output**: data-model.md, /contracts/*, failing tests, quickstart.md, agent-specific file

## Phase 2: Task Planning Approach
*This section describes what the /tasks command will do - DO NOT execute during /plan*

**Task Generation Strategy**:
- Load `.specify/templates/tasks-template.md` as base structure
- Generate tasks from Phase 1 design docs (contracts/cli-interface.md, data-model.md, quickstart.md)
- Each CLI command contract → contract test task [P] (index, query, info commands)
- Each entity from data-model.md → model creation task [P] (File, Metadata entities)
- Each quickstart scenario → integration test task (basic indexing, edge cases, output formats)
- Implementation tasks to make all tests pass (following TDD Red-Green-Refactor)

**Specific Task Categories**:
1. **Contract Tests**: Validate CLI interface behavior, argument parsing, exit codes, output formats
2. **Entity Tests**: Test database schema, YAML parsing, file system operations
3. **Integration Tests**: End-to-end scenarios from quickstart.md
4. **Implementation Tasks**: Core business logic to make tests pass

**Ordering Strategy**:
- TDD order: All tests before any implementation code
- Dependency order: Database schema → Models → Services → CLI interface
- Mark [P] for parallel execution on independent components
- Contract tests can run in parallel with entity tests
- Integration tests depend on implementation completion

**Estimated Output**: 28-32 numbered, ordered tasks covering:
- 3 contract test files (CLI commands)
- 2 entity test files (File, Metadata)
- 3 integration test scenarios
- 8-12 implementation tasks (database, parsing, CLI, error handling)
- 2-3 build/packaging tasks

**Dependencies Identified**:
- Database schema creation must precede model implementation
- YAML parsing logic needed before file indexing
- CLI argument parsing needed before command execution
- Error handling patterns established early for consistent behavior

**Parallelization Opportunities**:
- Contract tests for different commands can run simultaneously
- Entity tests for File and Metadata can be developed in parallel
- CLI parsing and database operations are independent initially

**IMPORTANT**: This phase will be executed by the /tasks command, NOT by /plan. The /plan command stops here.

## Phase 3+: Future Implementation
*These phases are beyond the scope of the /plan command*

**Phase 3**: Task execution (/tasks command creates tasks.md)  
**Phase 4**: Implementation (execute tasks.md following constitutional principles)  
**Phase 5**: Validation (run tests, execute quickstart.md, performance validation)

## Complexity Tracking
*Fill ONLY if Constitution Check has violations that must be justified*

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |


## Progress Tracking
*This checklist is updated during execution flow*

**Phase Status**:
- [x] Phase 0: Research complete (/plan command)
- [x] Phase 1: Design complete (/plan command)
- [x] Phase 2: Task planning complete (/plan command - describe approach only)
- [ ] Phase 3: Tasks generated (/tasks command)
- [ ] Phase 4: Implementation complete
- [ ] Phase 5: Validation passed

**Gate Status**:
- [x] Initial Constitution Check: PASS
- [x] Post-Design Constitution Check: PASS
- [x] All NEEDS CLARIFICATION resolved
- [x] Complexity deviations documented (None required)

---
*Based on Constitution v1.0.0 - See `/memory/constitution.md`*
