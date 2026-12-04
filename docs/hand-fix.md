# Hand fix

The factory exhausted its fix budget with the gates still failing; the code was repaired by hand on 2026-12-03.

- Cause: The generation had 50 files (limit 40), extensionless fixtures (Makefile, gradlew, .sln) and skill scripts the factory rejects, so reconcile failed before a workspace existed; verify.sh also read the AGENTS.md of the working directory instead of the target repo.
- Fix: Rebuilt the workspace from the stored generation with no API call, fixtures stored as .txt and restored in the test temp copy, verify.sh now reads only repo/target.
- Effort: about 60 minutes.
