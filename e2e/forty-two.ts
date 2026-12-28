// Plays the part of 42 for the browser tests. It agrees at once, and invents a
// new person each time, unless the browser already has one.
import { createServer } from 'node:http'

createServer((request, response) => {
  const url = new URL(request.url ?? '/', 'http://localhost:3143')
  const json = (body: unknown) => {
    response.setHeader('Content-Type', 'application/json')
    response.end(JSON.stringify(body))
  }
  if (url.pathname === '/oauth/authorize') {
    const id = /(?:^|; )who=(\d+)/.exec(request.headers.cookie ?? '')?.[1] ?? String(Math.floor(Math.random() * 1e12))
    const back = new URL(url.searchParams.get('redirect_uri')!)
    back.searchParams.set('code', id)
    back.searchParams.set('state', url.searchParams.get('state')!)
    response.writeHead(302, { Location: back.href, 'Set-Cookie': `who=${id}` }).end()
  } else if (url.pathname === '/oauth/token') {
    let form = ''
    request.on('data', (part) => (form += part))
    request.on('end', () => json({ access_token: new URLSearchParams(form).get('code') }))
  } else if (url.pathname === '/v2/me') {
    const id = request.headers.authorization?.replace('Bearer ', '')
    json({ id: Number(id), email: `s${id}@student.example`, first_name: 'Zoé', last_name: 'Martin' })
  } else response.end('ok')
}).listen(3143)
