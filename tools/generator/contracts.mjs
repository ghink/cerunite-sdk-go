import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';

/** 从 TypeScript SDK 源代码读取生成的 JSON 目录 */
function readCatalogue(source, filename) {
  const text = fs.readFileSync(path.join(source, filename), 'utf8');
  return Object.entries(JSON.parse(text.slice(text.indexOf('{'), text.indexOf('} as const') + 1)));
}

/** 加载描述 JSON API 的 TypeScript 模型、契约和操作 */
export function loadContracts(source) {
  const ts = createRequire(path.join(source, 'package.json'))('typescript');
  const modelPath = path.join(source, 'src/api-models.ts');
  const contractPath = path.join(source, 'src/api-contracts.ts');
  const program = ts.createProgram([modelPath, contractPath], { strict: true });
  const declarations = new Map(program.getSourceFile(modelPath).statements.filter(node => node.name).map(node => [node.name.text, node]));
  return {
    ts, declarations, checker: program.getTypeChecker(), contracts: program.getSourceFile(contractPath),
    operations: readCatalogue(source, 'src/api-operations.ts'), issuedFields: readCatalogue(source, 'src/internal/issued-fields.ts'),
    names: new Set(declarations.keys()), request: false,
  };
}

/** 读取声明的功能描述 */
export function description(node) {
  const text = node.jsDoc?.[0]?.comment?.toString();
  if (!text || /[.。]$/.test(text)) {
    throw new Error('Expected a functional API description for ' + (node.name?.getText() ?? 'the generated value'));
  }
  return text;
}

/** 解决继承的、选择的和省略的属性及其源描述 */
export function properties(context, node) {
  const { ts, checker } = context;
  const type = ts.isInterfaceDeclaration(node) ? checker.getTypeAtLocation(node) : checker.getTypeFromTypeNode(node);
  return checker.getPropertiesOfType(type).map(symbol => {
    const declaration = symbol.valueDeclaration ?? symbol.declarations?.[0];
    if (!declaration?.type) throw new Error('Unsupported API property: ' + symbol.name);
    return {
      name: symbol.name, type: declaration.type, optional: !!(symbol.flags & ts.SymbolFlags.Optional),
      description: description(declaration),
    };
  });
}

/** 读取一个导出的契约接口的属性 */
export function contract(context, name) {
  const node = context.contracts.statements.find(statement => statement.name?.text === name);
  if (!node) throw new Error('Missing API contract: ' + name);
  return properties(context, node);
}
