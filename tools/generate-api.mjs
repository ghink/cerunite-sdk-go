import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { bindingsSource } from './generator/bindings.mjs';
import { loadContracts } from './generator/contracts.mjs';
import { errorCodes, errorCodeSource } from './generator/errorcodes.mjs';
import { managementRoutes, routeSource } from './generator/management.mjs';
import { modelSource } from './generator/models.mjs';
import { catalogueSource } from './generator/operations.mjs';
import { goFile, publish } from './generator/output.mjs';
import { requestModels } from './generator/reachability.mjs';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const context = loadContracts(path.resolve(root, process.env.CERUNITE_TS_SDK ?? '../cerunite-sdk-ts'));
context.requestModels = requestModels(context);
const files = new Map([
  ['api/models.go', goFile('api', '以下定义与 TypeScript SDK 的 JSON 模型保持一致', modelSource(context))],
  ['api/operations.go', goFile('api', '以下操作与 TypeScript SDK 注册的 API 操作保持一致', catalogueSource(context))],
  ['api/bindings.go', goFile('api', '以下绑定与 TypeScript SDK 的操作契约保持一致', bindingsSource(context))],
]);
const routes = managementRoutes(root);
if (routes) files.set('management/routes.go', goFile('management', '以下路由对应后端注册的管理操作', routeSource(routes)));
const codes = errorCodes(root);
if (codes) files.set('api/error_codes.go', goFile('api', '以下错误码对应后端公开的错误', errorCodeSource(codes)));
publish(root, files, process.argv.includes('--check'));
process.stdout.write(`Checked ${context.operations.length} API operations and ${context.declarations.size} models\n`);
process.stdout.write(routes ? `Checked ${routes.length} management routes\n` : 'Skipped management routes without backend source\n');
process.stdout.write(codes ? `Checked ${codes.length} error codes\n` : 'Skipped error codes without backend source\n');
