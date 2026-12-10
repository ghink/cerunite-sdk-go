const initialisms = new Set([
  'id', 'uid', 'url', 'uri', 'api', 'sms', 'csrf', 'mfa', 'totp', 'ip', 'ttl', 'json', 'sdk',
  'oidc', 'pkce', 'ok', 'kid', 'jwks', 'jwt', 'dau', 'wau', 'mau',
]);

/** 将标识符片段的首字母大写，并将首字母缩略词及其复数形式写成大写 */
function segmentName(segment) {
  const lower = segment.toLowerCase();
  if (initialisms.has(lower)) return lower.toUpperCase();
  if (lower.endsWith('s') && initialisms.has(lower.slice(0, -1))) return lower.slice(0, -1).toUpperCase() + 's';
  return segment[0].toUpperCase() + segment.slice(1);
}

/** 将协议名称转换为可导出的 Go 语言标识符 */
export function goName(name) {
  return name.replace(/([a-z0-9])([A-Z])/g, '$1_$2').split('_').filter(Boolean).map(segmentName).join('');
}

/** 在功能描述前加上其 Go 声明名称 */
export function comment(name, text) {
  return `// ${name} ${text}\n`;
}

/** 打印类型名称以替代其值的渲染格式化方法 */
export function formattingSource(name, parameters = '') {
  const receiver = name + parameters.replace(/ any/g, '');
  let content = '// String 返回省略字段值的类型描述\n';
  content += `func (value ${receiver}) String() string { return "api.${name}" }\n\n`;
  content += '// GoString 返回省略字段值的 Go 格式表示\n';
  return content + `func (value ${receiver}) GoString() string { return value.String() }\n\n`;
}
