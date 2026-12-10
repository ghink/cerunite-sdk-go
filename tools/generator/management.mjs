import fs from 'node:fs';
import { backendFile } from './backend.mjs';

const manifestPath = 'internal/handler/testdata/routes.json';
const prefix = '/management/v1';

/** 读取后端在管理 API 前缀下注册的资源操作 */
export function managementRoutes(root) {
  const file = backendFile(root, manifestPath);
  if (!file) return null;
  const routes = JSON.parse(fs.readFileSync(file, 'utf8'))
    .filter(route => route.path.startsWith(prefix + '/'))
    .map(route => ({ method: route.method, path: route.path.slice(prefix.length) }));
  if (!routes.length) throw new Error('Backend route list holds no management routes: ' + file);
  return routes;
}

/** 渲染驱动客户端允许列表的管理路由表 */
export function routeSource(routes) {
  let content = '// route 描述已注册的管理资源操作\ntype route struct {\nmethod string\npath string\n}\n\n';
  content += '// routes 列出管理 API 路径前缀下注册的所有资源操作\nvar routes = []route{\n';
  for (const item of routes) content += `{method: ${JSON.stringify(item.method)}, path: ${JSON.stringify(item.path)}},\n`;
  return content + '}\n';
}
