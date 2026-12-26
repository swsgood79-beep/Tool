// Only the embedded engine runs here. Requests are data, never source code.
const E=engine(),assert=E.check, rooms=new Map()
let scores=[]
const nameOf=x=>{
 const n=typeof x==='string'?x.trim():''
 assert(/^[가-힣ㄱ-ㅎㅏ-ㅣA-Za-z0-9_-]{1,10}$/u.test(n),'닉네임은 한글, 영문, 숫자 등 1~10자로 적어 주세요.')
 return n
}

function match(raw,key,now,invite){
 const q=JSON.parse(raw)
 assert(q&&typeof q.action==='string')
 if(q.action==='rank'){
  const rows={results:scores}
  const ranks=new Map()
  for(let m of rows.results){
   for(const [i,id] of [m.a,m.b].entries()){
    if(!ranks.has(id))ranks.set(id,{name:i?m.bname:m.aname,win:0,loss:0,streak:0,me:id===key})
    const r=ranks.get(id)
    if(i===m.winner){r.win++;if(!r.loss)r.streak++}else r.loss++
   }
  }
  return {ranks:[...ranks.values()].sort((a,b)=>b.win-a.win||a.loss-b.loss).slice(0,20)}
 }
 let presence,code=q.code,room,rev=0,dirty=false,action=q.action
 const create=action==='create'
 if(create){
  assert(Number.isInteger(q.unit??0)&&E.units[q.unit??0]);assert(E.maps[q.map]&&Number.isInteger(q.map))

  for(const [id,row] of rooms)if(row.expires<=now)rooms.delete(id)
  assert(rooms.size<128,'대전 방이 가득 찼습니다.')
  assert([...rooms.values()].filter(row=>row.host===key&&!row.started).length<4,'대기 중인 방에 재접속하세요.')
  code=invite
  assert(!rooms.has(code),'다시 방을 만들어 주세요.')
  room={types:[q.unit??0],ids:[key],names:[nameOf(q.name)],map:q.map,game:null,emotes:[null,null],again:[false,false],wins:[0,0],streak:[0,0]}
  dirty=true
 }else{
  assert(typeof code==='string'&&/^[A-Z2-9]{6}$/.test(code),'방 코드 6자리를 확인하세요.')
  const row=rooms.get(code)
  assert(row&&row.expires>now,'방이 종료됐거나 코드를 찾을 수 없어요.')
  presence=row.presence
  if(q.action==='read'&&q.rev===row.rev&&now<row.due){
   const seat=presence.ids.indexOf(key)
   if(seat>=0)presence.seen[seat]=now
   const away=seat>=0&&presence.seen.length===2&&now-presence.seen[1-seat]>=10000
   return {now,rev:row.rev,next:Math.ceil(row.due),away}
  }
  room=JSON.parse(row.data);rev=row.rev
 }
 let me=room.ids.indexOf(key),g=room.game
 if(g&&E.expire(g,now)){dirty=true;action='read'}
 if(action==='join'&&me<0){
  assert(Number.isInteger(q.unit)&&E.units[q.unit])
  assert(!g&&room.ids.length===1,'이미 두 명이 참가했어요. 관전으로 입장하세요.')
  const n=nameOf(q.name);assert(n!==room.names[0],'상대와 다른 이름으로 참가하세요.')
  room.types.push(q.unit??1);me=1;room.ids.push(key);room.names.push(n);room.game=g=E.create(room.map,room.names,now,1,room.types);dirty=true
 }
 if(!create&&!['read','join','watch'].includes(action)){
  assert(me>=0,'관전 중에는 조작할 수 없어요.')
  assert(g,'아직 상대가 없어요.')
  if(action==='emote'){
   assert(Number.isInteger(q.emoji)&&q.emoji>=0&&q.emoji<4)
   assert(now-(room.emotes[me]?.at||0)>1900,'잠시 뒤 다시 보내세요.')
   room.emotes[me]={emoji:q.emoji,at:now}
  }else if(action==='again'){
   assert(g.winner>=0&&q.round===g.round)
   room.again[me]=true
   if(room.again.every(Boolean)){
    room.again=[false,false];room.map=(room.map+1)%5
    room.game=g=E.create(room.map,room.names,now,g.round+1,room.types)
   }
  }else if(action==='quit'){
   assert(g.winner<0&&g.round===q.round);g.winner=1-me;g.reason='기권';g.start=g.end=now;g.pending=null
  }else {
   if(q.steps!==undefined){
    assert(['move','fire'].includes(action)&&Array.isArray(q.steps)&&q.steps.length<=E.maxMoves)
    for(const dir of q.steps){
     assert(dir===1||dir===-1)
     E.act(g,me,{action:'move',dir,round:q.round,turn:q.turn},now)
    }
   }
   E.act(g,me,q,now)
  }
  dirty=true
 }
 // Only live players can refresh their own presence. Spectators cannot.
 if(!presence)presence={ids:room.ids.slice(),seen:[now]}
 if(presence.seen.length<room.ids.length)presence={ids:room.ids.slice(),seen:[now,now]}
 if(me>=0)presence.seen[me]=now
 const away=me>=0&&presence.seen.length===2&&now-presence.seen[1-me]>=10000
 let record=false
 if(g&&g.winner>=0&&!g.recorded){
  record=true
  g.recorded=true;room.wins[g.winner]++;room.streak[g.winner]++;room.streak[1-g.winner]=0;dirty=true
 }
 if(dirty){

  if(record){
   const [a,b]=room.ids,[aname,bname]=room.names
   const next=[{a,b,aname,bname,winner:g.winner},...scores.slice(0,999)]
   assert(saveScores(JSON.stringify(next)),'전적을 저장하지 못했습니다.')
   scores=next
  }
  rev++
  rooms.set(code,{presence,data:JSON.stringify(room),rev,host:room.ids[0],started:!!g,expires:now+3600000,
    due:g&&g.winner<0?(g.pending?.until??g.end):Infinity})
 }
 if(q.rev===rev&&!dirty&&action==='read')return {now,rev}
 const {ids,...view}=room
 if(g&&(action==='join'||g.winner>=0||!q.rev||q.rev===1||action==='again')){
  view.history=[0,0]
  for(const m of scores)if(ids.includes(m.a)&&ids.includes(m.b))view.history[ids.indexOf(m.winner===0?m.a:m.b)]++
 }
 return {...view,me,code,rev,now,away}
}
function dispatch(raw,key,now,invite){
 try{return JSON.stringify(match(raw,key,now,invite))}
 catch(e){return JSON.stringify({error:/^[가-힣]/.test(e.message)?e.message:'게임 요청을 확인하세요.'})}
}
