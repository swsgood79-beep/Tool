import {mkdirSync} from 'node:fs'
mkdirSync('dist/server',{recursive:true})
import fs from 'node:fs'
const html=fs.readFileSync('index.html','utf8')
fs.writeFileSync('dist/server/index.js',fs.readFileSync('worker.mjs','utf8').replace('HTML_PAGE',()=>JSON.stringify(html)))
