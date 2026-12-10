import fs from 'node:fs';
import path from 'node:path';
import { spawnSync } from 'node:child_process';

/** 列出生成文件所引用的标准包 */
function imports(content) {
  const packages = [['context', 'context.'], ['encoding/json', 'json.'], ['net/url', 'url.']];
  const used = packages.filter(([, reference]) => content.includes(reference)).map(([name]) => JSON.stringify(name));
  return used.length ? `import (\n${used.join('\n')}\n)\n\n` : '';
}

/** 完成一个 Go 源文件，并应用规范格式器 */
export function goFile(packageName, header, content) {
  const source = `// Code generated from the API contract. DO NOT EDIT.\n\n// ${header}\n\npackage ${packageName}\n\n${imports(content)}${content}`;
  const result = spawnSync('gofmt', [], { input: source, encoding: 'utf8' });
  if (result.status !== 0) throw new Error(result.stderr);
  return result.stdout;
}

/** 报告所有生成的文件，其存储的内容与渲染的内容不一致 */
function compare(root, files) {
  const stale = [...files].filter(([name, content]) => {
    const filename = path.join(root, name);
    return !fs.existsSync(filename) || fs.readFileSync(filename, 'utf8') !== content;
  });
  if (stale.length) throw new Error('API catalogue differs: ' + stale.map(([name]) => name).join(', '));
}

/** 检查存储的文件，并在每个文件渲染后替换所有文件 */
export function publish(root, files, check) {
  if (check) return compare(root, files);
  const staged = [...files].map(([name, content]) => {
    const filename = path.join(root, name), temporary = filename + '.generated';
    fs.writeFileSync(temporary, content);
    return [temporary, filename];
  });
  for (const [temporary, filename] of staged) fs.renameSync(temporary, filename);
}
