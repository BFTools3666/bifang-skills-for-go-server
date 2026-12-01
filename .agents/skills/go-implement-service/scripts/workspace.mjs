import { spawnSync } from 'node:child_process';
import { lstatSync, readFileSync } from 'node:fs';
import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { generateGoServer } from './scaffold/generate.mjs';
import { serverOptions } from './scaffold/options.mjs';
import { writeNew } from './scaffold/files.mjs';

const targets = /^(?:darwin|linux|windows)\/(?:amd64|arm64)$/u;
const markers = ['go.mod', 'cmd/server/main.go', 'configs/config.yaml', 'internal/api/router.go'];
const releaseScript = 'scripts/harness-release.mjs';
const legacyPackage = 'cmd/harness-package/main.go';

function memberFile(root, relative, strict = true) {
  const parts = relative.split('/');
  let current = root;
  for (const [index, part] of parts.entries()) {
    current = path.join(current, part);
    const entry = lstatSync(current, { throwIfNoEntry: false });
    if (!entry) return false;
    if (!(index === parts.length - 1 ? entry.isFile() : entry.isDirectory())) {
      if (!strict) return false;
      throw new Error('Go 成员文件应为普通文件：' + relative);
    }
  }
  return true;
}

export function locate(root) {
  const nested = path.join(root, path.basename(root) + '_server');
  const state = lstatSync(nested, { throwIfNoEntry: false });
  if (state && !state.isDirectory()) throw new Error('Server 成员应为普通目录');
  const member = state ? nested : root;
  for (const marker of markers) if (!memberFile(member, marker)) throw new Error('Go 成员缺少普通文件：' + marker);
  return member;
}

function releaseRunner(cwd, argument, stage) {
  if (memberFile(cwd, releaseScript, false)) return { command: 'node', args: [releaseScript, argument] };
  if (stage === 'test') throw new Error('test 发布需要支持 config-test.yaml 的 ' + releaseScript + ' 和 Go 配置导出入口');
  if (memberFile(cwd, legacyPackage)) return { command: 'go', args: ['run', './cmd/harness-package', argument] };
  throw new Error('Go 成员缺少发布入口：' + releaseScript);
}

export function validateOptions({ options = {} }) {
  return serverOptions(options);
}

export async function initialize({ root, identity, options, backendClients = [] }) {
  const selected = serverOptions(options);
  const id = identity.projectId + '_server';
  const member = path.join(root, id);
  const developmentOrigins = backendClients.flatMap(({ id, targetPlatforms }) => {
    if (id === 'tauri.adapter') return ['http://localhost:1420', 'http://127.0.0.1:1420'];
    if (id === 'nsh.adapter' && targetPlatforms.includes('web')) return ['http://127.0.0.1:8790'];
    return [];
  });
  await generateGoServer(member, id, selected, developmentOrigins);
  const source = await readFile(new URL('./harness-release.mjs', import.meta.url), 'utf8');
  await writeNew(path.join(member, releaseScript), source);
  await writeNew(path.join(member, 'README.md'), '# ' + identity.nameEn + ' Go Server\n\n' +
    '在此运行 `go run ./cmd/server`，默认监听 `127.0.0.1:8080`。使用 `go test ./...` 验证，' +
    '两个初始探针为 `GET /healthz` 和 `GET /api/v1/system/health-check`。\n\n' +
    '所选驱动见 [INFRASTRUCTURE.md](INFRASTRUCTURE.md)。选用外部驱动后先运行 `go mod tidy`，' +
    '再补齐相应配置。使用 `configs/config-dev.yaml`、`config-test.yaml`、`config-beta.yaml` 与 `config-release.yaml` 配置各阶段。' +
    '选择 `go-server.local-build` 后可通过 Harness 的 `build --local go-server.local-build` 构建并收集本机开发二进制。\n\n' +
    '用 `node scripts/harness-release.mjs --output <新文件>` 预览合并配置，' +
    '由 Harness 的 `build` 入口调用成员打包脚本，按发布阶段收集并归档 ZIP。目标示例 `darwin/arm64`。\n');
  return { member: id, options: selected };
}

export function check({ root }) {
  const member = locate(root);
  const text = readFileSync(path.join(member, 'go.mod'), 'utf8');
  if (!/^module\s+\S+/mu.test(text) || !text.includes('github.com/gin-gonic/gin')) throw new Error('需要有效的 Go/Gin 成员');
  const cwd = path.relative(root, member).split(path.sep).join('/') || '.';
  return { member: cwd, host: 'go',
    workspace: { technologies: ['Go', 'Gin'], development: [{ id: 'server', cwd, command: 'go', args: ['run', './cmd/server'] }] },
    unit: { cwd, command: 'go', args: ['test', '-json', './...'], reporter: 'go-json' },
    ...(memberFile(member, releaseScript, false) || memberFile(member, legacyPackage, false)
      ? {} : { ready: { version: false, package: false } }),
  };
}

export function version({ root, stage = 'release' }) {
  const cwd = locate(root);
  const { command, args } = releaseRunner(cwd, '--version', stage);
  const result = spawnSync(command === 'node' ? process.execPath : command, args, {
    cwd, encoding: 'utf8', timeout: 120_000, env: { ...process.env, BIFANG_STAGE: stage },
  });
  if (result.error || result.status !== 0) {
    throw new Error(result.error?.message ?? (result.stderr.trim() || '读取 Go 发布配置版本失败'));
  }
  return result.stdout.trim();
}

export function ship({ root, target, stage = 'release' }) {
  if (!targets.test(target)) throw new Error('Go 交付目标应为 darwin|linux|windows 与 amd64|arm64 的组合');
  const cwd = locate(root);
  const runner = releaseRunner(cwd, target, stage);
  const beta = stage === 'beta' && (runner.command === 'node' ||
    lstatSync(path.join(cwd, 'configs/config-beta.yaml'), { throwIfNoEntry: false })?.isFile());
  const artifact = 'server-' + (stage === 'test' || beta ? stage + '-' : '') + target.replace('/', '-') + '.zip';
  return { cwd, ...runner, artifact: path.join(cwd, 'dist', artifact) };
}

// Prefer the active profile's app.version override, then the shared configuration.
export function renderVersion({ root, stage, currentVersion, expectedVersion, editText }) {
  const member = locate(root);
  const profile = 'configs/config-' + stage + '.yaml';
  const override = memberFile(member, profile) ? profile : 'configs/config-prod.yaml';
  const app = /^app:[ \t]*(?:#[^\r\n]*)?\r?\n(?:[ \t]+[^\r\n]*(?:\r?\n|$)|\r?\n|#[^\r\n]*(?:\r?\n|$))*/mu;
  for (const name of [override, 'configs/config.yaml']) {
    if (!memberFile(member, name)) continue;
    const source = readFileSync(path.join(member, name), 'utf8');
    const section = app.exec(source)?.[0];
    if (!section) continue;
    const indent = /^([ ]+)\w[\w-]*:/mu.exec(section)?.[1];
    if (!indent) continue;
    const field = new RegExp('^(' + indent + 'version:[ \\t]*)(["\']?)([0-9.]+)\\2(?=[ \\t]*(?:#[^\\r\\n]*)?\\r?$)', 'mu');
    if (!field.test(section)) continue;
    if (field.exec(section)[3] !== currentVersion) break;
    const relative = path.relative(root, path.join(member, name));
    editText(relative, text => text.replace(app, table => table.replace(field,
      (_, prefix, quote) => prefix + quote + expectedVersion + quote)));
    return;
  }
  throw new Error('无法定位有效的 app.version，请在所选阶段的配置中更新版本到 ' + expectedVersion);
}
