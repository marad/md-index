# Feature Specification: Query Negation with '!' Sign

**Feature Branch**: `002-add-the-ability`  
**Created**: 2025-09-26  
**Status**: Draft  
**Input**: User description: "add the ability to negate query criterions using '!' sign"

## Execution Flow (main)
```
1. Parse user description from Input
   → If empty: ERROR "No feature description provided"
2. Extract key concepts from description
   → Identify: actors, actions, data, constraints
3. For each unclear aspect:
   → Mark with [NEEDS CLARIFICATION: specific question]
4. Fill User Scenarios & Testing section
   → If no clear user flow: ERROR "Cannot determine user scenarios"
5. Generate Functional Requirements
   → Each requirement must be testable
   → Mark ambiguous requirements
6. Identify Key Entities (if data involved)
7. Run Review Checklist
   → If any [NEEDS CLARIFICATION]: WARN "Spec has uncertainties"
   → If implementation details found: ERROR "Remove tech details"
8. Return: SUCCESS (spec ready for planning)
```

---

## ⚡ Quick Guidelines
- ✅ Focus on WHAT users need and WHY
- ❌ Avoid HOW to implement (no tech stack, APIs, code structure)
- 👥 Written for business stakeholders, not developers

### Section Requirements
- **Mandatory sections**: Must be completed for every feature
- **Optional sections**: Include only when relevant to the feature
- When a section doesn't apply, remove it entirely (don't leave as "N/A")

### For AI Generation
When creating this spec from a user prompt:
1. **Mark all ambiguities**: Use [NEEDS CLARIFICATION: specific question] for any assumption you'd need to make
2. **Don't guess**: If the prompt doesn't specify something (e.g., "login system" without auth method), mark it
3. **Think like a tester**: Every vague requirement should fail the "testable and unambiguous" checklist item
4. **Common underspecified areas**:
   - User types and permissions
   - Data retention/deletion policies  
   - Performance targets and scale
   - Error handling behaviors
   - Integration requirements
   - Security/compliance needs

---

## Clarifications

### Session 2025-09-26
- Q: How should the system handle negated non-existent fields (e.g., `!nonexistent:value`)? → A: Ignore silently (no effect on results)
- Q: What should happen when a query contains only negation criteria that would exclude all files? → A: Return empty results with success message
- Q: How should the system handle double negation (e.g., `!!tag:value`)? → A: Treat as invalid syntax and return error
- Q: How should spaces be handled in negated values (e.g., `!title:my document`)? → A: shell handles this, program doesn't need to do anything more
- Q: When combining multiple negation criteria with positive criteria, what is the logical relationship? → A: use AND relationship

### Session 2025-09-26 (Updated)
- **Design Change**: Switched from `-` to `!` prefix for negation to avoid conflicts with CLI flags (-l, -v, -f, etc.)
- **Rationale**: The `-` prefix would interfere with command-line flags and require complex escaping or parsing logic
- **Impact**: All examples and requirements updated to use `!` instead of `-` for query negation

## User Scenarios & Testing *(mandatory)*

### Primary User Story
Users can exclude files from search results by prefixing query criteria with an exclamation mark ('!'), allowing them to filter out unwanted content and narrow their search results more precisely.

### Acceptance Scenarios
1. **Given** a file with tag "draft", **When** user searches with "!tag:draft", **Then** that file should not appear in results
2. **Given** files with various authors including "John", **When** user searches with "!author:John", **Then** only files not authored by John appear in results
3. **Given** files in both "docs/" and "blog/" directories, **When** user searches with "!path:blog/*", **Then** only files outside the blog directory appear in results
4. **Given** files with and without "urgent" tag, **When** user searches with "tag:important !tag:urgent", **Then** only files tagged "important" but not "urgent" appear in results

### Edge Cases
- What happens when negating a non-existent field (e.g., "!nonexistent:value")? → Silently ignored
- How does system handle double negation (e.g., "!!tag:value")? → Return error "Invalid query syntax: double negation not supported"
- What happens with empty negation (e.g., just "!")? → Return error "Invalid query syntax: empty negation operator"
- What occurs when all criteria are negated and would exclude all files? → Return empty results with message "No files match the specified criteria"
- How are spaces handled in negated values (e.g., "!title:my document")? → Shell handles parsing, no special treatment needed

## Requirements *(mandatory)*

### Functional Requirements
- **FR-001**: System MUST recognize query criteria prefixed with '!' as negation operators
- **FR-002**: System MUST exclude files matching negated criteria from search results
- **FR-003**: System MUST combine positive and negative criteria in a single query using logical AND relationship (all criteria must be satisfied)
- **FR-004**: System MUST support negation for all existing query field types (tags, author, path, title, etc.)
- **FR-005**: System MUST handle negated criteria with the same syntax rules as positive criteria (colon separation, value parsing)
- **FR-006**: System MUST return empty results with success message when negated query excludes all possible results
- **FR-007**: System MUST silently ignore negated non-existent fields (no effect on search results)
- **FR-008**: System MUST return error for double negation syntax (e.g., "!!tag:value")
- **FR-009**: System MUST rely on shell argument parsing for handling spaces in negated values (no additional escaping required for '!' prefix)

*Example of marking unclear requirements:*
- **FR-006**: System MUST authenticate users via [NEEDS CLARIFICATION: auth method not specified - email/password, SSO, OAuth?]
- **FR-007**: System MUST retain user data for [NEEDS CLARIFICATION: retention period not specified]

### Key Entities *(include if feature involves data)*
- **Query Criterion**: Represents a search filter with field name, operator (positive/negative), and value
- **Search Result**: Collection of files that match all positive criteria and exclude all negative criteria

---

## Review & Acceptance Checklist
*GATE: Automated checks run during main() execution*

### Content Quality
- [x] No implementation details (languages, frameworks, APIs)
- [x] Focused on user value and business needs
- [x] Written for non-technical stakeholders
- [x] All mandatory sections completed

### Requirement Completeness
- [x] No [NEEDS CLARIFICATION] markers remain
- [x] Requirements are testable and unambiguous  
- [x] Success criteria are measurable
- [x] Scope is clearly bounded
- [x] Dependencies and assumptions identified

---

## Execution Status
*Updated by main() during processing*

- [x] User description parsed
- [x] Key concepts extracted
- [x] Ambiguities marked
- [x] User scenarios defined
- [x] Requirements generated
- [x] Entities identified
- [ ] Review checklist passed

---
