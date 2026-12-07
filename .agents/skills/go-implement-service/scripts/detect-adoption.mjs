import path from 'node:path';

export function detect({ directory, goMod, files }) {
  if (typeof goMod !== 'string' || !/^\s*(?:require\s+)?github\.com\/gin-gonic\/gin\s+\S/mu.test(goMod)) {
    return null;
  }
  for (const file of ['cmd/server/main.go', 'configs/config.yaml', 'internal/api/router.go']) {
    files.mark(path.posix.join(directory, file));
  }
  files.readText(path.posix.join(directory, 'scripts/harness-release.mjs'));
  return { selection: ['go-server.adapter'], targets: ['server'] };
}
