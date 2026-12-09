'use strict';

const fs = require('node:fs/promises');
const http = require('node:http');
const path = require('node:path');

const contentTypes = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.png': 'image/png',
};

async function serve(root) {
  const server = http.createServer(async (req, res) => {
    try {
      const pathname = decodeURIComponent(new URL(req.url, 'http://127.0.0.1').pathname);
      const name = pathname === '/' ? 'index.html' : pathname.slice(1);
      if (!/^([a-z][a-z0-9-]*\.html|assets\/[a-z][a-z0-9-]*\.(js|css|json|png))$/.test(name)) {
        res.writeHead(404).end();
        return;
      }
      const file = await fs.readFile(path.join(root, name));
      res.writeHead(200, { 'Content-Type': contentTypes[path.extname(name)], 'Cache-Control': 'no-store' }).end(file);
    } catch (error) {
      res.writeHead(error.code === 'ENOENT' ? 404 : 500).end();
    }
  });
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', resolve);
  });
  return { origin: 'http://127.0.0.1:' + server.address().port, close: () => server.close() };
}

module.exports = { serve };
