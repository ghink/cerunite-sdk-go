import { comment, formattingSource, goName } from './names.mjs';
import { convert, fieldScope, optionalType, requiredCollection, shape, signature, structural } from './types.mjs';

/** 命名一个就地结构，重用之前相同结构的声明 */
function declareInline(context, node, scope) {
  if (!scope) throw new Error('Unnamed API structure: ' + node.getText());
  const key = context.registry && signature(context, node);
  if (key && context.registry.has(key)) return context.registry.get(key);
  structSource(context, scope.name, '描述 ' + scope.subject, node);
  context.registry?.set(key, scope.name);
  return scope.name;
}

/** 将 TypeScript 类型转换为 Go 语言，并直接声明其所描述的结构 */
export function goType(context, node, scope) {
  return convert(context, node, scope, declareInline);
}

/** 渲染一个已记录的字段，包含其原始的 JSON 协议名称，并报告其 Go 类型 */
function fieldSource(context, owner, item) {
  const name = goName(item.name);
  let type = goType(context, item.type, fieldScope(owner, item.name));
  if (item.optional) type = optionalType(type);
  const source = comment(name, item.description) + `${name} ${type} \`json:"${item.name}${item.optional ? ',omitempty' : ''}"\``;
  return { source, name, type, collection: requiredCollection(context, item) };
}

/** 保留一个已导出的名称，并拒绝对该名称的第二次声明 */
export function reserve(context, name) {
  if (context.names.has(name)) throw new Error('Duplicate API declaration: ' + name);
  context.names.add(name);
}

/** 渲染一个编码器，将缺失的必需集合表示为空集合 */
function encoderSource(name, fields) {
  const collections = fields.filter(field => field.collection);
  if (!collections.length) return '';
  let content = '// MarshalJSON 将未设置的必填集合编码为空集合\n';
  content += `func (value ${name}) MarshalJSON() ([]byte, error) {\ntype plain ${name}\nencoded := plain(value)\n\n`;
  for (const field of collections) content += `if encoded.${field.name} == nil {\nencoded.${field.name} = ${field.type}{}\n}\n\n`;
  return content + 'return json.Marshal(encoded)\n}\n\n';
}

/** 在字段中声明一个命名的结构体 */
export function structSource(context, name, text, node, parameters = '') {
  if (!context.declarations.has(name)) reserve(context, name);
  const slot = context.output.push('') - 1;
  const outer = context.request;
  context.request = outer || context.declarations.has(name) && context.requestModels.has(name);
  const { embedded, fields } = shape(context, node);
  const rendered = fields.map(item => fieldSource(context, name, item));
  const members = [...embedded, ...rendered.map(field => field.source)];
  const encoder = context.request ? encoderSource(name, rendered) : '';
  context.request = outer;
  context.output[slot] = comment(name, text) + `type ${name}${parameters} struct {\n${members.join('\n')}\n}\n\n`
    + formattingSource(name, parameters) + encoder;
}

/** 声明一个操作类型，当之前的操作声明了相同结构时，对其进行别名引用 */
export function operationType(context, name, text, node, subject) {
  if (structural(context, node)) {
    const key = signature(context, node);
    const existing = context.registry.get(key);
    if (!existing) {
      structSource(context, name, text, node);
      context.registry.set(key, name);
      return;
    }
    reserve(context, name);
    context.output.push(comment(name, text) + `type ${name} = ${existing}\n\n`);
    return;
  }

  reserve(context, name);
  const slot = context.output.push('') - 1;
  context.output[slot] = comment(name, text) + `type ${name} = ${goType(context, node, { name, subject })}\n\n`;
}

/** 收集在提供的应用程序运行期间渲染的声明 */
export function collect(context, registry, work) {
  const previous = { output: context.output, registry: context.registry };
  Object.assign(context, { output: [], registry });
  work();
  const content = context.output.join('');
  Object.assign(context, previous);
  return content;
}
