import { contract, properties } from './contracts.mjs';
import { comment, formattingSource, goName } from './names.mjs';
import { collect, goType, operationType, reserve } from './structures.mjs';

/** 渲染某个操作的类型化 URL 查询字段及其协议编码 */
function querySource(context, name, fields) {
  reserve(context, name);
  let types = '';
  let content = comment(name, '提供该操作的 URL 查询参数') + `type ${name} struct {\n`;
  let encoding = '';
  for (const item of fields) {
    const identifier = goName(item.name);
    const { type, declarations } = queryFieldType(context, name.slice(0, -'Query'.length) + identifier, item);
    types += declarations;
    content += comment(identifier, item.description) + `${identifier} ${item.optional ? '*' : ''}${type}\n`;
    encoding += queryFieldEncoding(item, identifier, declarations !== '');
  }
  content += '}\n\n' + formattingSource(name);
  content += '// Values 使用协议字段名对查询参数进行编码\n';
  return types + content + `func (query ${name}) Values() url.Values {\nvalues := url.Values{}\n${encoding}return values\n}\n\n`;
}

/** 将标量或字符串选项的原始协议值进行编码 */
function queryFieldEncoding(field, identifier, choice) {
  const property = `query.${identifier}`;
  const key = JSON.stringify(field.name);
  if (!choice) return `setQuery(values, ${key}, ${field.optional ? '' : '&'}${property})\n`;
  if (!field.optional) return `values.Set(${key}, string(${property}))\n`;
  return `if ${property} != nil {\nvalues.Set(${key}, string(*${property}))\n}\n`;
}

/** 将查询字段表示为标量或命名字符串选项 */
function queryFieldType(context, typeName, field) {
  const { ts } = context;
  const node = field.type;
  // 一个可选的 Go 字段已经代表了一个省略的 TypeScript 查询值
  const choices = ts.isUnionTypeNode(node)
    ? node.types.filter(choice => !field.optional || choice.kind !== ts.SyntaxKind.UndefinedKeyword)
    : [node];
  if (choices.length > 1 && choices.every(
    choice => ts.isLiteralTypeNode(choice) && ts.isStringLiteral(choice.literal),
  )) {
    reserve(context, typeName);
    let declarations = comment(typeName, field.description) + `type ${typeName} string\n\nconst (\n`;
    for (const choice of choices) {
      const value = choice.literal.text;
      const name = typeName + goName(value);
      declarations += comment(name, `选择 ${value} 选项`);
      declarations += `${name} ${typeName} = ${JSON.stringify(value)}\n`;
    }
    return { type: typeName, declarations: declarations + ')\n\n' + formattingSource(typeName) };
  }

  const type = goType(context, choices.length === 1 ? choices[0] : node, null);
  if (!['string', 'int64', 'bool'].includes(type)) throw new Error('Unsupported API query field: ' + field.name);
  return { type, declarations: '' };
}

/** 在格式化方法中，渲染操作输入字段而不显示其值 */
function inputSource(context, input, name, params, body, queryType) {
  reserve(context, input);
  let content = comment(input, `提供 ${name} 操作的参数`) + `type ${input} struct {\n`;
  if (queryType) content += '// Query 提供该操作的 URL 查询参数\n' + `Query ${queryType}\n`;
  for (const param of params) {
    content += comment(goName(param), `提供路径参数 ${param}`) + `${goName(param)} string\n`;
  }
  if (body) content += comment('Body', body.description) + `Body ${goName(name)}Body\n`;
  return content + '}\n\n' + formattingSource(input);
}

/** 将编码后的查询、路径和主体参数分别输出在单独的行上 */
function argumentSource(params, body, query) {
  let content = 'Arguments{\n';
  if (query) content += 'Query: input.Query.Values(),\n';
  content += 'Params: map[string]string{\n';
  for (const param of params) content += `${JSON.stringify(param)}: input.${goName(param)},\n`;
  content += '},\n';
  if (body) content += 'Body: input.Body,\n';
  return content + '}';
}

/** 通过已注册的目录条目呈现类型化的操作调用 */
function callSource(name, method, result, params, body, query) {
  let content = comment(method, `调用 ${name} 操作`);
  content += `func (c *Client) ${method}(\nctx context.Context, input ${method}Input,\n) (${result}, error) {\n`;
  return content + `return Call[${result}](ctx, c, Op${method}, ${argumentSource(params, body, query)})\n}\n\n`;
}

/** 渲染某个操作的反应、主体、输入和可调用绑定 */
function bindingSource(context, name, definition, responses, bodies, queries) {
  const method = goName(name), result = `${method}Response`;
  const response = responses.find(item => item.name === name);
  if (!response) throw new Error('Missing API response: ' + name);
  const body = bodies.find(item => item.name === name);
  const query = queries.find(item => item.name === name);
  const queryType = query && `${method}Query`;
  const params = [...definition.path.matchAll(/:([A-Za-z_]+)/g)].map(match => match[1]);

  // 响应和主体仅在自身方向内重复使用相同的结构
  let content = collect(context, context.responses, () => operationType(context, result, response.description, response.type, `${name} 的结果`));
  if (body) {
    context.request = true;
    content += collect(context, context.bodies, () => operationType(context, `${method}Body`, body.description, body.type, `${name} 的请求正文`));
    context.request = false;
  }
  if (query) content += querySource(context, queryType, properties(context, query.type));
  content += inputSource(context, `${method}Input`, name, params, body, queryType);
  return content + callSource(name, method, result, params, body, query);
}

/** 从浏览器契约中渲染所有已类型化的操作绑定 */
export function bindingsSource(context) {
  const responses = contract(context, 'ApiResponses'), bodies = contract(context, 'ApiBodies');
  const queries = contract(context, 'ApiQueries');
  Object.assign(context, { responses: new Map(), bodies: new Map() });
  let content = queryRulesSource(context, queries);
  for (const [name, definition] of context.operations) content += bindingSource(context, name, definition, responses, bodies, queries);
  return content;
}

/** 渲染每个已注册操作所需的接受且必填的查询键 */
function queryRulesSource(context, queries) {
  let content = '// operationQueryRules 记录各操作支持的 URL 筛选条件\n';
  content += 'var operationQueryRules = map[Operation]map[string]bool{\n';
  for (const query of queries) {
    if (!context.operations.some(([name]) => name === query.name)) throw new Error('Unknown API query operation: ' + query.name);
    const keys = properties(context, query.type).map(field => `${JSON.stringify(field.name)}: ${!field.optional},\n`);
    content += `Op${goName(query.name)}: {\n${keys.join('')}},\n`;
  }
  return content + '}\n\n';
}
