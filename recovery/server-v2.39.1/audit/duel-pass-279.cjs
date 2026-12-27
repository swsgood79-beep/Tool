const fs=require('node:fs')
const source=['engine','room'].map(name=>fs.readFileSync('duel/'+name+'.js','utf8')).join('\n')
function testPass(){
 const check=(v,m)=>{if(!v)throw Error(m)}
 for(let map=0;map<5;map++)for(let a=0;a<4;a++)for(let b=0;b<4;b++){
  const g=E.create(map,['하늘','바다'],1000,1,[a,b])
  g.players[1].clock=650;g.players[1].spent=90;g.players[1].brake=true
  for(let n=1;n<=4;n++){
   const deadline=g.end
   check(!E.expire(g,deadline-1)&&E.expire(g,deadline)&&!E.expire(g,deadline),'boundary')
   check(g.winner===-1&&g.turn===n+1&&g.side===n%2&&g.start===deadline&&g.end===deadline+45000&&!g.last&&!g.pending,'pass')
   check(g.chain===1&&!g.players[g.side].spent&&!g.players[g.side].brake,'reset')
  }
 }
 const send=(key,action,t,data={})=>match(JSON.stringify({action,code:'ABC234',...data}),key,t,'ABC234')
 send('a','create',0,{map:1,name:'하늘'})
 let r=send('b','join',10,{name:'바다',unit:1}),t=r.game.end
 let x=send('a','fire',t,{turn:1,round:1}),y=send('b','read',t)
 check(x.rev===y.rev&&x.game.side===1&&x.game.turn===2&&!x.game.recorded&&x.game.winner===-1&&x.wins.join()==='0,0'&&scores.length===0,'online timeout')
 const fired=send('b','fire',t+1,{turn:2,round:1,gun:0,angle:48,power:60})
 check(fired.game.last&&fired.game.turn===3,'new player fire')
 const z=send('b','read',fired.game.end)
 check(!z.game.last&&z.game.turn===4&&z.game.side!==fired.game.side&&!scores.length,'no replay')
 const pending=E.create(1,['A','B'],0,1,[3,0])
 E.act(pending,0,{action:'fire',round:1,turn:1,gun:0,angle:48,power:64},pending.end-1)
 check(pending.pending&&!E.expire(pending,pending.pending.until-1)&&E.expire(pending,pending.pending.until)&&pending.last,'in-flight')
 return 'PASS 320 elapsed turns, both clients, shot after timeout, no score, no replay, pending MR'
}

console.log(new Function(source+'\n'+testPass.toString()+'\nreturn testPass()')())
