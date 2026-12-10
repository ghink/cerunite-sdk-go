import fs from 'node:fs';
import { backendFile } from './backend.mjs';
import { goName } from './names.mjs';

/** 读取公共故障代码及其类型以及 HTTP 状态 */
export function errorCodes(root) {
  const file = backendFile(root, 'contracts/error-codes.json');
  if (!file) return null;
  const entries = JSON.parse(fs.readFileSync(file, 'utf8'));
  const valid = Array.isArray(entries) && entries.length > 0 && entries.every(entry =>
    /^[a-z][a-z0-9_]{0,63}$/.test(entry.code) && /^[a-z_]+$/.test(entry.kind) && Number.isInteger(entry.status));
  if (!valid) throw new Error('Unsupported backend error codes: ' + file);
  return entries;
}

/** 为每个公共失败代码渲染一个常量，并查找其类型及 HTTP 状态 */
export function errorCodeSource(entries) {
  let content = '// ErrorCode 标识后端公开的一种错误\ntype ErrorCode string\n\n';
  content += '// ErrorCodeDetail 记录公开错误的类别和 HTTP 状态码\ntype ErrorCodeDetail struct {\n';
  content += '// Kind 表示与传输协议无关的错误类别\nKind string\n// Status 表示该错误对应的 HTTP 状态码\nStatus int\n}\n\n';
  content += 'const (\n';
  for (const entry of entries) {
    const name = 'Code' + goName(entry.code);
    content += `// ${name} 标识 ${entry.code} 错误\n${name} ErrorCode = ${JSON.stringify(entry.code)}\n`;
  }
  content += ')\n\n// errorCodeDetails 列出每个公开错误的类别和 HTTP 状态码\nvar errorCodeDetails = map[ErrorCode]ErrorCodeDetail{\n';
  for (const entry of entries) content += `Code${goName(entry.code)}: {Kind: ${JSON.stringify(entry.kind)}, Status: ${entry.status}},\n`;
  return content + '}\n';
}
