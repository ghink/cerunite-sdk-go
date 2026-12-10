import { contract, properties } from './contracts.mjs';
import { selectedProperty, structural } from './types.mjs';

/** 遵循解析后的属性类型 */
function visitProperties(context, node, found) {
  for (const item of properties(context, node)) visit(context, item.type, found);
}

/** 记录一个共享模型并遵循它所引用的类型 */
function visitModel(context, name, found) {
  const { ts, declarations } = context;
  const target = declarations.get(name);
  if (!target || found.has(name)) return;
  found.add(name);
  if (ts.isInterfaceDeclaration(target)) visitProperties(context, target, found);
  else if (ts.isTypeAliasDeclaration(target)) visit(context, target.type, found);
}

/** 跟踪一个类型节点到它引用的共享模型 */
function visit(context, node, found) {
  const { ts } = context;
  if (ts.isUnionTypeNode(node)) return node.types.forEach(member => visit(context, member, found));
  if (ts.isArrayTypeNode(node)) return visit(context, node.elementType, found);
  if (ts.isParenthesizedTypeNode(node)) return visit(context, node.type, found);
  if (ts.isIndexedAccessTypeNode(node)) return visit(context, selectedProperty(context, node).type, found);
  if (ts.isIntersectionTypeNode(node)) node.types.filter(ts.isTypeReferenceNode).forEach(member => visit(context, member, found));
  if (structural(context, node)) return visitProperties(context, node, found);

  if (!ts.isTypeReferenceNode(node)) return undefined;
  node.typeArguments?.forEach(argument => visit(context, argument, found));
  return visitModel(context, node.typeName.getText(), found);
}

/** 收集请求携带载荷的共享模型 */
export function requestModels(context) {
  const found = new Set();
  for (const body of contract(context, 'ApiBodies')) visit(context, body.type, found);
  return found;
}
