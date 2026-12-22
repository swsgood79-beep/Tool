const {chromium}=require('playwright'), assert=require('node:assert/strict')
const [url,name,value,id]=process.argv.slice(2);
(async()=>{
 const browser=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
 try{
 const ctx=await browser.newContext({isMobile:true,hasTouch:true,viewport:{width:390,height:835},userAgent:'Mozilla/5.0 (Linux; Android 14) Mobile AlphaAdminAndroid/1.0.11'});
 await ctx.addCookies([{url,name,value}]); const p=await ctx.newPage()
 const errors=[];p.on('pageerror',e=>errors.push(e.message))
 const polls=[];p.on('response',r=>{if(r.url().endsWith('/orders/panel'))polls.push(r.status())})
 for(const path of ['/mobile-admin','/projects/'+id+'/inspection','/mobile-admin']){
 const resp=await p.goto(url+path);assert.equal(resp.status(),200);
 const stats=await p.evaluate(()=>{const rs=performance.getEntriesByType('resource').filter(x=>/\.(js|css)(\?|$)/.test(x.name));return [rs.length,rs.filter(x=>x.transferSize>0).length,rs.reduce((n,x)=>n+x.transferSize,0),document.querySelectorAll('.project-row').length]})
 if(path.includes('inspection'))assert.ok(stats[1]<=6);else if(p.url().includes('mobile-admin'))assert.equal(stats[3],200)
 console.log(path,'HTML bytes',(await resp.body()).length,'static files, network requests, bytes, orders',stats)
 }
 for(let i=0;i<3;i++){await p.evaluate(()=>document.dispatchEvent(new Event('visibilitychange')));await p.waitForTimeout(650)}
 await p.waitForTimeout(5400);console.log('order poll responses',polls,'JS errors',errors);assert.deepEqual(errors,[]);assert.deepEqual(polls,[200,204,204,204])
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1})
