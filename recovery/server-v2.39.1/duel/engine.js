// Shared by the browser and the room referee. All gameplay coordinates are world units.
function engine(){
 const W=2520,H=1260,stepBudget=90,maxMoves=32
 const maps=['조립공장 · 이중 능선','부품항 · 컨테이너 요새','용광로 · 절단 협곡','옥상 · 공중 연결교','폐기장 · 톱니 분지']
 const briefs=['완만한 두 능선과 중앙의 낮은 통로. 매달린 철골 사이를 노리세요.','계단식 컨테이너와 높은 중앙 벽. 고각 포격으로 넘을 수 있습니다.','세 갈래 용암 틈과 얇은 가장자리. 끌어당기기와 드릴이 유리합니다.','공중 섬 사이에 큰 틈이 있습니다. 강한 넉백에 주의하세요.','양쪽 고지대와 움푹 팬 중앙 분지. 낮은 장애물을 부숴 직선 사격을 여세요.']
 // Piecewise terrain profiles, destructible overhead cover and no-floor intervals.
 const stages=[
  {profile:[[0,670],[100,601],[258,604],[312,601],[355,645],[424,594],[530,470],[596,462],[713,579],[845,626],[963,584],[1050,499],[1130,483],[1260,604],[1350,634],[1400,607],[1470,592],[1580,597],[1680,675]],gaps:[],bars:[[681,313,3],[906,347,2]]},
  {profile:[[0,610],[102,610],[112,573],[274,573],[283,552],[340,552],[355,620],[438,620],[448,548],[545,548],[550,486],[624,486],[632,556],[734,556],[744,409],[794,409],[798,348],[886,348],[891,409],[970,409],[978,555],[1076,555],[1085,476],[1165,476],[1175,559],[1270,559],[1280,617],[1378,617],[1385,550],[1396,550],[1406,570],[1562,570],[1576,628],[1680,628]],gaps:[],bars:[[428,333,3],[1110,332,3]]},
  {profile:[[0,570],[193,595],[269,601],[380,706],[483,730],[547,525],[650,472],[715,591],[823,732],[941,618],[980,478],[1091,533],[1194,712],[1297,662],[1405,585],[1510,589],[1680,555]],gaps:[[391,481],[767,906],[1177,1281]],bars:[[548,263,2],[1038,263,2],[759,410,3]]},
  {profile:[[0,410],[120,478],[301,478],[308,520],[387,520],[508,653],[701,653],[723,537],[856,411],[972,506],[1004,656],[1184,656],[1320,525],[1370,525],[1381,477],[1561,477],[1570,411],[1680,411]],gaps:[[393,506],[681,746],[953,1001],[1196,1318]],bars:[[382,373,3],[751,215,4],[1147,376,3]]},
  {profile:[[0,633],[96,528],[236,533],[328,609],[389,539],[543,681],[605,590],[668,693],[736,638],[857,735],[981,613],[1072,666],[1120,570],[1185,695],[1290,528],[1365,589],[1446,509],[1568,513],[1680,632]],gaps:[[823,868]],bars:[[512,400,4],[755,484,3],[1029,398,3]]}
 ]
 const weapon=(n,desc,damage,r,hole,kick,speed=1,wind=1)=>({n,desc,damage,r,hole,kick,speed,wind})
 const units=[
 {id:'ACR-S',full:'Alpha Clean Robot · Straight',role:'정밀 저격',color:'#54f2ff',lamp:'#ff3729',hp:1050,move:4,attack:3,terrain:2,angle:[15,75],delay:85,tempo:'빠름',armor:.08,
 skills:['자기부상 패드로 경사와 요철에서 추가 소모 및 미끄러짐이 없습니다.','클린 클래스 10 방진으로 모든 장판에 면역입니다.','스트로크 조절로 차체를 움직이지 않고 포탑만 옮깁니다.'],
 guns:[weapon('볼스크류 펄스 샷','바람 50% 감소 · 직격 피해 +20% 및 방어력 일부 관통',230,49,24,16,1.34,.5),weapon('ΣV 배큠 캡슐','주변 적을 끌어당기고 범위 안의 장판을 모두 제거합니다.',155,153,35,112),weapon('풀 스트로크 오버드라이브','레일 끝에서 돌진하며 바람을 무시하는 정밀탄 3발을 발사합니다.',151,58,25,9,1.42,0)]},
 {id:'AR-S',full:'Alpha Standard Robot · Straight',role:'중화력 포격',color:'#ff993e',lamp:'#ffa324',hp:1250,move:3,attack:4,terrain:4,angle:[20,70],delay:100,tempo:'보통',armor:.16,
 skills:['턴이 끝나면 앵커 브레이크가 작동해 적의 넉백과 흡인력을 50% 줄입니다.','플레인 테이블 S2가 경사에서 기울기와 각도 손실을 줄입니다.'],
 guns:[weapon('스탠다드 볼스크류 포탄','넓은 반경에 피해를 주고 깊고 둥근 구덩이를 냅니다.',286,92,58,39),weapon('0.005mm 마이크로 드릴탄','지면을 수직으로 뚫은 뒤 지하에서 2차 폭발합니다.',255,118,38,18),weapon('AR300 1.5kW 풀 로드 캐논','중량탄으로 거대한 크레이터를 만들고 적을 밀어냅니다.',485,158,111,98,.97)]},
 {id:'BR-S',full:'Alpha Belt Robot · Straight',role:'고속 연사',color:'#c2f75c',lamp:'#9cff1f',hp:900,move:5,attack:3,terrain:3,angle:[10,75],delay:76,tempo:'매우 빠름',armor:.06,
 skills:['롱 스트로크 3500으로 최대 비거리가 20% 늘어납니다.','이동 전 변속하세요. 고속은 이동 +30%와 딜레이 감소, 토크는 이동 −25%와 공격 +20%, 탄퍼짐 감소 효과가 있습니다.'],
 guns:[weapon('트윈 벨트 래피드 샷','각도를 조금 달리해 탄을 연사합니다. 다음 턴이 더 빨리 옵니다.',121,58,30,13),weapon('풀리 스캐터 샷','정점에서 5발로 갈라져 넓게 떨어집니다.',88,66,32,10),weapon('2000mm/s 오버부스트 배라지','유도 미사일 6발을 쏘고 반동으로 후퇴합니다.',81,58,25,8)]},
 {id:'MR-S',full:'Alpha Motion Robot · Synchronous',role:'궤도 변환',color:'#cb9aff',lamp:'#ec6cff',hp:980,move:4,attack:4,terrain:3,angle:[5,85],delay:85,tempo:'빠름',armor:.09,
 skills:['내식 프레임이 산성·부식·감전 피해와 방어력 감소 효과를 절반으로 줄입니다.','클램프가 지형에 고정돼 미끄러지지 않고 모든 경사에서 발사 각도를 유지합니다.'],
 guns:[weapon('엘보 커브 샷','비행 중 스페이스 또는 급강하를 한 번 누르면 즉시 수직 낙하합니다.',268,76,41,28),weapon('토션바 싱크로 샷','홀로그램 포탑과 본체가 평행하게 두 발을 동시에 발사합니다.',153,74,38,16),weapon('6000mm 메가 스트로크 싱크로 폭격','전장을 눌러 위치를 지정하세요. 갠트리가 횡단하며 4차례 수직 폭격합니다.',151,85,38,16)]}]
 const zones={fire:['화염','#ff7036',44],poison:['독','#acf64a',36],smoke:['연막','#d5e4f8',0],slow:['둔화','#49dffc',0],acid:['부식','#eafb48',44],shock:['감전','#d79bff',40]}
 const clamp=(v,a,b)=>Math.min(b,Math.max(a,v)),ground=(s,x)=>s.land[clamp(Math.round(x/4),0,W/4)]
 const copy=v=>JSON.parse(JSON.stringify(v)),wind=()=>Math.floor(Math.random()*17)-8
 function check(b,m='올바르지 않은 요청입니다.'){if(!b)throw Error(m)}
 function create(map,names,now,round=1,types=[0,1]){
  check(Number.isInteger(map)&&maps[map]&&types.length===2&&types.every(t=>Number.isInteger(t)&&units[t]))
  // Expand the playable floor, retaining the original destruction radii and robot sizes.
  const stage=stages[map],wide=x=>Math.round(x*W/1680),high=y=>H-Math.round((840-y)*1.12)
  const profile=stage.profile.map(([x,y])=>[wide(x),high(y)])
  const gaps=stage.gaps.map(([l,r])=>[wide(l),wide(r)])
  const bars=stage.bars.map(([x,y,n])=>[wide(x+26*n)-26*n,high(y),n])
  const land=Array.from({length:W/4+1},(_,i)=>{
   const x=i*4
   if(gaps.some(([l,r])=>x>=l&&x<=r))return H+1
   const j=Math.max(1,profile.findIndex(([v])=>x<=v))
   const [a,b]=profile[j-1],[c,d]=profile[j]
   const noise=map===1||map===3?0:(map===4?10:4)*Math.sin(x*.041)+3*Math.cos(x*.092)
   return Math.round(b+(d-b)*(x-a)/(c-a)+noise)
  })
  const blocks=bars.flatMap(([x,y,n])=>Array.from({length:n},(_,k)=>({x:x+k*52,y})))
  const fields=[['smoke','slow'],['poison','acid'],['fire','shock'],['slow','smoke'],['acid','fire']][map].map((k,i)=>({k,x:wide(i?1325:350),r:58}))
  const players=types.map((type,i)=>({type,name:names[i],x:i?W-220:220,hp:units[type].hp,cd:0,mode:'speed',spent:0,shift:0,clock:0,brake:false}))
  return {map,land,blocks,players,fields,side:(round-1)%2,turn:1,round,start:now+900,end:now+45900,winner:-1,wind:wind(),last:null,chain:1}
 }
 const status=(s,p)=>p.type===0?[]:s.fields.filter(f=>Math.abs(f.x-p.x)<=f.r).map(f=>f.k)
 const slope=(s,p)=>(ground(s,p.x+22)-ground(s,p.x-22))/44
 function angles(s,p,dir){
  const [lo,hi]=units[p.type].angle,a=p.type===3?0:Math.round(clamp(slope(s,p)*dir,-1,1)*(p.type===1?3:13))
  return [lo+Math.max(0,-a),hi-Math.max(0,a)]
 }
 const budget=(s,p)=>Math.round(units[p.type].move*stepBudget*(p.type===2?p.mode==='speed'?1.3:.75:1)*(status(s,p).includes('slow')?.55:1))
 function settle(s,p){
  if(p.type===1||p.type===2){
   for(let j=0;j<5;j++){
    const d=slope(s,p)
    if(Math.abs(d)<(p.type===1?1.42:.85))break
    p.x+=4*Math.sign(d)
   }
  }
  if(p.x<10||p.x>W-10||ground(s,p.x)>=H-2)p.hp=0
 }
 function result(s,loser){
  if(s.players.some(p=>!p.hp)){
   s.winner=s.players[0].hp?0:s.players[1].hp?1:1-loser
   let p=s.players[1-s.winner]
   s.reason=p.x<10||p.x>W-10||ground(s,p.x)>=H-2?'낙사':'기체 파괴'
  }
 }
 // Range scales with speed squared. A little extra headroom keeps opening
 // shots possible in a headwind without stretching a turn's flight time.
 const gravity=255,step=1/60
 function launch(s,p,q,da=0,offset=0){
  const w=units[p.type].guns[q.gun],a=(q.angle+da)*Math.PI/180
  const v=(125+q.power*5.65)*1.34*w.speed*(p.type===2?Math.sqrt(1.2):1)
  return {x:p.x+q.dir*(12+42*Math.cos(a)+offset+(p.type===0?q.shift:0)),y:ground(s,p.x)-44-42*Math.sin(a),vx:q.dir*v*Math.cos(a),vy:-v*Math.sin(a),ax:s.wind*4*w.wind}
 }
 // Record one sample every 1/60 second. Stop at the first collision, not beyond the surface.
 function fly(s,i,b,kind='normal',dive=-1){
  let {x,y,vx,vy,ax}=b,path=[],direct=-1,out=false,apex=false
  const e=s.players[1-i]
  for(let j=0;j<=720;j++){
   path.push([Math.round(x),Math.round(y)])
   if(x<0||x>W||y>H||j===720){out=true;break}
   if(Math.hypot((x-e.x)*.77,y-ground(s,e.x)+32)<35){direct=1-i;break}
   if(y>=ground(s,x)||s.blocks.some(o=>x>=o.x&&x<o.x+52&&y>=o.y&&y<=o.y+26))break
   if(kind==='cluster'&&vy>=0){apex=true;break}
   if(j===dive){vx=ax=0;vy=570}
   if(kind==='guided'&&j>15){
    const dx=e.x-x,dy=ground(s,e.x)-32-y
    let k=clamp(1-Math.abs(dx)/(W*.82),.02,1)
    const v=Math.max(360,Math.hypot(vx,vy)),d=Math.max(1,Math.hypot(dx,dy))
    vx+=(dx*v/d-vx)*.08*k;vy+=(dy*v/d-vy)*.08*k
   }
   vx+=ax*step;vy+=gravity*step;x+=vx*step;y+=vy*step
  }
  return {path,x:Math.round(x),y:Math.round(y),direct,out,apex,vx,vy,ax,kind}
 }
 function preview(s,q){
  let p=s.players[s.side]
  return fly(s,s.side,launch(s,p,q),p.type===2&&q.gun===1?'cluster':p.type===2&&q.gun===2?'guided':'normal')
 }
 function carve(s,x,y,r){
  for(let j=0;j<s.land.length;j++){
   const d=j*4-x
   if(Math.abs(d)<r)s.land[j]=Math.min(H+1,Math.max(s.land[j],Math.round(y+Math.sqrt(r*r-d*d))))
  }
 }
 function impact(s,i,z,w,kind,scale){
  if(z.out||z.apex)return
  let {x,y}=z, vacuum=kind==='vacuum',drill=kind==='drill'
  const heights=s.players.map(p=>ground(s,p.x))
  if(vacuum)s.fields=s.fields.filter(f=>Math.abs(x-f.x)>w.r+f.r)
  const overhead=y<ground(s,x)-75&&z.direct<0
  s.blocks=s.blocks.filter(o=>Math.hypot(o.x+26-x,o.y+13-y)>w.hole+22)
  if(drill){
   z.entry=y
   for(let t=0;t<=21;t++)z.path.push([x+Math.round(Math.sin(t*2)*2),Math.round(y+(ground(s,x)+66-y)*t/21)])
   z.y=y=ground(s,x)+66
   carve(s,x,y,19)
  }
  s.players.forEach((p,k)=>{
   if(!p.hp)return
   let direct=z.direct===k,d=Math.hypot(x-p.x,(drill?z.entry:y)-heights[k]+31)
   if(!direct&&d>w.r)return
   const f=direct?1:clamp(1-d/(w.r+12),.12,1)
   const pen=direct&&kind==='pulse',armor=units[p.type].armor*(status(s,p).includes('acid')?(p.type===3?.75:.5):1)
   const dmg=Math.round(w.damage*scale*f*(pen?1.2:1)*(1-armor*(pen?.3:1))*(k===i?.65:1))
   p.hp=Math.max(0,p.hp-dmg)
   let force=w.kick*f*(p.brake&&k!==i?.5:1)
   p.x+=Math.round(vacuum?(k===i?0:Math.sign(x-p.x)*Math.min(force*1.5,Math.abs(x-p.x))):force*(Math.sign(p.x-x)||Math.sign(p.x-s.players[i].x)||1))
  })
  if(!overhead||drill)carve(s,x,Math.max(y,ground(s,x)-(drill?0:w.hole*.18)),w.hole)
  s.players.forEach(p=>settle(s,p))
 }
 function resolve(s,q,now,dive=-1){
  let i=s.side,p=s.players[i],t=p.type,u=units[t],w=u.guns[q.gun],torque=t===2&&p.mode==='torque'
  const before=copy({players:s.players,land:s.land,blocks:s.blocks,fields:s.fields}),shots=[],g=q.gun
  let duration=0
  function add(z,from,kind){
   z.kind=kind;z.from=from
   impact(s,i,z,w,kind,torque?1.2:1)
   z.until=from+(z.path.length-1)*1000/60
   duration=Math.max(duration,z.until)
   shots.push(z)
  }
  // Delayed volleys use the same launch platform even if later hits move the target.
  const origin=(da=0,offset=0)=>launch({...before,wind:s.wind},before.players[i],q,da,offset)
  if(t===3&&g===2){
   for(let k=0;k<4;k++)add(fly(s,i,{x:q.target+(k-1.5)*34,y:65,vx:0,vy:1140,ax:0} ),660+k*215,'beam')
  }else if(t===2&&g===1){
   let z=fly(s,i,origin(),'cluster');add(z,0,'cluster')
   if(z.apex)for(let k=-2;k<=2;k++)add(fly(s,i,{...z,vx:z.vx+k*(torque?24:52)}),z.until,'pellet')
  }else{
   const n=[[1,1,3],[1,1,1],[2,1,6],[1,2,0]][t][g],kind=[['pulse','vacuum','rail'],['shell','drill','heavy'],['twin','','guided'],['elbow','sync','']][t][g]
   for(let k=0;k<n;k++){
    const b=origin(t===2?(k-(n-1)/2)*(torque?.62:1.65):0,kind==='sync'?k*-56:kind==='guided'?Math.sin(k*2)*18:kind==='rail'?k*6-6:0)
    add(fly(s,i,b,kind,dive),kind==='sync'?0:(g===2?575:0)+k*156,kind)
   }
   if(kind==='guided'){p.x-=q.dir*48;settle(s,p)}
  }
  const delay=u.delay+(t===2?((torque?0:-9)+(g===0?-6:0)):0)+(g===2?27:0)
  s.last={before,shots,i,q,at:now,duration,wind:s.wind,delay}
  finishTurn(s,now+duration+520,delay,g===2,false)
 }
 function finishTurn(s,start,delay,superShot,pass){
  const i=s.side,p=s.players[i]
  p.cd=superShot?3:Math.max(0,p.cd-1)
  if(p.type===1)p.brake=true
  p.clock+=delay
  // A timeout always hands control to the other player, even with a speed advantage.
  const next=!pass&&p.clock<s.players[1-i].clock&&s.chain<2?i:1-i
  s.chain=next===i?s.chain+1:1
  const a=s.players[next];a.spent=0;a.brake=false
  result(s,i)
  if(s.winner<0){
   for(let k of status(s,a))a.hp=Math.max(0,a.hp-zones[k][2]*(a.type===3&&['acid','shock'].includes(k)?.5:1))
   result(s,next)
  }
  s.pending=null;s.start=start;s.end=start+45000;s.side=next;s.wind=wind();s.turn++
 }
 function expire(s,now){
  if(s.winner>=0)return false
  if(s.pending){
   if(now<s.pending.until)return false
   resolve(s,s.pending.q,s.pending.at);return true
  }
  if(now<s.end)return false
  const p=s.players[s.side]
  s.last=null
  finishTurn(s,now,units[p.type].delay,false,true)
  return true
 }
 function act(s,i,input,now){
  check(s.winner<0&&s.side===i&&s.turn===input.turn&&s.round===input.round&&now>=s.start&&now<s.end,'현재 차례를 확인하세요.')
  let p=s.players[i],a=input.action,dir=input.dir??(s.players[1-i].x>=p.x?1:-1)
  check(dir===1||dir===-1)
  if(s.pending){
   check(a==='dive'&&now<s.pending.until)
   resolve(s,s.pending.q,s.pending.at,Math.floor((now-s.pending.at)*.06));return
  }
  if(a==='move'){
   let cost=0,dx=0
   for(let j=1;j<=20;j++){
    const x=p.x+dir*j,dy=Math.abs(ground(s,x)-ground(s,x-dir))
    let c=1+(p.type===0?0:dy*.54)
    if(p.spent+cost+c>budget(s,p)||x<14||x>W-14||Math.abs(s.players[1-i].x-x)<82||dy>42||ground(s,x)>=H-2)break
    cost+=c;dx=j
   }
   check(dx,'더 이동할 수 없습니다.');p.x+=dir*dx;p.spent+=cost;settle(s,p);result(s,i);return
  }
  if(a==='mode'){
   check(p.type===2&&!p.spent&&['speed','torque'].includes(input.mode),'이동 전만 변속할 수 있습니다.');p.mode=input.mode;return
  }
  const {gun,angle,power}=input,shift=p.type===0?(input.shift??0):0,target=input.target??W/2
  const [lo,hi]=angles(s,p,dir)
  check(a==='fire'&&[0,1,2].includes(gun)&&(!p.cd||gun!==2)&&Number.isFinite(angle)&&angle>=lo&&angle<=hi&&Number.isFinite(power)&&power>=1&&power<=100&&Number.isFinite(shift)&&Math.abs(shift)<=23&&Number.isFinite(target)&&target>=52&&target<=W-52)
  p.shift=shift
  let q={gun,angle,power,dir,shift,target}
  if(p.type===3&&gun===0){
   const z=preview(s,q)
   if(z.path.length>2){s.pending={at:now,until:now+(z.path.length-1)*1000/60,q,z};s.end=Math.max(s.end,s.pending.until+100);return}
  }
  resolve(s,q,now)
 }
 function bot(s,i,level=1){
  let p=s.players[i],e=s.players[1-i],dir=Math.sign(e.x-p.x)||1,gun=!p.cd&&s.turn>3?2:Math.random()<.28?1:0
  const [lo,hi]=angles(s,p,dir),q={action:'fire',dir,gun,shift:0,target:clamp(e.x+Math.round((Math.random()-.5)*[168,60,10][level]),52,W-52),turn:s.turn,round:s.round}
  let best=Infinity,answer
  for(let angle=lo;angle<=hi;angle+=4)for(let power=16;power<=100;power+=3){
   const z=fly(s,i,launch(s,p,{...q,angle,power}))
   let d=Math.hypot(z.x-e.x,z.y-ground(s,e.x)+31)+(z.direct===-1?40:0)
   if(d<best){best=d;answer={...q,angle,power}}
  }
  answer.power=clamp(answer.power+Math.round((Math.random()-.5)*[26,11,3][level]),1,100)
  return answer
 }
 return {W,H,maxMoves,briefs,units,maps,zones,create,act,expire,preview,bot,ground,angles,slope,budget,status,check,clamp}
}
