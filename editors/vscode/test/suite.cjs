const assert = require("node:assert");
const vscode = require("vscode");

async function until(what, check) {
  for (let i = 0; i < 100; i++) {
    const value = await check();
    if (value) return value;
    await new Promise((r) => setTimeout(r, 100));
  }
  throw new Error(`timed out waiting for ${what}`);
}

exports.run = async () => {
  const root = vscode.workspace.workspaceFolders[0].uri;
  const codes = (uri) => vscode.languages.getDiagnostics(uri).map((d) => d.code).join(" ");

  const spec = await vscode.workspace.openTextDocument(vscode.Uri.joinPath(root, "app.spec.env"));
  assert.equal(spec.languageId, "envcharter");
  await until("spec findings", () => codes(spec.uri) === "E-SPEC");

  const env = await vscode.workspace.openTextDocument(vscode.Uri.joinPath(root, "app.env"));
  const editor = await vscode.window.showTextDocument(env);
  await until("env findings", () => codes(env.uri) === "E-TOKEN");

  const actions = await vscode.commands.executeCommand("vscode.executeCodeActionProvider", env.uri, new vscode.Range(0, 0, 0, 1));
  const fix = actions.find((a) => a.title.startsWith("Generate"));
  assert(fix, "no quick fix");
  await vscode.workspace.applyEdit(fix.edit);
  assert.match(editor.document.lineAt(0).text, /^SECRET=[A-Za-z0-9]{8}$/);
  await until("the finding to clear", () => codes(env.uri) === "");

  const items = await vscode.commands.executeCommand("vscode.executeCompletionItemProvider", spec.uri, new vscode.Position(2, 12));
  assert(items.items.some((i) => i.label === "base-url"), "no completion for type=");

  // The scopes themes color, in a spec and in a plain env file.
  const scope = async (uri, text) => {
    const tokens = await vscode.commands.executeCommand("_workbench.captureSyntaxTokens", uri);
    return tokens.filter((t) => t.c.includes(text)).map((t) => `${t.c}|${t.t}`).join("\n");
  };
  assert.match(await scope(spec.uri, "@env"), /^@env\|.*keyword\.other\.directive/m);
  assert.match(await scope(spec.uri, "len"), /^len\|.*attribute-name/m);
  assert.match(await scope(spec.uri, "SECRET"), /variable\.other/);
  assert.match(await scope(spec.uri, "CHANGE_ME"), /^<CHANGE_ME>\|.*placeholder/m);
  const plain = vscode.Uri.joinPath(root, "plain.env");
  await vscode.workspace.fs.writeFile(plain, Buffer.from("# @env len=8\nA=x<CHANGE_ME:hint>y\n"));
  assert.equal((await vscode.workspace.openTextDocument(plain)).languageId, "dotenv");
  assert.match(await scope(plain, "@env"), /^@env\|.*keyword\.other\.directive/m);
  assert.match(await scope(plain, "CHANGE_ME"), /^<CHANGE_ME:hint>\|.*placeholder/m);

  // A variant is highlighted and checked too.
  const local = await vscode.workspace.openTextDocument(vscode.Uri.joinPath(root, "ui.env.local"));
  assert.equal(local.languageId, "dotenv");
  await until("variant findings", () => codes(local.uri) === "E-LEN");

  // Click "Rotate" above a key.
  const ui = await vscode.workspace.openTextDocument(vscode.Uri.joinPath(root, "ui.env"));
  await vscode.window.showTextDocument(ui);
  const lens = await until("a rotate lens", async () => {
    const lenses = await vscode.commands.executeCommand("vscode.executeCodeLensProvider", ui.uri, 10);
    return lenses.find((l) => l.command?.title.includes("Rotate"));
  });
  await vscode.commands.executeCommand(lens.command.command, ...lens.command.arguments);
  await until("a new token", () => /^TOKEN=[A-Za-z0-9]{9}$/.test(ui.lineAt(0).text));
};
