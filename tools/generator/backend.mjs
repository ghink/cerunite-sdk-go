import fs from 'node:fs';
import path from 'node:path';

/** 指定需要与后端进行强制比较的选项 */
const required = '--backend';

/** 查找由 CERUNITE_CORE_ROOT 指定的后端文件，或者在 SDK 旁边找到该文件，如果两者都没有，则不进行查找 */
export function backendFile(root, relative) {
  const selected = process.env.CERUNITE_CORE_ROOT;
  const file = path.resolve(root, selected ?? '../cerunite-core', relative);
  if (fs.existsSync(file)) return file;
  if (selected || process.argv.includes(required)) throw new Error('Missing backend source: ' + file);
  return null;
}
