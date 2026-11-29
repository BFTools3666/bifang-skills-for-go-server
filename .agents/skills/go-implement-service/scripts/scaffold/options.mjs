import { readFileSync } from 'node:fs';

const definitions = JSON.parse(readFileSync(new URL('./options.json', import.meta.url), 'utf8'));

export function serverOptions(input) {
  for (const key of Object.keys(input)) {
    if (!Object.hasOwn(definitions, key)) throw new Error('未知 Go 服务选型：' + key);
  }
  return Object.fromEntries(Object.entries(definitions).map(([key, definition]) => {
    const value = Object.hasOwn(input, key) ? input[key] : definition.default;
    if (typeof value !== 'string' || !Object.hasOwn(definition.values, value)) {
      throw new Error(key + ' 请选择 ' + Object.keys(definition.values).join('、'));
    }
    return [key, value];
  }));
}

export function formatServerOptions(options) {
  return Object.entries(definitions).map(([key, definition]) =>
    '- ' + definition.title + '：' + definition.values[options[key]]).join('\n');
}
