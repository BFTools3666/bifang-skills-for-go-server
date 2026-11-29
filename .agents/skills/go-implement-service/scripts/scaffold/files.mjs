import { mkdir, writeFile } from 'node:fs/promises';
import path from 'node:path';

export async function writeNew(file, source) {
  await mkdir(path.dirname(file), { recursive: true });
  await writeFile(file, source, { flag: 'wx' });
}
