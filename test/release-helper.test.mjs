import assert from 'node:assert/strict';
import { spawn, spawnSync } from 'node:child_process';
import { createHash, generateKeyPairSync } from 'node:crypto';
import { once } from 'node:events';
import fs from 'node:fs';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { setTimeout as delay } from 'node:timers/promises';
import { crc32, inflateRawSync } from 'node:zlib';
import { collectArtifacts, initialize, ship, verifyArtifacts } from '../.agents/skills/go-implement-service/scripts/workspace.mjs';

const releaseScript = 'scripts/harness-release.mjs';

async function fixture(t, backendClients, options = {}) {
  const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'bifang-go-release-'));
  t.after(() => fs.rmSync(scratch, { recursive: true, force: true }));
  const projectId = 'release_fixture';
  const root = path.join(scratch, projectId);
  fs.mkdirSync(root);
  const { member } = await initialize({ root, identity: { projectId, nameEn: 'Release Fixture' }, options, backendClients });
  return { scratch, root, cwd: path.join(root, member) };
}

test('initializes a Go service with development origins on the host checkout', async t => {
  const { cwd } = await fixture(t, [{ id: 'tauri.adapter', targetPlatforms: ['desktop'] }]);
  const config = fs.readFileSync(path.join(cwd, 'configs', 'config-dev.yaml'), 'utf8');
  assert.match(config, /^\s+- http:\/\/127\.0\.0\.1:5173$/mu);
  assert.match(config, /^\s+- http:\/\/localhost:1420$/mu);
  assert.match(config, /^\s+- http:\/\/127\.0\.0\.1:1420$/mu);
  assert.ok(fs.existsSync(path.join(cwd, 'internal', 'middleware', 'logger_test.go')));
});

test('generated modules keep a single MongoDB version and add only the selected push driver', async t => {
  const mongo = 'go.mongodb.org/mongo-driver/v2 v2.11.0';
  for (const [serverDatabase, serverPush, driver] of [
    ['mongo', 'grpc', 'google.golang.org/grpc v1.86.0'],
    ['sqlite', 'ws', 'github.com/coder/websocket v1.8.16'],
  ]) {
    const { cwd } = await fixture(t, [], { serverDatabase, serverPush });
    const lines = fs.readFileSync(path.join(cwd, 'go.mod'), 'utf8').split('\n').map(line => line.trim());
    assert.deepEqual(lines.filter(line => line.startsWith('go.mongodb.org/mongo-driver/')),
      [serverDatabase === 'mongo' ? mongo : mongo + ' // indirect']);
    assert.deepEqual(lines.filter(line => /^(?:google\.golang\.org\/grpc|github\.com\/coder\/websocket) /u.test(line)), [driver]);
  }
});

function fakeGo(scratch) {
  const bin = path.join(scratch, 'bin');
  fs.mkdirSync(bin);
  // Keep the real Node CLI, its Go subprocess contract and the archive implementation in the test.
  fs.writeFileSync(path.join(bin, 'go'), String.raw`#!/usr/bin/env node
const assert = require('node:assert/strict');
const fs = require('node:fs');
const [action, ...args] = process.argv.slice(2);
const { BIFANG_STAGE: stage, GOOS, GOARCH, CGO_ENABLED, FIXTURE_BUILD_FAILURE } = process.env;
const version = stage === 'beta' ? '2.5.6-beta.1' : '2.5.6';
if (action === 'run') {
  assert.equal(args[0], './internal/harness/releaseconfig');
  assert.equal(GOOS, undefined);
  assert.equal(GOARCH, undefined);
  if (args[1] === '--version') {
    process.stdout.write(version + '\n');
  } else {
    assert.equal(args[1], '--output');
    assert.equal(args[3], '--require-version');
    fs.writeFileSync(args[2], 'app:\n  env: ' + stage + '\n  version: ' + version + '\n');
    fs.chmodSync(args[2], 0o600);
  }
} else {
  assert.equal(action, 'build');
  assert.equal(args[0], '-o');
  assert.equal(args[2], './cmd/server');
  assert.equal(CGO_ENABLED, '0');
  fs.writeFileSync(args[1], 'fixture binary ' + GOOS + '/' + GOARCH + '\n');
  fs.chmodSync(args[1], 0o755);
  if (FIXTURE_BUILD_FAILURE === '1') process.exitCode = 17;
}
`, { mode: 0o755 });
  return [bin, path.dirname(process.execPath), process.env.PATH].filter(Boolean).join(path.delimiter);
}

function entries(zip, decode = true) {
  const end = zip.length - 22;
  assert.equal(zip.readUInt32LE(end), 0x06054b50);
  const count = zip.readUInt16LE(end + 10);
  let central = zip.readUInt32LE(end + 16);
  assert.equal(central + zip.readUInt32LE(end + 12), end);
  const result = new Map();
  for (let index = 0; index < count; index++) {
    assert.equal(zip.readUInt32LE(central), 0x02014b50);
    assert.equal(zip.readUInt16LE(central + 4) >>> 8, 3, 'Unix permissions are recorded');
    assert.equal(zip.readUInt16LE(central + 10), 8, 'entry uses Deflate');
    const crc = zip.readUInt32LE(central + 16);
    const compressedSize = zip.readUInt32LE(central + 20);
    const nameLength = zip.readUInt16LE(central + 28);
    const name = zip.toString('utf8', central + 46, central + 46 + nameLength);
    const mode = (zip.readUInt32LE(central + 38) >>> 16) & 0o777;
    const local = zip.readUInt32LE(central + 42);
    assert.equal(zip.readUInt32LE(local), 0x04034b50);
    if ((zip.readUInt16LE(local + 6) & 8) === 0) {
      assert.equal(zip.readUInt32LE(local + 14), crc);
      assert.equal(zip.readUInt32LE(local + 18), compressedSize);
    }
    assert.equal(zip.readUInt16LE(local + 26), nameLength);
    assert.equal(zip.toString('utf8', local + 30, local + 30 + nameLength), name);
    const data = local + 30 + nameLength + zip.readUInt16LE(local + 28);
    const content = inflateRawSync(zip.subarray(data, data + compressedSize));
    assert.equal(content.length, zip.readUInt32LE(central + 24));
    assert.equal(crc32(content), crc);
    result.set(name, { content: decode ? content.toString('utf8') : content, mode, crc });
    central += 46 + nameLength + zip.readUInt16LE(central + 30) + zip.readUInt16LE(central + 32);
  }
  assert.equal(central, end);
  return result;
}

test('generated Node release helper publishes distinct test, beta and release ZIPs only after Go succeeds', {
  skip: process.platform === 'win32' && 'fixture uses a POSIX executable on PATH',
}, async t => {
  const { scratch, root, cwd } = await fixture(t);
  const fixturePath = fakeGo(scratch);
  const run = (args, stage = '', failure = '') => spawnSync(process.execPath, args, {
    cwd, encoding: 'utf8', timeout: 20_000,
    env: { ...process.env, PATH: fixturePath, BIFANG_STAGE: stage, GOOS: 'windows', GOARCH: 'arm64', FIXTURE_BUILD_FAILURE: failure },
  });
  const success = (args, stage) => {
    const result = run(args, stage);
    assert.equal(result.status, 0, result.stderr || result.error?.message);
    return result.stdout.trim();
  };
  assert.equal(success([releaseScript, '--version']), '2.5.6');
  assert.equal(success([releaseScript, '--version'], 'beta'), '2.5.6-beta.1');

  const targets = [
    { target: 'linux/amd64', stage: 'test', file: 'server-test-linux-amd64.zip', binary: 'server',
      version: '2.5.6', binaryCrc: 0xf89198d0, configCrc: 0xe02a7baa },
    { target: 'linux/amd64', stage: 'release', file: 'server-linux-amd64.zip', binary: 'server',
      version: '2.5.6', binaryCrc: 0xf89198d0, configCrc: 0xe15c03b1 },
    { target: 'windows/arm64', stage: 'beta', file: 'server-beta-windows-arm64.zip', binary: 'server.exe',
      version: '2.5.6-beta.1', binaryCrc: 0xa4002a7b, configCrc: 0xcccb53af },
  ];
  for (const { target, stage, file, binary, version, binaryCrc, configCrc } of targets) {
    const artifact = path.join(cwd, 'dist', file);
    assert.deepEqual(ship({ root, target, stage }), { cwd, artifact, command: 'node', args: [releaseScript, target] });
    assert.equal(success([releaseScript, target], stage), path.join('dist', file));
    const published = fs.readFileSync(artifact);
    assert.deepEqual(entries(published), new Map([
      [binary, { content: 'fixture binary ' + target + '\n', mode: 0o755, crc: binaryCrc }],
      ['config.yaml', { content: 'app:\n  env: ' + stage + '\n  version: ' + version + '\n',
        mode: 0o600, crc: configCrc }],
    ]));
    const failed = run([releaseScript, target], stage, '1');
    assert.equal(failed.status, 1, failed.stderr || failed.error?.message);
    assert.match(failed.stderr, /Go build 失败/u);
    assert.deepEqual(fs.readFileSync(artifact), published);
  }
  const unpublished = run([releaseScript, 'linux/arm64'], 'release', '1');
  assert.equal(unpublished.status, 1, unpublished.stderr || unpublished.error?.message);
  assert.deepEqual(fs.readdirSync(path.join(cwd, 'dist')).sort(), targets.map(item => item.file).sort());
});

test('validates the stage configuration and public verification material of a Go ZIP and starts its native binary', {
  timeout: 180_000,
}, async t => {
  const go = spawnSync('go', ['env', '-json', 'GOHOSTOS', 'GOHOSTARCH'], { encoding: 'utf8' });
  if (go.error?.code === 'ENOENT') return t.skip('Go toolchain unavailable');
  assert.equal(go.status, 0, go.stderr);
  const { GOHOSTOS: platform, GOHOSTARCH: arch } = JSON.parse(go.stdout);
  const target = platform + '/' + arch;
  if (!/^(darwin|linux|windows)\/(amd64|arm64)$/u.test(target)) return t.skip('host is not a Go package target');

  const { root, cwd, scratch } = await fixture(t);
  const identity = { source: 'commit', stage: 'release' };
  const publicPath = 'update-verification/xxissuer.pem';
  const { publicKey, privateKey } = generateKeyPairSync('ed25519');
  const publicBytes = Buffer.from(publicKey.export({ format: 'pem', type: 'spki' }));
  const publicPathOnDisk = path.join(cwd, publicPath);
  fs.mkdirSync(path.dirname(publicPathOnDisk));
  fs.writeFileSync(publicPathOnDisk, publicBytes);
  fs.writeFileSync(path.join(cwd, 'update-verification', 'test-private.pem'), privateKey.export({ format: 'pem', type: 'pkcs8' }));
  fs.writeFileSync(path.join(cwd, 'update-verification.json'), JSON.stringify({ publicKeys: [publicPath] }));
  const route = await ship({ root, target, stage: identity.stage, skillResource: (_, resource) => new URL(
    '../../bifang-skills-for-release/.agents/skills/bifang-release-workflow/' + resource, import.meta.url,
  ) });
  assert.equal(route.buildOutputEnv, 'BIFANG_BUILD_OUTPUT');
  assert.equal(route.collectsDeclaredArtifact, true);
  const env = { ...process.env, BIFANG_STAGE: identity.stage };
  const built = spawnSync(process.execPath, route.args, { cwd, env, encoding: 'utf8', timeout: 120_000 });
  assert.equal(built.status, 0, built.stderr || built.error?.message);
  const buildOutput = fs.mkdtempSync(path.join(scratch, 'build-output-'));
  const artifacts = collectArtifacts({ route, buildOutput });
  assert.equal(verifyArtifacts({ root, route: { ...route, publicVerification: undefined }, identity,
    artifacts: [route.artifact] }).archive.status, 'passed');
  assert.throws(() => verifyArtifacts({ root, route, identity, artifacts: [route.artifact] }), /缺少已声明的公开验证材料/u);
  const { archive, startup } = verifyArtifacts({ root, route, identity, artifacts });
  assert.equal(archive.status, 'passed');
  assert.equal(archive.target, target);
  assert.equal(archive.stageConfig, 'matched');
  assert.deepEqual(archive.publicVerification, [{ path: publicPath, size: publicBytes.length,
    sha256: createHash('sha256').update(publicBytes).digest('hex'),
    fingerprint: createHash('sha256').update(publicKey.export({ format: 'der', type: 'spki' })).digest('hex') }]);
  assert.equal(startup.status, 'not-run');
  assert.deepEqual(startup.args, ['-c', 'config.yaml', '-e', 'release']);
  assert.deepEqual(startup.environmentPrecedence, ['-e', 'BIFANG_STAGE', 'APP_ENV', 'config.yaml app.env', 'default']);

  const configPath = path.join(cwd, 'configs', 'config-release.yaml');
  const configured = fs.readFileSync(configPath, 'utf8');
  fs.writeFileSync(configPath, configured.replace('level: warn', 'level: error'));
  assert.throws(() => verifyArtifacts({ root, route, identity, artifacts }), /与所选阶段的合并配置不一致/u);
  fs.writeFileSync(configPath, configured);
  const badTarget = platform + '/' + (arch === 'amd64' ? 'arm64' : 'amd64');
  assert.throws(() => verifyArtifacts({ root, route: { ...route, target: badTarget }, identity, artifacts }), /二进制目标/u);

  const unpacked = path.join(scratch, 'unpacked');
  fs.mkdirSync(unpacked);
  const unpackedEntries = entries(fs.readFileSync(artifacts[0]), false);
  assert.deepEqual([...unpackedEntries.keys()], [startup.executable, 'config.yaml', publicPath]);
  assert.equal(unpackedEntries.get(startup.executable).mode, 0o755);
  assert.equal(unpackedEntries.get('config.yaml').mode, 0o600);
  for (const [name, file] of unpackedEntries) {
    const destination = path.join(unpacked, name);
    fs.mkdirSync(path.dirname(destination), { recursive: true });
    fs.writeFileSync(destination, file.content, { mode: file.mode });
  }
  assert.deepEqual(fs.readFileSync(path.join(unpacked, publicPath)), publicBytes);

  // ZIP names occur in the local header and central directory. Preserve their lengths for this alias fixture.
  const aliased = fs.readFileSync(artifacts[0]);
  const originalName = Buffer.from(publicPath);
  const aliasedName = Buffer.from('./update-verification/issuer.pem');
  assert.equal(aliasedName.length, originalName.length);
  let replaced = 0;
  for (let offset = aliased.indexOf(originalName); offset !== -1; offset = aliased.indexOf(originalName, offset + originalName.length)) {
    aliasedName.copy(aliased, offset);
    replaced++;
  }
  assert.equal(replaced, 2);
  const aliasArtifact = path.join(scratch, 'aliased.zip');
  fs.writeFileSync(aliasArtifact, aliased);
  const aliasOutput = fs.mkdtempSync(path.join(scratch, 'build-output-'));
  assert.throws(() => collectArtifacts({ route: { ...route, artifact: aliasArtifact }, buildOutput: aliasOutput }), /原始 ZIP 已占用公开验证材料目录/u);
  assert.throws(() => verifyArtifacts({ root, route, identity, artifacts: [aliasArtifact] }), /ZIP 含未声明的公开验证材料/u);

  fs.writeFileSync(publicPathOnDisk, Buffer.from('tampered source'));
  const tamperedOutput = fs.mkdtempSync(path.join(scratch, 'build-output-'));
  assert.throws(() => collectArtifacts({ route, buildOutput: tamperedOutput }), /与构建预览不匹配/u);
  const packagedConfig = fs.readFileSync(path.join(unpacked, startup.config));
  assert.equal(archive.configSha256, createHash('sha256').update(packagedConfig).digest('hex'));

  const listener = net.createServer().listen(0, '127.0.0.1');
  await once(listener, 'listening');
  const port = listener.address().port;
  await new Promise((resolve, reject) => listener.close(error => error ? reject(error) : resolve()));
  const runtime = Object.fromEntries(Object.entries(process.env).filter(([key]) => !key.startsWith('APP_')));
  let output = '';
  const server = spawn(path.join(unpacked, startup.executable), startup.args, {
    cwd: unpacked,
    env: { ...runtime, BIFANG_STAGE: 'test', APP_ENV: 'dev', APP_SERVER_HOST: '127.0.0.1',
      APP_SERVER_PORT: String(port), APP_JWT_SECRET: 'only-used-by-package-test', APP_DATABASE_DSN: 'data/test.db' },
  });
  const closed = once(server, 'close');
  server.stderr.on('data', bytes => { output += bytes; });
  try {
    const baseUrl = 'http://127.0.0.1:' + port;
    let payload;
    for (let retry = 0; retry < 60 && server.exitCode === null; retry++) {
      const response = await fetch(baseUrl + '/api/v1/system/health-check', {
        signal: AbortSignal.timeout(200),
      }).catch(() => undefined);
      if (response?.ok) {
        payload = await response.json();
        break;
      }
      await delay(100);
    }
    assert.ok(payload?.available, output);
    assert.equal(payload.env, 'release');
    assert.equal(payload.version, '0.1.0');
    assert.equal(await (await fetch(baseUrl + '/healthz', { signal: AbortSignal.timeout(1_000) })).text(), 'ok');
  } finally {
    server.kill('SIGTERM');
    await closed;
  }
});
