import { contract } from './contracts.mjs';
import { comment, goName } from './names.mjs';

/** 渲染目录共享的操作、载荷和定义类型 */
function catalogueTypes() {
  let content = '// Operation 标识已注册的 JSON API 操作\ntype Operation string\n\n';
  content += '// Payload 表示操作传递请求正文或结果的方式\ntype Payload string\n\n';
  content += 'const (\n// PayloadNone 表示操作没有请求正文\nPayloadNone Payload = "none"\n';
  content += '// PayloadJSON 表示 JSON 请求正文或按统一格式封装的 JSON 结果\nPayloadJSON Payload = "json"\n';
  content += '// PayloadBinary 表示直接上传或下载二进制数据\nPayloadBinary Payload = "binary"\n)\n\n';
  content += '// Definition 定义操作的 HTTP 方法、路径模板和载荷类型\ntype Definition struct {\n';
  content += '// Method 指定注册的 HTTP 请求方法\nMethod string\n';
  content += '// Path 保存注册的参数化路径模板\nPath string\n';
  content += '// Request 指定请求正文的传递方式\nRequest Payload\n';
  return content + '// Response 指定响应结果的传递方式\nResponse Payload\n}\n\n';
}

/** 将载荷命名为一种契约类型，或者没有这种类型 */
function payload(context, item) {
  const { ts } = context;
  if (!item) return 'PayloadNone';
  return ts.isTypeReferenceNode(item.type) && item.type.typeName.getText() === 'Blob' ? 'PayloadBinary' : 'PayloadJSON';
}

/** 渲染一个目录条目，包括其方法、路径和载荷类型 */
function definitionSource(context, name, definition, responses, bodies) {
  const response = responses.find(item => item.name === name);
  if (!response) throw new Error('Missing API response: ' + name);
  const kinds = `Request: ${payload(context, bodies.find(item => item.name === name))}, Response: ${payload(context, response)}`;
  const route = `Method: ${JSON.stringify(definition.method)}, Path: ${JSON.stringify(definition.path)}`;
  return `${JSON.stringify(name)}: {\n${route},\n${kinds},\n},\n`;
}

/** 展示已注册的操作标识符和路径目录 */
export function catalogueSource(context) {
  const responses = contract(context, 'ApiResponses'), bodies = contract(context, 'ApiBodies');
  let content = catalogueTypes();
  for (const [name] of context.operations) {
    content += comment('Op' + goName(name), `标识 ${name} 操作`);
    content += `const Op${goName(name)} Operation = ${JSON.stringify(name)}\n\n`;
  }

  content += 'var catalogue = map[Operation]Definition{\n';
  for (const [name, definition] of context.operations) content += definitionSource(context, name, definition, responses, bodies);
  content += '}\n\n// issuedFields 列出每种凭据签发响应的必填字段\n';
  content += 'var issuedFields = map[Operation]map[string]string{\n';
  for (const [name, fields] of context.issuedFields) {
    content += JSON.stringify(name) + ': ' + JSON.stringify(fields) + ',\n';
  }
  content += '}\n\n// Lookup 返回已注册的操作定义\n';
  return content + 'func Lookup(operation Operation) (Definition, bool) {\ndefinition, ok := catalogue[operation]\nreturn definition, ok\n}\n';
}
