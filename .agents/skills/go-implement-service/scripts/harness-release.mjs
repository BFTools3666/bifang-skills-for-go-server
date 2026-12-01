import fs from 'node:fs';
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { parseArgs } from 'node:util';
import { deflateRawSync } from 'node:zlib';

const targetPattern = /^(darwin|linux|windows)\/(amd64|arm64)$/u;
const usage = '用法：node scripts/harness-release.mjs <GOOS/GOARCH | --version | --output <新文件> [--local-base-url-output <新文件>]>';
const nativeConfig = './internal/harness/releaseconfig';

function runGo(args, env = process.env) {
  const result = spawnSync('go', args, { env, stdio: 'inherit' });
  if (result.error) throw result.error;
  if (result.status !== 0) throw new Error('Go ' + args[0] + ' 失败' + (result.signal ? '：' + result.signal : ''));
}

function releaseConfig(args, stage) {
  const env = { ...process.env, BIFANG_STAGE: stage };
  delete env.GOOS;
  delete env.GOARCH;
  runGo(['run', nativeConfig, ...args], env);
}

const crcTable = Uint32Array.from({ length: 256 }, (_, value) => {
  for (let bit = 0; bit < 8; bit++) value = (value >>> 1) ^ ((value & 1) ? 0xedb88320 : 0);
  return value;
});

function crc32(content) {
  let result = 0xffffffff;
  for (const byte of content) result = (result >>> 8) ^ crcTable[(result ^ byte) & 0xff];
  return (result ^ 0xffffffff) >>> 0;
}

function archive(output, sources) {
  // ZIP32 使用本地文件头、中央目录和结束记录，Unix 文件模式存于中央目录。
  const zip = fs.openSync(output, 'wx', 0o600);
  try {
    const directory = [];
    let offset = 0;
    for (const source of sources) {
      const info = fs.statSync(source);
      const name = Buffer.from(path.basename(source));
      const content = fs.readFileSync(source);
      const compressed = deflateRawSync(content);
      const year = Math.max(1980, Math.min(info.mtime.getUTCFullYear(), 2107));
      const date = (year - 1980) << 9 | (info.mtime.getUTCMonth() + 1) << 5 | info.mtime.getUTCDate();
      const time = info.mtime.getUTCHours() << 11 | info.mtime.getUTCMinutes() << 5 | (info.mtime.getUTCSeconds() >> 1);
      const attributes = Buffer.alloc(26);
      attributes.writeUInt16LE(20, 0);
      attributes.writeUInt16LE(0x0800, 2);
      attributes.writeUInt16LE(8, 4);
      attributes.writeUInt16LE(time, 6);
      attributes.writeUInt16LE(date, 8);
      attributes.writeUInt32LE(crc32(content), 10);
      attributes.writeUInt32LE(compressed.length, 14);
      attributes.writeUInt32LE(content.length, 18);
      attributes.writeUInt16LE(name.length, 22);

      const local = Buffer.alloc(30);
      local.writeUInt32LE(0x04034b50, 0);
      attributes.copy(local, 4);
      for (const bytes of [local, name, compressed]) fs.writeFileSync(zip, bytes);

      const central = Buffer.alloc(46);
      central.writeUInt32LE(0x02014b50, 0);
      central.writeUInt16LE(0x0314, 4);
      attributes.copy(central, 6);
      central.writeUInt32LE((info.mode << 16) >>> 0, 38);
      central.writeUInt32LE(offset, 42);
      directory.push(central, name);
      offset += local.length + name.length + compressed.length;
    }
    const index = Buffer.concat(directory);
    const end = Buffer.alloc(22);
    end.writeUInt32LE(0x06054b50, 0);
    end.writeUInt16LE(sources.length, 8);
    end.writeUInt16LE(sources.length, 10);
    end.writeUInt32LE(index.length, 12);
    end.writeUInt32LE(offset, 16);
    fs.writeFileSync(zip, index);
    fs.writeFileSync(zip, end);
  } finally {
    fs.closeSync(zip);
  }
}

function packageService(goos, goarch, stage) {
  fs.mkdirSync('dist', { recursive: true });
  const temporary = fs.mkdtempSync(path.join('dist', '.server-package-'));
  try {
    const config = path.join(temporary, 'config.yaml');
    releaseConfig(['--output', config, '--require-version'], stage);
    const binary = path.join(temporary, goos === 'windows' ? 'server.exe' : 'server');
    runGo(['build', '-o', binary, './cmd/server'], {
      ...process.env, BIFANG_STAGE: stage, GOOS: goos, GOARCH: goarch, CGO_ENABLED: '0',
    });
    const candidate = path.join(temporary, 'server.zip');
    archive(candidate, [binary, config]);
    const prefix = stage === 'release' ? 'server-' : 'server-' + stage + '-';
    const output = path.join('dist', prefix + goos + '-' + goarch + '.zip');
    fs.renameSync(candidate, output);
    process.stdout.write(output + '\n');
  } finally {
    fs.rmSync(temporary, { recursive: true, force: true });
  }
}

function main(args) {
  if (args.length === 1 && args[0] === '--help') return process.stdout.write(usage + '\n');
  const stage = process.env.BIFANG_STAGE || 'release';
  if (!['test', 'beta', 'release'].includes(stage)) throw new Error('发布的 BIFANG_STAGE 应为 test、beta 或 release');
  if (args.length === 1 && args[0] === '--version') return releaseConfig(args, stage);
  const target = args.length === 1 ? targetPattern.exec(args[0]) : null;
  if (target) return packageService(target[1], target[2], stage);
  if (args[0]?.startsWith('--')) {
    const { values } = parseArgs({
      args,
      options: { output: { type: 'string' }, 'local-base-url-output': { type: 'string' } },
    });
    if (values.output) return releaseConfig(args, stage);
  }
  throw new Error(usage);
}

try {
  main(process.argv.slice(2));
} catch (error) {
  process.stderr.write(error.message + '\n');
  process.exitCode = 1;
}
