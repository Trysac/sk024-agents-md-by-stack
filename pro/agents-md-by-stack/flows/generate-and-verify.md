# Step-by-Step Agent Flow: Generate & Verify

1. **Inspect Repository Root**:
   Run `amd detect <repo> --format json`.
   - If `SK024-R05` is reported because multiple stacks exist, ask the user which stack to target and re-run with `--stack <go|rust|jvm|dotnet>`.
2. **Generate Draft**:
   Run `amd gen <repo> --max-lines 40 --out AGENTS.md --format json`.
3. **Verify Draft**:
   Run `amd verify <repo> --file AGENTS.md --format md`.
   - Confirm exit code is `0` and `Findings: 0`.
4. **Deliver Result**:
   Present the generated `AGENTS.md` and the verification summary report.
