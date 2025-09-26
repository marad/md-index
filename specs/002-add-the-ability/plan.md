
# Implementation Plan: Query Negation with '!' Sign

**Branch**: `002-add-the-ability` | **Date**: 2025-09-26 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/002-add-the-ability/spec.md`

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
Add query negation capability using '!' prefix to allow users to exclude files from search results. Users can combine positive and negative criteria (e.g., "tag:important !tag:draft") to filter results more precisely. Technical approach involves extending the existing query parser and execution engine to handle negation operators while maintaining backward compatibility.

## Technical Context
**Language/Version**: Go 1.25.1  
**Primary Dependencies**: cobra (CLI), viper (config), modernc.org/sqlite (pure Go SQLite), slog (logging)  
**Storage**: SQLite database with pure Go driver (no CGO dependencies)  
**Testing**: Go test framework with testify assertions, contract/integration/unit test structure  
**Target Platform**: Multi-platform CLI (darwin/linux/windows on amd64/arm64)
**Project Type**: single (CLI application with database backend)  
**Performance Goals**: Fast query execution (<100ms for typical queries), efficient file indexing  
**Constraints**: Static linking (CGO_ENABLED=0), pure Go dependencies, backward compatibility  
**Scale/Scope**: CLI tool for personal/team use (hundreds of files, sub-second response times)

## Constitution Check
*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Initial Constitution Check (✅ COMPLETED)
**Specification-First Development**: ✅ PASS - Complete feature spec exists in [spec.md](./spec.md) with business focus, user value, and acceptance criteria defined  
**Test-Driven Development**: ✅ PASS - TDD approach planned with contract tests, integration tests, and unit tests before implementation  
**Constitutional Compliance**: ✅ PASS - This constitution check validates adherence to all constitutional principles  
**Structured Planning Process**: ✅ PASS - Following specification → planning → task generation → implementation workflow  
**Documentation-Driven Architecture**: ✅ PASS - Design decisions documented with rationale, contracts to be explicitly defined  
**Static First**: ✅ PASS - Project uses pure Go dependencies (modernc.org/sqlite) and static linking (CGO_ENABLED=0)

### Post-Design Constitution Check (✅ COMPLETED)
**Specification-First Development**: ✅ PASS - Feature fully specified before design, no implementation details in spec  
**Test-Driven Development**: ✅ PASS - Contracts define testable behaviors, quickstart provides test scenarios, ready for test-first implementation  
**Constitutional Compliance**: ✅ PASS - Design adheres to all constitutional principles without violations  
**Structured Planning Process**: ✅ PASS - Completed research → data-model → contracts → quickstart workflow as required  
**Documentation-Driven Architecture**: ✅ PASS - All design decisions documented in research.md, contracts explicitly defined, data model specified  
**Static First**: ✅ PASS - Design maintains pure Go approach, no CGO dependencies introduced

**Final Gate Status**: PASS - Ready to proceed to task generation phase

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

**Structure Decision**: Option 1 (Single project) - CLI application with existing src/ structure (cli/, database/, models/, services/, utils/)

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
- Generate tasks from Phase 1 contracts and data model
- Contract-driven approach: Each contract violation → failing test task
- Implementation tasks: Make failing tests pass
- TDD ordering: Tests before implementation, dependencies before dependents

**Specific Task Categories**:

1. **Contract Test Tasks** [P] - Parallel execution  
   - Query parser contract tests (`!key:value`, `!key`, `!path:pattern`)
   - CLI command contract tests (argument parsing, error handling)  
   - SQL generation contract tests (NOT IN subqueries)
   - Backwards compatibility contract tests

2. **Data Model Tasks** [P] - Parallel execution
   - Extend QueryCriteria struct with negation fields
   - Add validation methods for negated criteria
   - Update JSON serialization for new fields

3. **Integration Test Tasks** - Sequential (depends on contracts)
   - Quickstart scenario tests (basic negation, combined queries)
   - End-to-end CLI workflow tests with negation
   - Performance validation tests (<100ms)
   - Error handling integration tests

4. **Implementation Tasks** - Sequential (make tests pass)
   - Extend ParseQuery method for negation parsing
   - Update buildQuery/buildFileQuery for NOT IN generation  
   - Enhance error messages for double negation validation
   - Update help examples with negation syntax

**Ordering Strategy**:
- **Phase A**: Contract tests (all [P] parallel)  
- **Phase B**: Data model implementation (make contract tests pass)
- **Phase C**: Integration tests (validate full workflows)
- **Phase D**: Implementation completion (make integration tests pass)
- **Phase E**: Documentation and examples updates

**Estimated Output**: 18-22 numbered tasks in priority order
- 6-8 contract test tasks [P]
- 3-4 data model tasks [P] 
- 4-5 integration test tasks
- 3-4 implementation tasks
- 2-3 documentation tasks

**Dependencies**:
- Contract tests are independent [P]
- Implementation tasks depend on contract tests
- Integration tests depend on basic implementation
- Documentation tasks depend on completed implementation

**IMPORTANT**: This phase is executed by the /tasks command, NOT by /plan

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
- [x] Complexity deviations documented

---
*Based on Constitution v1.0.0 - See `/memory/constitution.md`*
