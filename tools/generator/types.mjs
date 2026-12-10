import { properties } from './contracts.mjs';
import { goName } from './names.mjs';

/** 将可选值标记为指针，以明确保留空集合 */
export function optionalType(value) {
  return /^(\*|json.RawMessage)/.test(value) ? value : '*' + value;
}

/** 保留可空的集合，并将可空标量值标记为指针 */
function nullableType(value) {
  return /^(\*|\[\]|map\[|json.RawMessage)/.test(value) ? value : '*' + value;
}

/** 标识描述对象结构的类型节点 */
export function structural(context, node) {
  const { ts } = context;
  if (ts.isIntersectionTypeNode(node) || ts.isTypeLiteralNode(node)) return true;
  return ts.isTypeReferenceNode(node) && ['Pick', 'Omit', 'Partial'].includes(node.typeName.getText());
}

/** 标识一个 TypeScript 类型，该类型在 Go 中被表示为切片或映射 */
function collection(context, node) {
  const { ts, declarations } = context;
  if (ts.isParenthesizedTypeNode(node)) return collection(context, node.type);
  if (ts.isArrayTypeNode(node)) return true;
  if (ts.isIndexedAccessTypeNode(node)) return collection(context, selectedProperty(context, node).type);
  if (!ts.isTypeReferenceNode(node)) return false;
  const name = node.typeName.getText(), target = declarations.get(name);
  return name === 'Record' || !!target && ts.isTypeAliasDeclaration(target) && collection(context, target.type);
}

/** 标识一个必填字段，该字段的缺失值将编码为 null */
export function requiredCollection(context, item) {
  return !item.optional && collection(context, item.type);
}

/** 检查共享模型在发送请求时是否自行编码了所需的集合 */
function encodes(context, name) {
  const fields = properties(context, context.declarations.get(name));
  return context.requestModels.has(name) && fields.some(item => requiredCollection(context, item));
}

/** 标识一个对共享模型的引用，使得 Go 可以保持不变地嵌入该模型 */
function embeddable(context, node) {
  const { ts, declarations } = context;
  if (!ts.isTypeReferenceNode(node) || node.typeArguments?.length) return false;
  const name = node.typeName.getText(), target = declarations.get(name);
  if (!target || target.typeParameters?.length || encodes(context, name)) return false;
  return ts.isInterfaceDeclaration(target) || ts.isTypeAliasDeclaration(target) && structural(context, target.type);
}

/** 将结构分为它嵌入的共享模型以及它自己声明的字段 */
export function shape(context, node) {
  const { ts } = context;
  const flat = { embedded: [], fields: properties(context, node) };
  if (ts.isInterfaceDeclaration(node) || !ts.isIntersectionTypeNode(node)) return flat;
  const models = node.types.filter(member => embeddable(context, member));
  const literals = node.types.filter(member => !models.includes(member));
  if (!models.length || !literals.every(ts.isTypeLiteralNode)) return flat;

  // 嵌入要求每个协议名称必须来自且仅来自一个成员
  const fields = literals.flatMap(member => properties(context, member));
  const inherited = models.flatMap(member => properties(context, context.declarations.get(member.typeName.getText())));
  const names = [...fields, ...inherited].map(item => item.name);
  if (new Set(names).size !== names.length) return flat;
  return { embedded: models.map(member => member.typeName.getText()), fields };
}

/** 为集合中的一个条目派生命名范围 */
function entryScope(scope) {
  return scope && { name: scope.name + 'Item', subject: scope.subject + ' 中的一项' };
}

/** 为命名结构的字段派生命名范围 */
export function fieldScope(owner, field) {
  return { name: owner + goName(field), subject: `${owner} 的 ${field} 字段值` };
}

/** 转换可空类型和字符串字面量联合类型，保留它们在协议中的表示 */
function unionType(context, node, scope, inline) {
  const { ts } = context;
  const members = node.types.filter(member => member.kind !== ts.SyntaxKind.NullKeyword
    && !(ts.isLiteralTypeNode(member) && member.literal.kind === ts.SyntaxKind.NullKeyword));
  if (members.length === 1) return nullableType(convert(context, members[0], scope, inline));
  if (members.every(member => ts.isLiteralTypeNode(member) && ts.isStringLiteral(member.literal))) return 'string';
  return 'json.RawMessage';
}

/** 转换命名模型、通用集合和选定的属性集 */
function referenceType(context, node, scope, inline) {
  const name = node.typeName.getText();
  if (name === 'Blob') return '[]byte';
  if (name === 'Record') return 'map[string]' + convert(context, node.typeArguments[1], entryScope(scope), inline);
  if (structural(context, node)) return inline(context, node, scope);
  const parameters = node.typeArguments?.map(argument => convert(context, argument, entryScope(scope), inline));
  return name + (parameters?.length ? '[' + parameters.join(', ') + ']' : '');
}

/** 查找索引访问从共享模型中选择的性质 */
export function selectedProperty(context, node) {
  const target = context.declarations.get(node.objectType.typeName.text);
  return properties(context, target).find(item => item.name === node.indexType.literal.text);
}

/** 从共享模型中选定一个属性，并解析其类型 */
function indexedType(context, node, scope, inline) {
  return convert(context, selectedProperty(context, node).type, scope, inline);
}

/** 将支持的 TypeScript 类型进行转换，将就地结构委托给提供的策略 */
export function convert(context, node, scope, inline) {
  const { ts } = context;
  if (ts.isUnionTypeNode(node)) return unionType(context, node, scope, inline);
  if (ts.isIntersectionTypeNode(node) || ts.isTypeLiteralNode(node)) return inline(context, node, scope);
  if (ts.isArrayTypeNode(node)) return '[]' + convert(context, node.elementType, entryScope(scope), inline);
  if (ts.isParenthesizedTypeNode(node)) return convert(context, node.type, scope, inline);
  if (ts.isIndexedAccessTypeNode(node)) return indexedType(context, node, scope, inline);

  if (ts.isTypeReferenceNode(node)) return referenceType(context, node, scope, inline);
  if (node.kind === ts.SyntaxKind.StringKeyword) return 'string';
  if (node.kind === ts.SyntaxKind.BooleanKeyword) return 'bool';
  if (node.kind === ts.SyntaxKind.NumberKeyword) return 'int64';
  if (node.kind === ts.SyntaxKind.UnknownKeyword) return 'json.RawMessage';
  throw new Error('Unsupported API type: ' + node.getText());
}

/** 通过嵌入的模型、协议名称以及字段类型来描述一种就地结构 */
function anonymous(context, node) {
  const { embedded, fields } = shape(context, node);
  const members = fields.map(item => `${item.name}${item.optional ? '?' : ''}:${convert(context, item.type, null, anonymous)}`);
  return '{' + [...embedded.map(name => '&' + name), ...members].join(';') + '}';
}

/** 返回可互换的就地结构共有的结构身份 */
export function signature(context, node) {
  return anonymous(context, node);
}
