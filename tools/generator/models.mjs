import { description } from './contracts.mjs';
import { comment, formattingSource } from './names.mjs';
import { collect, goType, structSource } from './structures.mjs';
import { structural } from './types.mjs';

/** 渲染一个共享模型声明，其字段中嵌套了结构 */
function modelDeclaration(context, name, node) {
  const { ts } = context;
  const text = description(node);
  const parameters = node.typeParameters?.length
    ? '[' + node.typeParameters.map(parameter => parameter.name.text + ' any').join(', ') + ']' : '';
  if (ts.isInterfaceDeclaration(node) || structural(context, node.type)) {
    structSource(context, name, text, ts.isInterfaceDeclaration(node) ? node : node.type, parameters);
    return;
  }

  const slot = context.output.push('') - 1;
  const type = name === 'JSONValue' ? 'json.RawMessage' : goType(context, node.type, { name, subject: name + ' 的值' });
  const alias = type === 'json.RawMessage';
  context.output[slot] = comment(name, text) + `type ${name}${parameters} ${alias ? '= ' : ''}${type}\n\n`
    + (alias ? '' : formattingSource(name, parameters));
}

/** 从其 TypeScript 声明中渲染每个共享的 JSON 模型 */
export function modelSource(context) {
  const { ts, declarations } = context;
  return collect(context, null, () => {
    for (const [name, node] of declarations) {
      if (ts.isInterfaceDeclaration(node) || ts.isTypeAliasDeclaration(node)) modelDeclaration(context, name, node);
    }
  });
}
