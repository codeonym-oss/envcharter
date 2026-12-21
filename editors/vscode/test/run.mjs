// Runs suite.cjs inside a real VS Code. Set VSCODE to use an installed one.
import { runTests } from "@vscode/test-electron";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const workspace = mkdtempSync(join(tmpdir(), "envcharter-"));
writeFileSync(join(workspace, "app.spec.env"), "# @env len=8\nSECRET=<CHANGE_ME>\n# @env type=nope\nA=1\n");
writeFileSync(join(workspace, "app.env"), "SECRET=<CHANGE_ME>\nA=1\n");
writeFileSync(join(workspace, "ui.spec.env"), "# @env rotatable=self len=9\nTOKEN=<CHANGE_ME>\n");
writeFileSync(join(workspace, "ui.env"), "TOKEN=old-value\n");
writeFileSync(join(workspace, "ui.env.local"), "# @env len=9\nTOKEN=short\n");
await runTests({
  vscodeExecutablePath: process.env.VSCODE,
  extensionDevelopmentPath: resolve(import.meta.dirname, ".."),
  extensionTestsPath: resolve(import.meta.dirname, "suite.cjs"),
  launchArgs: [workspace, "--disable-extensions", `--user-data-dir=${join(workspace, ".user")}`],
});
