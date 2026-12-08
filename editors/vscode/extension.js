'use strict';

const vscode = require('vscode');
const cp = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');

function resolveWorkspaceRoot(uri) {
	if (uri) {
		const folder = vscode.workspace.getWorkspaceFolder(uri);
		if (folder) {
			return folder.uri.fsPath;
		}
	}
	const folders = vscode.workspace.workspaceFolders;
	if (folders && folders.length > 0) {
		return folders[0].uri.fsPath;
	}
	return undefined;
}

function resolveLinExecutable(uri) {
	const cfg = vscode.workspace.getConfiguration('lin', uri);
	const configured = (cfg.get('executablePath') || '').trim();
	if (configured.length > 0) {
		return configured;
	}
	const root = resolveWorkspaceRoot(uri);
	if (root) {
		const binName = process.platform === 'win32' ? 'lin.exe' : 'lin';
		const localBin = path.join(root, '.lin', 'bin', binName);
		if (fs.existsSync(localBin)) {
			return localBin;
		}
	}
	return 'lin';
}

function formatWithLin(exe, text, cwd) {
	return new Promise((resolve, reject) => {
		const tmpName = `lin-fmt-${process.pid}-${Date.now()}-${Math.random().toString(16).slice(2)}.lin`;
		const tmpPath = path.join(os.tmpdir(), tmpName);
		try {
			fs.writeFileSync(tmpPath, text, 'utf8');
		} catch (err) {
			reject(err);
			return;
		}
		cp.execFile(exe, ['fmt', tmpPath], { cwd, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 }, (err, stdout, stderr) => {
			try {
				fs.unlinkSync(tmpPath);
			} catch (_) {
				// Ignore cleanup errors for temp files.
			}
			if (err) {
				reject(new Error(stderr || err.message));
				return;
			}
			resolve(stdout);
		});
	});
}

function activate(context) {
	const output = vscode.window.createOutputChannel('Lin');
	context.subscriptions.push(output);

	const formatter = vscode.languages.registerDocumentFormattingEditProvider('lin', {
		async provideDocumentFormattingEdits(document) {
			const cfg = vscode.workspace.getConfiguration('lin', document.uri);
			if (!cfg.get('format.enable', true)) {
				return [];
			}
			const exe = resolveLinExecutable(document.uri);
			const cwd = resolveWorkspaceRoot(document.uri) || path.dirname(document.uri.fsPath);
			const original = document.getText();
			try {
				const formatted = await formatWithLin(exe, original, cwd);
				if (!formatted || formatted === original) {
					return [];
				}
				const lastLine = document.lineAt(document.lineCount - 1);
				const fullRange = new vscode.Range(0, 0, lastLine.lineNumber, lastLine.text.length);
				return [vscode.TextEdit.replace(fullRange, formatted)];
			} catch (err) {
				output.appendLine(`lin fmt failed: ${err.message}`);
				return [];
			}
		}
	});
	context.subscriptions.push(formatter);

	context.subscriptions.push(
		vscode.commands.registerCommand('lin.formatDocument', async () => {
			await vscode.commands.executeCommand('editor.action.formatDocument');
		})
	);

	context.subscriptions.push(
		vscode.commands.registerCommand('lin.runWorkspaceTests', () => {
			const editor = vscode.window.activeTextEditor;
			const uri = editor ? editor.document.uri : undefined;
			const root = resolveWorkspaceRoot(uri);
			const exe = resolveLinExecutable(uri);
			const terminal = vscode.window.createTerminal({ name: 'Lin Tests', cwd: root });
			terminal.show(true);
			terminal.sendText(`"${exe}" test`);
		})
	);
}

function deactivate() {}

module.exports = {
	activate,
	deactivate
};
