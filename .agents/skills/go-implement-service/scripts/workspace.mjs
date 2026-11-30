import { spawnSync } from 'node:child_process';
import { lstatSync, readFileSync } from 'node:fs';
import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { generateGoServer } from './scaffold/generate.mjs';
import { serverOptions } from './scaffold/options.mjs';
import { writeNew } from './scaffold/files.mjs';

const targets = /^(?:darwin|linux|windows)\/(?:amd64|arm64)$/u;
const markers = ['go.mod', 'cmd/server/main.go', 'configs/config.yaml', 'internal/api/router.go'];

function locate(root, release = false) {
  const nested = path.join(root, path.basename(root) + '_server');
  const state = lstatSync(nested, { throwIfNoEntry: false });
  if (state && !state.isDirectory()) throw new Error('Server 成员应为普通目录');
  const member = state ? nested : root;
  for (const marker of release ? [...markers, 'cmd/harness-package/main.go'] : markers) {
    let current = member;
    const parts = marker.split('/');
    for (const [index, part] of parts.entries()) {
      current = path.join(current, part);
      const entry = lstatSync(current, { throwIfNoEntry: false });
      if (!(index === parts.length - 1 ? entry?.isFile() : entry?.isDirectory())) throw new Error('Go 成员缺少普通文件：' + marker);
    }
  }
  return member;
}

export async function initialize({ root, identity, options }) {
  const selected = serverOptions(options);
  const id = identity.projectId + '_server';
  const member = path.join(root, id);
  await generateGoServer(member, id, selected);
  const source = await readFile(new URL('./package.go.txt', import.meta.url), 'utf8');
  await writeNew(path.join(member, 'cmd/harness-package/main.go'), source.replaceAll('project_id', id));
  await writeNew(path.join(member, 'README.md'), '# ' + identity.nameEn + ' Go Server\n\n' +
    '在此运行 `go run ./cmd/server`，默认监听 `127.0.0.1:8080`。使用 `go test ./...` 验证，' +
    '两个初始探针为 `GET /healthz` 和 `GET /api/v1/system/health-check`。\n\n' +
    '所选驱动见 [INFRASTRUCTURE.md](INFRASTRUCTURE.md)。选用外部驱动后先运行 `go mod tidy`，' +
    '再补齐相应配置。使用 `configs/config-dev.yaml`、`config-test.yaml`、`config-beta.yaml` 与 `config-release.yaml` 配置各阶段。' +
    '发布包由 `go run ./cmd/harness-package <目标>` 生成，跟随 `BIFANG_STAGE`。目标示例 `darwin/arm64`。\n');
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
  };
}

export function version({ root, stage = 'release' }) {
  const cwd = locate(root, true);
  const result = spawnSync('go', ['run', './cmd/harness-package', '--version'], {
    cwd, encoding: 'utf8', timeout: 120_000, env: { ...process.env, BIFANG_STAGE: stage },
  });
  if (result.error || result.status !== 0) {
    throw new Error(result.error?.message ?? (result.stderr.trim() || '读取 Go 发布配置版本失败'));
  }
  return result.stdout.trim();
}

export function ship({ root, target, stage = 'release' }) {
  if (!targets.test(target)) throw new Error('Go 交付目标应为 darwin|linux|windows 与 amd64|arm64 的组合');
  const cwd = locate(root, true);
  const beta = stage === 'beta' && lstatSync(path.join(cwd, 'configs/config-beta.yaml'), { throwIfNoEntry: false })?.isFile();
  const artifact = 'server-' + (beta ? 'beta-' : '') + target.replace('/', '-') + '.zip';
  return { cwd, command: 'go', args: ['run', './cmd/harness-package', target], artifact: path.join(cwd, 'dist', artifact) };
}
