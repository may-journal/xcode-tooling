// Prints the page's modules as the one plain script a browser runs, with their types taken out by Node itself.
//
// Usage: node bundle.ts main.ts
import { readFileSync } from 'node:fs';
import { stripTypeScriptTypes } from 'node:module';
import { dirname, resolve } from 'node:path';

const IMPORT = /^import (?:type )?\{([^}]*)\} from ['"](\.\/[^'"]+)['"];$/gm;
const EXPORT = /^export (?=(?:async )?(?:function|const|class) (\w+))/gm;

/** Gives each module its own scope, after the ones it needs, and hands on what it exports. */
function bundle(entry: string): string {
  const order: string[] = [];
  const written = new Map<string, string>();

  const visit = (path: string): void => {
    if (written.has(path)) return;
    written.set(path, '');
    const source = readFileSync(path, 'utf8');
    for (const [, , from = ''] of source.matchAll(IMPORT)) visit(resolve(dirname(path), from));
    written.set(path, scoped(path, source, order));
    order.push(path);
  };

  visit(resolve(entry));
  const modules = order.map((path) => written.get(path)).join('\n');
  return `"use strict";\n(() => {\n${modules}\n})();\n`;
}

/** One module as a function that runs once. The order says which module each import comes from. */
function scoped(path: string, source: string, order: string[]): string {
  const names = [...source.matchAll(EXPORT)].map(([, name]) => name);
  const plain = stripTypeScriptTypes(source)
    .replace(IMPORT, (_line, wanted: string, from: string) => {
      const place = order.indexOf(resolve(dirname(path), from));
      const kept = wanted
        .split(',')
        .map((name) => name.trim())
        .filter((name) => name !== '');
      return `const { ${kept.join(', ')} } = module${place};`;
    })
    .replace(EXPORT, '')
    .replace(/[ \t]+$/gm, '')
    .replace(/\n{3,}/g, '\n\n');
  return `const module${order.length} = (() => {\n${plain}\nreturn { ${names.join(', ')} };\n})();`;
}

process.stdout.write(bundle(process.argv[2] ?? 'main.ts'));
