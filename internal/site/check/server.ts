// Serves a folder as another site would, only below a path of its own, so an address that is not relative fails.
import { createReadStream, existsSync } from 'node:fs';
import { createServer } from 'node:http';
import type { ServerResponse } from 'node:http';
import { extname, resolve } from 'node:path';

const UNDER = '/some/other/site/';
const TYPES = new Map([
  ['.css', 'text/css'],
  ['.html', 'text/html'],
  ['.jpg', 'image/jpeg'],
  ['.js', 'text/javascript'],
]);

export interface Site {
  address: string;
  close: () => void;
}

function answer(folder: string, asked: string, response: ServerResponse): void {
  const { pathname } = new URL(asked, 'http://localhost');
  const file = resolve(folder, decodeURIComponent(pathname.slice(UNDER.length)) || 'index.html');
  if (!pathname.startsWith(UNDER) || !file.startsWith(folder) || !existsSync(file)) {
    response.writeHead(404).end();
    return;
  }
  response.writeHead(200, {
    'Content-Type': TYPES.get(extname(file)) ?? 'application/octet-stream',
  });
  createReadStream(file).pipe(response);
}

export async function serve(folder: string): Promise<Site> {
  const server = createServer((request, response) => answer(folder, request.url ?? '/', response));
  await new Promise<void>((done) => server.listen(0, '127.0.0.1', done));
  const at = server.address();
  if (at === null || typeof at === 'string') throw new Error('the server has no port');
  return { address: `http://127.0.0.1:${at.port}${UNDER}`, close: () => server.close() };
}
