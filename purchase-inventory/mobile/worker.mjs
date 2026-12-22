const page=HTML_PAGE
const hex=b=>Array.from(new Uint8Array(b),x=>x.toString(16).padStart(2,'0')).join('')
const digest=async s=>hex(await crypto.subtle.digest('SHA-256',new TextEncoder().encode(s)))
function send(body,status=200,type='text/plain'){
 return new Response(body,{status,headers:{'Content-Type':type+'; charset=utf-8','Cache-Control':'private, no-store','Referrer-Policy':'no-referrer','X-Content-Type-Options':'nosniff','X-Frame-Options':'DENY','X-Robots-Tag':'noindex, nofollow','Content-Security-Policy':"default-src 'none'; base-uri 'none'; frame-ancestors 'none'; connect-src 'self' https://*.trycloudflare.com; img-src data:; script-src 'unsafe-inline'; style-src 'unsafe-inline'; form-action 'none'"}})
}
export default {async fetch(req,env){
 const path=new URL(req.url).pathname
 if(req.method==='GET'&&path==='/')return send(page,200,'text/html')
 const match=/^\/v1\/([a-f0-9]{64})$/.exec(path)
 if(!match)return send('',404)
 const id=match[1],now=Math.floor(Date.now()/1000)
 if(req.method==='GET'){
  const row=await env.DB.prepare('SELECT endpoint,proof FROM connections WHERE id=? AND touched>?').bind(id,now-300).first()
  return row?send(JSON.stringify(row),200,'application/json'):send('',404)
 }
 if(req.method!=='PUT'&&req.method!=='DELETE')return send('',405)
 const key=(req.headers.get('Authorization')||'').match(/^Bearer ([a-f0-9]{64})$/)
 if(!key||await digest(key[1])!==id)return send('',403)
 if(req.method==='DELETE'){
  await env.DB.prepare('DELETE FROM connections WHERE id=?').bind(id).run()
  return send('OK')
 }
 const len=Number(req.headers.get('Content-Length'))
 if(!Number.isInteger(len)||len<64||len>350)return send('',400)
 let val
 try{val=await req.json()}catch{return send('',400)}
 if(!val||typeof val.endpoint!=='string'||!/^https:\/\/[a-z0-9]+(-[a-z0-9]+)+\.trycloudflare\.com$/.test(val.endpoint)||typeof val.proof!=='string'||!/^[0-9a-f]{64}$/.test(val.proof))return send('',400)
 await env.DB.prepare('INSERT INTO connections (id,endpoint,proof,touched) VALUES (?,?,?,?) ON CONFLICT(id) DO UPDATE SET endpoint=excluded.endpoint, proof=excluded.proof, touched=excluded.touched').bind(id,val.endpoint,val.proof,now).run()
 if(Math.random()<0.04)await env.DB.prepare('DELETE FROM connections WHERE touched<?').bind(now-86400).run()
 return send('OK')
}}
