# Hand fix

The factory exhausted its fix budget with the gates still failing; the code was repaired by hand on 2026-12-03.

- Cause: The generation had 50 files (limit 40), extensionless fixtures (Makefile, gradlew, .sln) and skill scripts the factory rejects, so reconcile failed before a workspace existed; verify.sh also read the AGENTS.md of the working directory instead of the target repo.
- Fix: Rebuilt the workspace from the stored generation with no API call, fixtures stored as .txt and restored in the test temp copy, verify.sh now reads only repo/target.
- Effort: about 60 minutes.

## Follow-up 2026-12-04: CI coverage

- Cause: Actions CI on Linux measured 79.0% total coverage (local Windows run: 80.9%), below the 80% gate; the duplicate entrypoint `cmd/agents-md-by-stack` added uncovered statements.
- Fix: removed the duplicate entrypoint (`cmd/amd` is the documented one) and added internal tests for message truncation (`Error()`, `newError`), finding order (`sortFindings`) and source lookup (`sourceExistsInRepo`). CI measured 79.9% after the first round, so the second round adds the last two.
- Effort: about 15 minutes.
