const fs=require('node:fs'),vm=require('node:vm'),assert=require('node:assert/strict')
const E=vm.runInNewContext(fs.readFileSync('duel/engine.js','utf8')+';engine()')
assert.equal(E.W,2520)
// Compare all drive modes on a flat surface, then try both sides of each stage.
const modes=[[0,'speed',360],[1,'speed',270],[2,'speed',585],[2,'torque',338],[3,'speed',360]]
for(const [unit,mode,budget] of modes){
 const s=E.create(0,['a','b'],0,1,[unit,unit]),p=s.players[0]
 p.mode=mode
 s.land.fill(950)
 s.fields=[]
 const advance=()=>E.act(s,0,{turn:1,round:1,action:'move',dir:1},2000)
 for(let i=0;i<Math.ceil(budget/20);i++)advance()
 assert.equal(p.x,220+budget)
 assert.equal(p.spent,budget)
 assert.throws(advance,/이동/)
}
let total=0
for(let map=0;map<5;map++){
 let counts=[]
 for(const [unit,mode,budget] of modes){
 let sides=[]
 for(let i=0;i<2;i++){
 const s=E.create(map,['a','b'],0,i+1,[unit,unit]),p=s.players[i],dir=i?-1:1
 p.mode=mode
 assert.equal(E.budget(s,p),budget)
 assert.equal(s.land.length,631)
 assert(s.land.every(n=>Number.isFinite(n)&&n<=E.H+1))
 for(let wind of [-8,0,8]){
  s.wind=wind
  let hit=false
  const [lo,hi]=E.angles(s,p,dir)
  for(let angle=lo;angle<=hi&&!hit;angle+=2)for(let power=55;power<=100;power++){
   const z=E.preview(s,{gun:0,angle,power,dir,shift:0})
   if(z.direct===1-i){hit=true;break}
  }
  if(hit)total++
  else console.log('miss',map,unit,mode,i,wind)
 }
 let n=0
 while(n<40&&p.hp){try{E.act(s,i,{turn:1,round:i+1,action:'move',dir},2000)}catch(e){assert.match(e.message,/이동/);break}n++}
 assert(n>5&&n<40)
 sides.push(n+'/'+p.hp)
 }
 counts.push(sides.join(','))
 }
 console.log(map,counts)
}
assert.equal(total,150)
console.log('PASS movement, opening shots',total)
