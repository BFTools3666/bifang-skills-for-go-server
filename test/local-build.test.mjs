import assert from 'node:assert/strict';
import { execFileSync, spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import test from 'node:test';
import { build, collectArtifacts } from '../.agents/skills/go-build-local/scripts/build.mjs';

const hook = new URL('../.agents/skills/go-build-local/scripts/build.mjs', import.meta.url).href;

function fixture(t) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'bifang-go-dev-'));
  t.after(() => fs.rmSync(root, { force: true, recursive: true }));
  const member = path.join(root, path.basename(root) + '_server');
  const output = path.join(root, 'build output');
  fs.mkdirSync(output);
  for (const [file, content] of [
    ['go.mod', 'module example.test/local\n\ngo 1.20\n'],
    ['cmd/server/main.go', 'package main\nimport ("fmt"; "runtime")\nfunc main() { fmt.Println(runtime.GOOS + "/" + runtime.GOARCH) }\n'],
    ['configs/config.yaml', 'app: {}\n'], ['internal/api/router.go', 'package api\n'],
  ]) {
    fs.mkdirSync(path.join(member, path.dirname(file)), { recursive: true });
    fs.writeFileSync(path.join(member, file), content);
  }
  return { root, member, output };
}

test('runs the local build route with Go and collects the native executable for flat and nested members', t => {
  const { root, member, output } = fixture(t);
  const host = spawnSync('go', ['env', '-json', 'GOHOSTOS', 'GOHOSTARCH', 'GOOS', 'GOARCH'], { cwd: member, encoding: 'utf8' });
  if (host.error?.code === 'ENOENT') return t.skip('Go toolchain unavailable');
  assert.equal(host.status, 0, host.stderr);
  const { GOOS, GOARCH, GOHOSTOS, GOHOSTARCH } = JSON.parse(host.stdout);
  const target = GOHOSTOS + '/' + GOHOSTARCH;
  if (GOHOSTOS !== GOOS || GOHOSTARCH !== GOARCH) {
    assert.throws(() => build({ root }), /当前 GOOS\/GOARCH/u);
    return;
  }
  const route = build({ root });
  assert.equal(route.cwd, member);
  assert.deepEqual(build({ root: member }), route);
  assert.equal(route.target, target);
  const args = route.args.map(value => value === '{buildOutput}' ? output : value);
  execFileSync(route.command, args, { cwd: member, env: { ...process.env, [route.buildOutputEnv]: output } });
  const [binary] = collectArtifacts({ route, buildOutput: output });
  assert.equal(path.basename(binary), GOOS === 'windows' ? 'server.exe' : 'server');
  assert.equal(execFileSync(binary, { encoding: 'utf8' }).trim(), target);

  const cross = spawnSync(process.execPath, ['--input-type=module', '-e',
    'import { build } from ' + JSON.stringify(hook) + '; build({ root: process.argv[1] });', root], {
    cwd: member, encoding: 'utf8', env: { ...process.env, GOOS: GOHOSTOS === 'linux' ? 'windows' : 'linux', GOARCH: GOHOSTARCH },
  });
  assert.notEqual(cross.status, 0);
  assert.match(cross.stderr, /当前 GOOS\/GOARCH/u);
});

test('accepts only the single nonempty server binary in the output supplied by Harness', t => {
  const { output } = fixture(t);
  const route = { target: 'windows/arm64' };
  const collect = () => collectArtifacts({ route, buildOutput: output });
  assert.throws(collect, /非空二进制/u);
  const executable = path.join(output, 'server.exe');
  fs.writeFileSync(executable, '');
  assert.throws(collect, /非空二进制/u);
  fs.writeFileSync(executable, 'fixture');
  assert.deepEqual(collect(), [executable]);
  fs.writeFileSync(path.join(output, 'older.exe'), 'old');
  assert.throws(collect, /非空二进制/u);
});
