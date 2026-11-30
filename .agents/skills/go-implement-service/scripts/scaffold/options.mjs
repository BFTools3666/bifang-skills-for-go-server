import { readFileSync } from 'node:fs';

const { fields: definitions } = JSON.parse(readFileSync(new URL('../../references/creation-form.json', import.meta.url), 'utf8'));

export function serverOptions(input) {
  for (const key of Object.keys(input)) {
    if (!definitions.some(field => field.id === key)) throw new Error('未知 Go 服务选型：' + key);
  }
  return Object.fromEntries(definitions.map(field => {
    const value = Object.hasOwn(input, field.id) ? input[field.id] : field.default;
    if (!field.options.some(option => option.value === value)) {
      throw new Error(field.id + ' 请选择 ' + field.options.map(option => option.value).join('、'));
    }
    return [field.id, value];
  }));
}

export function formatServerOptions(options) {
  return definitions.map(field =>
    '- ' + field.label + '：' + field.options.find(option => option.value === options[field.id]).label).join('\n');
}
