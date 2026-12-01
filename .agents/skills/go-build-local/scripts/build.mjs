import { execFileSync } from 'node:child_process';
import { lstatSync, readdirSync } from 'node:fs';
import path from 'node:path';
import { locate } from '../../go-implement-service/scripts/workspace.mjs';

export function build({ root }) {
  const cwd = locate(root);
  const { GOOS, GOARCH, GOHOSTOS, GOHOSTARCH } = JSON.parse(execFileSync('go',
    ['env', '-json', 'GOOS', 'GOARCH', 'GOHOSTOS', 'GOHOSTARCH'], { cwd, encoding: 'utf8', timeout: 30_000 }));
  if (GOOS !== GOHOSTOS || GOARCH !== GOHOSTARCH) {
    throw new Error('Go 本机开发构建的目标应为 ' + GOHOSTOS + '/' + GOHOSTARCH +
      '，当前 GOOS/GOARCH 为 ' + GOOS + '/' + GOARCH);
  }
  return { command: 'go', args: ['build', '-o', '{buildOutput}', './cmd/server'], cwd,
    target: GOOS + '/' + GOARCH, buildOutputEnv: 'BIFANG_BUILD_OUTPUT' };
}

export function collectArtifacts({ route, buildOutput }) {
  if (!buildOutput || !lstatSync(buildOutput, { throwIfNoEntry: false })?.isDirectory()) {
    throw new Error('Go 本机开发构建需要 Harness 本轮输出目录');
  }
  const filename = route.target.startsWith('windows/') ? 'server.exe' : 'server';
  const file = path.join(buildOutput, filename);
  const entries = readdirSync(buildOutput);
  const stat = lstatSync(file, { throwIfNoEntry: false });
  if (entries.length !== 1 || entries[0] !== filename || !stat?.isFile() || !stat.size) {
    throw new Error('Go 本机开发构建应只生成一个非空二进制 ' + filename);
  }
  return [file];
}
