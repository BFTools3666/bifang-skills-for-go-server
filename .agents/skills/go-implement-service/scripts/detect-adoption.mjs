import path from 'node:path';

export function detect({ directory, goMod, files }) {
  if (typeof goMod !== 'string' || !/^\s*(?:require\s+)?github\.com\/gin-gonic\/gin\s+\S/mu.test(goMod)) {
    return null;
  }
  for (const file of ['cmd/server/main.go', 'configs/config.yaml', 'internal/api/router.go']) {
    files.mark(path.posix.join(directory, file));
  }
  for (const helper of ['scripts/harness-release.mjs', 'cmd/harness-package/main.go']) {
    files.readText(path.posix.join(directory, helper));
  }
  return { selection: ['go-server.adapter'], targets: ['server'] };
}
