import * as fs from "node:fs";
import * as vscode from "vscode";
import { LanguageClient } from "vscode-languageclient/node";

let client: LanguageClient | undefined;

function serverPath(context: vscode.ExtensionContext): string {
  const configured = vscode.workspace.getConfiguration("envcharter").get<string>("path");
  if (configured) return configured;
  const name = process.platform === "win32" ? "envcharter.exe" : "envcharter";
  const bundled = context.asAbsolutePath(`bin/${name}`);
  return fs.existsSync(bundled) ? bundled : name;
}

async function start(context: vscode.ExtensionContext): Promise<void> {
  const command = serverPath(context);
  client = new LanguageClient(
    "envcharter",
    "envcharter",
    { command, args: ["lsp"] },
    { documentSelector: [{ scheme: "file", language: "envcharter" }, { scheme: "file", language: "dotenv" }, { scheme: "file", pattern: "**/*.env" }] },
  );
  try {
    await client.start();
  } catch (error) {
    client = undefined;
    void vscode.window.showErrorMessage(`envcharter could not start ${command}: ${error}. Set "envcharter.path" to the program.`);
  }
}

async function stop(): Promise<void> {
  const running = client;
  client = undefined;
  await running?.stop();
}

export async function activate(context: vscode.ExtensionContext): Promise<void> {
  const restart = async () => {
    await stop();
    await start(context);
  };
  context.subscriptions.push(
    vscode.commands.registerCommand("envcharter.restart", restart),
    vscode.workspace.onDidChangeConfiguration((e) => e.affectsConfiguration("envcharter.path") && restart()),
  );
  await start(context);
}

export const deactivate = stop;
