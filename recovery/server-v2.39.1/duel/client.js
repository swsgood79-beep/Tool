const E=engine(),U=E.units,$=id=>document.getElementById(id),{clamp,ground,W,H}=E
const store={read(k,d){try{return JSON.parse(localStorage.getItem('gd1.'+k))??d}catch{return d}},save(k,v){try{localStorage.setItem('gd1.'+k,JSON.stringify(v))}catch{}}}
const art=new Image(),skins=[],tau=Math.PI*2
const ammoIcons=[['pulse','vacuum','rail'],['shell','drill','heavy'],['twin','scatter','guided'],['elbow','sync','beam']]
const paths={
 sound:'M3 9h4l6-5v16l-6-5H3zM16 8q4 4 0 8M19 5q6 7 0 14',
 guided:'M6 14L16 4l5-1-1 5-10 10zM6 14l-3 1 2-5 4-1M10 18l-1 3 5-2 1-4M3 21l3-3',
 help:'M22 12a10 10 0 1 0-20 0 10 10 0 0 0 20 0M9 9a3 3 0 1 1 4 2.8Q12 12 12 14M12 17v.2',
 cup:'M6 3h12v7a6 6 0 0 1-12 0zM6 5H2q0 7 4 7m12-7h4q0 7-4 7M12 16v5m-5 0h10',
 full:'M3 9V3h6m6 0h6v6m0 6v6h-6m-6 0H3v-6',
 play:'M6 3v18l14-9z',cpu:'M5 5h14v14H5zM9 9h6v6H9zM9 2v3m6-3v3M9 19v3m6-3v3M2 9h3m-3 6h3m14-6h3m-3 6h3',
 people:'M14 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0M3 21a7 6 0 0 1 14 0M17 5q6 3 0 7m1 3q4 1 4 6',
 globe:'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0M2 12h20M12 2q-8 10 0 20 8-10 0-20',
 pulse:'M7 13l9-9 5-1-1 5-9 9zM3 17l2-2m0 6 4-4m-1-5 4 4',
 vacuum:'M11 3A9 9 0 1 0 21 13M21 3l-9 9m2-9h7v7M15 14a4 4 0 1 1-5-6',
 rail:'M3 15L15 3m-9 15L21 3M9 21L21 9M16 3h5v5',shell:'M21 3Q10 2 6 13l5 5Q22 13 21 3M6 13l-3 1 7 7 1-3m1-12 6 6',
 drill:'M3 6L21 3l-3 18-4-9zM8 6l10 10M3 18l5-5m-2 8 4-4',heavy:'M12 2l2 6 6-4-3 7 5 2-6 2 3 6-7-4-6 4 2-6-6-2 5-3-3-6 6 4z',
 twin:'M3 12l9-9h4v4l-9 9zM8 17l9-9h4v4l-9 9z',scatter:'M4 19L18 5M9 19l12-8M4 14l8-11M18 3h3v3M18 15h3v3M4 3h3v3',
 elbow:'M3 6h15v15m-6-6 6 6 5-6M3 10h11v2',sync:'M2 9L15 3l5 2-3 5-13 6M4 20l14-6 3-5',
 beam:'M3 3h18v4H3zM6 9v10M12 9v13m6-13v10M4 17l2 3 2-3m8 0 2 3 2-3'
}
const icon=k=>'<svg viewBox="0 0 24 24" fill="'+(k==='play'?'currentColor':'none')+'" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" aria-hidden="true"><path d="'+paths[k]+'"/></svg>'
document.querySelectorAll('[data-icon]').forEach(b=>b.insertAdjacentHTML('afterbegin',icon(b.dataset.icon)))
let type=0,mode=0,game=null,room=null,delta=0,rev=0,busy=false,fetching=false,session=0,ending=false,toastTimer
let aim={},charge=0,motion=null,frameKey='',aiAt=0,choices=[],lastEmote=0
const offline=globalThis.location?.protocol==='file:'

const now=()=>Date.now()+delta, txt=(id,v)=>{const el=$(id);if(el.textContent!==String(v))el.textContent=v}
function toast(str){txt('toast',str);$('toast').hidden=false;clearTimeout(toastTimer);toastTimer=setTimeout(()=>$("toast").hidden=true,2600)}
function modal(title,str){if(charge)interruptInput();txt('dTitle',title);$('dBody').innerHTML=str;$('dialog').showModal()}
$('closeDialog').onclick=()=>$('dialog').close()
$('full').onclick=async()=>{try{if(document.fullscreenElement)await document.exitFullscreen();else await document.documentElement.requestFullscreen()}catch{toast('이 브라우저에서는 전체 화면을 지원하지 않습니다.')}}
function weapons(t){
 return U[t].guns.map((w,j)=>'<div class="weapon"><div class="symbol">'+icon(ammoIcons[t][j])+'</div><div><b><strong>'+['01','02','SS'][j]+'</strong>'+w.n+'</b><small>'+w.desc+'</small></div></div>').join('')
}
function select(t){
 type=t;const u=U[t]
 document.body.style.setProperty('--c',u.color)
 txt('model',u.id);txt('role',u.role)
 Array.from($('picker').children).forEach((b,j)=>b.setAttribute('aria-pressed',j===t))
 const entries=[
  ['체력',u.hp+' HP',u.hp/Math.max(...U.map(r=>r.hp))],
  ['이동력',u.move+' / 5',u.move/5],['공격력',u.attack+' / 5',u.attack/5],
  ['지형 파괴',u.terrain+' / 5',u.terrain/5],
  ['발사 각도',u.angle.join('°–')+'°',(u.angle[1]-u.angle[0])/90,u.angle[0]/90],
  ['턴 속도',u.tempo,Math.min(...U.map(r=>r.delay))/u.delay]
 ]
 $('stats').innerHTML=entries.map(([name,value,ratio,offset=0])=>
  '<div class="specLine"><span>'+name+'</span><i><u style="left:'+offset*100+'%;width:'+ratio*100+'%"></u></i><b>'+value+'</b></div>').join('')
 backdrop=null
}
function detail(t){
 modal(U[t].id+' · '+U[t].role,'<p>'+U[t].full+'</p><h3>고유 패시브</h3><ul>'+U[t].skills.map(x=>'<li>'+x+'</li>').join('')+'</ul><div class="loadout border">'+weapons(t)+'</div>'+(game?'':'<h3>내 기체 이미지</h3><p class="small">같은 구도의 원본 그림을 지정하면 이 브라우저에만 적용됩니다. 흰 배경은 외곽부터 제거됩니다.</p><input type="file" class="wide" accept="image/png,image/jpeg,image/webp" id="skin"><button id="resetSkin">기본 그림 복원</button>'))
 if(!game){
  $('skin').onchange=async e=>{
   let file=e.target.files[0];if(!file)return
   try{
    const img=await createImageBitmap(file),a=document.createElement('canvas')
    a.width=820;a.height=Math.round(820*img.height/img.width)
    if(a.height>1350||a.height<230)throw Error()
    const c=a.getContext('2d');c.drawImage(img,0,0,a.width,a.height)
    const {width:w,height:h}=a,data=c.getImageData(0,0,w,h),d=data.data,queue=[0],seen=new Uint8Array(w*h)
    for(let n=0;n<queue.length;n++){
     let j=queue[n],k=j*4;if(seen[j])continue;seen[j]=1
     if(d[k+3]&&Math.min(d[k],d[k+1],d[k+2])<226)continue
     d[k+3]=0
     if(j%w)queue.push(j-1);if(j%w<w-1)queue.push(j+1);if(j>=w)queue.push(j-w);if(j<w*(h-1))queue.push(j+w)
    }
    let l=w,r=0,b=0,top=h
    for(let j=0;j<w*h;j++)if(d[j*4+3]>100){l=Math.min(l,j%w);r=Math.max(r,j%w);b=Math.max(b,j/w|0);top=Math.min(top,j/w|0)}
    c.putImageData(data,0,0)
    let out=document.createElement('canvas');out.width=792;out.height=528
    out.getContext('2d').drawImage(a,l,top,r-l+1,b-top+1,72,24,672,468)
    setSkin(t,out.toDataURL('image/webp',.96));$('dialog').close()
   }catch{alert('이미지를 읽지 못했습니다. 가로형 기체 이미지를 선택해 주세요.')}
  }
  $('resetSkin').onclick=()=>{setSkin(t,null);$('dialog').close()}
 }
}
$('passive').onclick=()=>detail(type)
$('info').onclick=()=>detail(game.players[game.side].type)
$('guide').onclick=()=>modal('조작법','<h3>이동과 조준</h3><p>◀ ▶ 또는 A / D로 이동합니다. ⇄ 또는 F로 방향을 바꾸고 ↑ ↓로 각도를 조절합니다. W / S로 파워를 조절합니다. 각도와 파워는 조작판에서 조절하세요. ± 버튼은 한 칸씩 조절하며 길게 누를 수도 있습니다. 기체 위 막대는 남은 체력이고, 이동 버튼 위 막대는 남은 이동량입니다. </p><h3>화면 이동</h3><p>전장을 한 손가락이나 마우스로 끌어 둘러보세요. 두 손가락을 벌리거나 모으면 확대·축소됩니다. PC에서는 마우스 휠을 쓰세요. 상단 미니맵을 누르면 해당 위치로 이동합니다. 노란 선은 예상 탄착점입니다. ‘내 위치’는 내 기체로, ‘전체 보기’는 전장 전체로 돌아갑니다. 발사하면 포탄을 따라간 뒤 내 기체로 돌아옵니다. MR-S의 급강하는 발사 버튼이나 스페이스로, SS 위치 지정은 전장을 짧게 눌러 조절하세요.</p><p>금색 눈금은 직전 발사 설정입니다. 점선과 원은 예상 경로와 첫 충돌 지점입니다. 산탄은 분열 지점을 표시하고 연발탄은 대표 경로를 보여줍니다. 연막 안에서는 더 짧아집니다.</p><h3>발사와 SS</h3><p>1, 2, 3으로 무기를 고르세요. 파워를 정한 뒤 발사 버튼이나 스페이스를 짧게 누르세요. 파워 막대를 누르거나 끌면 분홍색 기준선이 생깁니다. 같은 위치를 다시 누르면 지워집니다. 파워 막대나 발사 버튼, 스페이스를 길게 누르면 파워가 1%부터 약 5초간 차오릅니다. 원하는 눈금에 맞춰 손을 떼세요. 100%에서는 그대로 유지됩니다. SS는 사용 뒤 자기 차례 세 번을 쉬면 다시 쓸 수 있습니다.</p><h3>승리 조건</h3><p>상대를 낙사시키거나 체력을 모두 깎으면 승리합니다. 한 턴은 45초입니다. 시간 안에 발사하지 않으면 상대에게 차례가 넘어갑니다. 내 차례에 10초가 남으면 매초 경고음이 울리고 마지막 3초에는 두 번씩 울립니다. 소리 설정의 효과음으로 음량을 조절하세요. 누적 딜레이가 짧은 기체는 최대 두 번까지 연속으로 공격합니다. 장판은 턴 시작 시 피해를 주거나 조준과 이동을 방해합니다.</p><p>기체별 특수 조작은 패시브 또는 기체 정보에서 확인하세요. 도움말을 보는 동안에도 시간은 흐릅니다.</p>')
const box=(c,x,y,w,h,color)=>{c.fillStyle=color;c.fillRect(x,y,w,h)}
function line(c,x,y,X,Y,color,w=1){c.beginPath();c.strokeStyle=color;c.lineWidth=w;c.moveTo(x,y);c.lineTo(X,Y);c.stroke()}
function oval(c,x,y,w,h,color,stroke=0){
 c.beginPath();c.ellipse(x,y,w,h,0,0,tau)
 if(stroke){c.lineWidth=stroke;c.strokeStyle=color;c.stroke()}else{c.fillStyle=color;c.fill()}
}
function glow(c,x,y,r,color,strength=1){
 const g=c.createRadialGradient(x,y,0,x,y,r);g.addColorStop(0,color);g.addColorStop(1,color.slice(0,7)+'00')
 c.save();c.globalAlpha*=strength;box(c,x-r,y-r,r*2,r*2,g);c.restore()
}
function grad(c,h,...colors){let g=c.createLinearGradient(0,0,0,h);colors.forEach((v,i)=>g.addColorStop(i/(colors.length-1),v));return g}
function label(c,str,x,y,col,size=16,align='center',maxWidth=4096){c.font='bold '+size+'px Arial, sans-serif';c.fillStyle=col;c.textAlign=align;c.fillText(str,x,y,maxWidth)}
function imagePart(c,t){
 if(skins[t]?.naturalWidth)c.drawImage(skins[t],0,0,330,220)
 else if(art.naturalWidth)c.drawImage(art,t%2*768,Math.floor(t/2)*512,768,512,0,0,330,220)
}
function setSkin(t,url){
 store.save('skin'+t,url)
 if(!url){skins[t]=null;thumb(t);return}
 const sk=new Image();skins[t]=sk;sk.onload=()=>thumb(t);sk.src=url
}
function thumb(t){
 const a=$('picker').children[t].children[0],c=a.getContext('2d')
 c.clearRect(0,0,330,220);imagePart(c,t)
}
function robot(c,t,x,y,width,face,time,slide=0,charging=0,roll=0,tilt=0,ghost=false){
 const col=U[t].color,hover=t===0?Math.sin(time/250)*5:0
 c.save();c.translate(x,y);c.rotate(tilt);c.scale(-face*width/330,width/330)
 c.translate(-165,-[194,207,204,207][t]+hover)
 if(t===0)for(let a of [85,158,231]){
  glow(c,a,202-(a-85)/9,23,col,.48)
  oval(c,a,202-(a-85)/9,16,2.3,col)
 }
 if(ghost)c.globalAlpha*=.46
 const turret=()=>{c.beginPath();c.moveTo(0,0);c.lineTo(217,0);c.lineTo(217,99);c.lineTo(204,126);c.lineTo(105,138);c.lineTo(0,112);c.closePath()}
 if((!slide||Math.abs(slide)<.2)&&!ghost&&!(roll&&t===3))imagePart(c,t)
 else{
  if(!ghost){
   c.save();turret();c.rect(-5,-5,345,t===3&&roll?182:235);c.clip('evenodd');imagePart(c,t);c.restore()
   if(slide){line(c,105,136,204,125,'#263444',9);line(c,105,134,204,123,'#a7b7c8',4)}
  }
  c.save();c.translate(-slide,slide*.1);turret();c.clip();imagePart(c,t);c.restore()
  if(t===3&&roll)for(let k=0;k<4;k++){
   c.save();c.beginPath();c.rect([0,90,171,234][k],177,[90,81,63,96][k],50);c.clip()
   c.translate(Math.sin(roll+k*3)*3,-Math.max(0,Math.cos(roll+k*3))*8);imagePart(c,t);c.restore()
  }
 }
 if(roll&&t===2)for(let [x,y] of [[94,195],[131,189],[227,181],[262,177]]){
  c.save();c.translate(x,y);c.rotate(-face*roll);for(let k=0;k<3;k++){c.rotate(tau/3);line(c,3,0,10,0,'#ddff74',2.5)}c.restore()
 }
 if(roll&&t===1)for(let [x,y] of [[78,200],[210,186]])for(let k=0;k<8;k++){
  let off=(k*9+roll*6)%72;line(c,x+off,y-off*.11,x+off+3,y-off*.11+5,'#a9b4bf',2.4)
 }
 if(charging){
  const bx=[289,283,283,292][t],by=[86,103,104,92][t]
  glow(c,bx,by,29,U[t].lamp,.6+Math.sin(time/55)*.35);oval(c,bx,by,4.5,4.5,Math.sin(time/55)>0?'white':U[t].lamp)
  for(let a of t<2?[[61,45]]:[[67,37],[57,63]]){
   glow(c,a[0]-slide,a[1]+slide*.1,14+24*charging,col,.95);oval(c,a[0]-slide,a[1]+slide*.1,4+charging*3,6+charging*4,'white')
  }
 }
 c.restore()
}
let backdrop=null
function hangar(c,t){
 const col=U[t].color
 box(c,0,0,660,400,grad(c,400,'#081623','#20394b','#122638','#070f19'))
 glow(c,332,185,330,col,.23)
 for(let x=0;x<670;x+=33)line(c,x,0,x,320,'#b5eeff0c')
 for(let y=0;y<316;y+=32)line(c,0,y,670,y,'#b5eeff0c')
 for(let i=0;i<2;i++){
  c.save();if(i){c.translate(660,0);c.scale(-1,1)}
  for(let x=-7;x<300;x+=28){
   let y=166+Math.sin(x*81)*42
   box(c,x,y,27,330-y,'#0a1e2a72')
   for(let j=0;j<5;j++)box(c,x+3,y+8+j*7,17,2,j%2?'#6ccada31':'#8ac7ff18')
  }
  for(let x of [0,38,106]){
   box(c,x-17,0,29,315,'#0b192674');box(c,x+7,0,3,315,'#6595ae2b')
   for(let j=0;j<5;j++)line(c,x-15,j*67,x+9,j*67+67,'#0c1b27a1',4)
  }
  for(let j=0;j<4;j++)line(c,8+j*26,60,76+j*26,0,'#0a152291',9)
  line(c,18,160,18,255,col+'93',3);line(c,25,170,25,255,col+'42',1)
  for(let y of [262,278,288])line(c,0,y,330,y,'#0b1928',6)
  for(let j=0;j<11;j++)line(c,j*32,262,j*32,307,'#112332',3)
  c.restore()
 }
 for(let r of [142,155,174,179]){
  c.setLineDash(r===155?[2,6]:r===179?[67,22]:[])
  oval(c,330,192,r,r,col+(r===155?'7f':'3a'),r===155?7:1.6)
 }
 c.setLineDash([])
 box(c,0,302,660,98,grad(c,400,'#0a1c28','#182e40','#09141f'))
 for(let j=-16;j<=16;j++)line(c,330+j*24,302,330+j*62,400,col+'25')
 for(let y of [306,315,333,361,398])line(c,0,y,660,y,col+'20')
 oval(c,330,337,256,38,'#030a11')
 oval(c,330,327,247,36,'#22394b')
 oval(c,330,323,245,35,col,3)
 oval(c,330,318,246,35,'#0d1e2b')
 oval(c,330,318,224,29,'#233c4f')
 oval(c,330,318,209,26,col+'8c',1.5)
 oval(c,330,318,192,22,'#0d2131')
 for(let i=0;i<64;i++){
  const a=tau*i/64;line(c,330+226*Math.cos(a),318+30*Math.sin(a),330+240*Math.cos(a),318+33*Math.sin(a),i%4?'#38556b':col,2)
 }
}
function hero(time){
 if(!backdrop){backdrop=document.createElement('canvas');backdrop.width=1320;backdrop.height=800;let c=backdrop.getContext('2d');c.scale(2,2);hangar(c,type)}
 let c=$('hero').getContext('2d')
 c.drawImage(backdrop,0,0);c.save();c.scale(2,2)
 let col=U[type].color
 for(let k=0;k<32;k++)oval(c,55+k*87%546,302-((time/47+k*51)%268),1,1,col+'82')
 oval(c,334,320,165,17,'#020912b0')
 robot(c,type,330,324,427,-1,time)
 c.restore()
}
U.forEach((u,i)=>{
 const b=document.createElement('button');b.className='card';b.style.setProperty('--t',u.color)
 b.innerHTML='<canvas width="330" height="220"></canvas><b>'+u.id+'</b>';b.onclick=()=>{select(i);mix.play('click')};$('picker').append(b)
 $('rival').add(new Option(u.id,i))
 let url=store.read('skin'+i,null);if(url)setSkin(i,url)
})
art.onload=()=>U.forEach((u,i)=>thumb(i));art.src=atlasURL
E.maps.forEach((n,i)=>$('map').add(new Option(n,i)))
$('rival').value=1;select(0)
$('shuffle').onclick=()=>{
 const next=(type+1+Math.floor(Math.random()*(U.length-1)))%U.length
 select(next);mix.play('click')
}
// Layers of the arena are independent from the collision heightfield.
const palettes=[
 ['#205487','#75c8da','#ffdb9d','#477e91','#285269','#72ffdf'],
 ['#171a49','#926497','#ffb571','#654c7a','#37385c','#ffbe71'],
 ['#542f54','#ea7151','#ffcf83','#aa5351','#502f48','#ffac55'],
 ['#172446','#245483','#8bd0d1','#265376','#142d50','#99efff'],
 ['#372c65','#8672b8','#f8b7b7','#63598c','#332e5c','#e497ff']]
let sky=null
function scenery(map){
 const a=document.createElement('canvas');a.width=1920;a.height=960
 const c=a.getContext('2d');c.scale(2,2)
 let [top,mid,low,far,near,light]=palettes[map]
 box(c,0,0,960,480,grad(c,480,top,mid,low,near))
 glow(c,684,143,175,'#fff2be',.65);oval(c,684,143,49,49,map===3?'#d5ffff':'#fff3c9')
 for(let j=0;j<22;j++){
  const y=45+j*119%210,x=j*193%990
  oval(c,x,y,55+j%3*28,3+j%6,'#fffdf82b')
 }
 for(let k=0;k<2;k++)for(let j=0;j<37;j++){
  let x=j*29,y=237+k*65+Math.sin(j*1.877+map)*21+Math.sin(j*.37)*34
  box(c,x,y,31,480-y,k?near+'95':far+'99')
  if(j%4===1){box(c,x+9,y-21,14,23,far);box(c,x+14,y-45,2,25,far)}
  for(let i=0;i<7;i++)box(c,x+4,y+i*10+4,12+j%4*3,3,i%3?'#ffecae57':'#a5deed40')
 }
 function crane(x,y,size){
  c.save();c.translate(x,y);c.scale(size,size)
  for(let dx of [0,20])line(c,dx,0,dx,310,near,5)
  for(let j=0;j<12;j++)line(c,j%2*20,j*25,20-j%2*20,(j+1)*25,near,3)
  for(let dy of [0,15])line(c,-62,dy,179,dy,near,4)
  for(let j=0;j<16;j++)line(c,-62+j*15,15*(j%2),-47+j*15,15-15*(j%2),near,2)
  line(c,-55,0,10,-45,near,3);line(c,10,-45,165,0,near,3);line(c,10,-45,10,0,near,4)
  box(c,-59,15,33,24,near);box(c,23,-13,25,28,near);box(c,29,-9,15,8,light)
  for(let x of [140,150])line(c,x,15,x,93,near,1.7)
  box(c,138,89,15,8,near);box(c,141,95,8,9,near);glow(c,10,-46,9,'#ff9965')
  c.restore()
 }
 if(map===0||map===1){crane(67+map*19,122,.81);crane(570-map*14,211,.55)}
 if(map===3){
  for(let x of [147,730]){
   box(c,x,103,23,290,near);box(c,x+8,63,7,57,near)
   for(let k=-8;k<=8;k++)line(c,x+12,109,x+k*34,245,near,1.5)
  }
  box(c,0,242,960,10,near)
 }
 if(map===2)for(let x of [120,410,660]){
  for(let j=0;j<10;j++)box(c,x+j*3,272-j*11,104-j*6,13,near)
  glow(c,x+52,165,67,'#ff813b',.9);box(c,x+24,158,56,6,'#ffd470')
 }
 if(map===4)for(let k=0;k<7;k++)cog(c,80+k*144,260+38*Math.sin(k),76+k%3*25,k,near,far)
 for(let i=0;i<3;i++){
  let x=800+56*i,y=190-i*36
  box(c,x,y,34,345,near);box(c,x+4,y,6,345,far)
  for(let k=0;k<4;k++)box(c,x-3,y+8+k*14,40,6,k%2?far:near)
  for(let k=0;k<6;k++)oval(c,x+16+k*10,y-13-k*8,14+k*4,9+k*2,'#fff8f536')
 }
 for(let y of [295,305])line(c,0,y,960,y,near,3)
 for(let x=0;x<960;x+=32)line(c,x,295,x+20,319,near,2)
 box(c,0,319,960,5,near);box(c,0,324,960,160,near+'93')
 for(let x=0;x<960;x+=80){box(c,x,330,43,5,light);box(c,x+2,349,17,130,near)}
 return a
}
let deck=null,deckKey=""
function terrain(c,s,time){
 const m=game.map,light=palettes[m][5],rim=['#588da2','#cd633b','#ab4d36','#56779a','#907182'][m]
 const panel=['#294259','#4f3b4a','#603c45','#2f4766','#3e384c'][m]
 function border(c,delta){
  c.beginPath()
  s.land.forEach((y,i)=>c.lineTo(4*i,y+delta))
 }
 // Gaps remain open. The illuminated lower edge is the elimination plane.
 if(m===2){
  for(let k=0;k<W/42+2;k++)glow(c,k*42,H-15+12*Math.sin(k+time/410),116,'#ff571a',.89)
  box(c,0,H-27,W,32,'#ff952c')
  for(let j=0;j<65;j++)oval(c,j*71%W,H-30-((time/11+j*51)%145),3,6,'#ffcd53aa')
 }
 // Only terrain damage changes the deck. Keep lava and status fields animated.
 const key=m+'|'+s.land.join(',')+'|'+s.blocks.map(b=>b.x+':'+b.y).join(',')
 if(deckKey!==key){
  if(!deck){deck=document.createElement('canvas');deck.width=1920;deck.height=960}
  const pen=deck.getContext('2d')
  pen.setTransform(1920/W,0,0,960/H,0,0);pen.clearRect(0,0,W,H)
  paint(pen);deckKey=key
 }
 c.drawImage(deck,0,0,W,H)
 function paint(c){
 c.save();border(c,0);c.lineTo(W,H+3);c.lineTo(0,H+3);c.closePath();c.clip()
 box(c,0,0,W,H,'#0e1929')
 for(let j=0;j<W/42;j++){
  let x=j*42,y=ground(s,x+21)
  box(c,x,y+4,40,420,panel)
  box(c,x+3,y+28,33,293,'#132336')
  box(c,x+6,y+33,4,260,rim)
  for(let k=0;k<16;k++)line(c,x+15,y+37+k*9,x+32,y+37+k*9,panel,3)
  if(j%4===1)box(c,x+8,y+28,22,4,light)
 }
 if(m===1){
  for(let j=0;j<7;j++)for(let k=0;k<W/164+1;k++){
   let x=k*164-(j%2)*62,y=H-560+j*89
   let color=['#416680','#964331','#9d6637','#28445c'][(j*8+k*7)%4]
   box(c,x,y,161,85,color)
   for(let a=0;a<13;a++)box(c,x+9+a*12,y+6,6,74,'#10192455')
   box(c,x+15,y+16,32,13,'#eddbbb');box(c,x+19,y+21,23,3,color)
   line(c,x,y,x+161,y,'#f3cc916b',4)
  }
 }
 if(m===4||m===2){
  for(let k=0;k<105;k++){
   let x=(k*373)%W,y=ground(s,x)+75+(k*677%212)
   cog(c,x,y,20+k%5*11,k,'#141e2a',rim)
  }
 }
 if(m===3){
  for(let j=0;j<W/117;j++)for(let k=0;k<12;k++){
   let x=j*117,y=H-510+k*45
   box(c,x,y,112,42,'#162c4b');box(c,x+6,y+3,99,33,'#285678')
   box(c,x+8,y+4,96,7,(j+k*4)%7?'#367298':'#95ebff')
   box(c,x+54,y,6,42,'#14253b')
  }
 }
 for(let [dy,color,w] of [[15,'#0a1623',31],[9,rim,17],[9,'#273748',11],[0,light,6]]){
  border(c,dy);c.lineWidth=w;c.strokeStyle=color;c.stroke()
 }
 c.setLineDash([14,13]);border(c,9);c.strokeStyle='#ffc24f';c.lineWidth=7;c.stroke();c.restore()
 for(let o of s.blocks){
  let {x,y}=o
  if(m===0||m===1)line(c,x+26,0,x+26,y,'#12293989',2)
  box(c,x,y,52,26,'#091420');box(c,x+2,y+3,48,19,rim)
  line(c,x+2,y+2,x+50,y+2,light,4)
  for(let i=0;i<4;i++)line(c,x+7+11*i,y+18,x+14+11*i,y+8,'#142438',5)
  box(c,x+3,y+21,46,3,'#ffd260')
 }
 }
 for(let f of s.fields){
  let [n,col]=E.zones[f.k],y=ground(s,f.x)
  if(y>H-5)continue
  glow(c,f.x,y-10,69,col,.54)
  for(let j=0;j<18;j++){
   let x=f.x-f.r+j*6.4,a=(j*.21+time/1260)%1
   oval(c,x,ground(s,x)-a*61,4+a*5,5+a*7,col+'80')
  }
  box(c,f.x-33,y+20,66,32,'#07192b');label(c,n,f.x,y+44,col,21)
 }
}
function cog(c,x,y,r,angle,main,rim){
 c.save();c.translate(x,y);c.rotate(angle)
 for(let k=0;k<12;k++){c.rotate(tau/12);box(c,-r*.13,-r,r*.26,r*.27,main)}
 oval(c,0,0,r*.83,r*.83,main);oval(c,0,0,r*.65,r*.65,rim,3);oval(c,0,0,r*.25,r*.25,rim)
 for(let k=0;k<6;k++){c.rotate(tau/6);box(c,-.05*r,0,.1*r,r*.66,rim)}
 c.restore()
}
const followZoom=W/1680
const radarRect={x:672,y:24,w:576,h:79}
let cam={x:0,y:0,z:1},camTime=0,viewMode='follow',trackedShot='',radarVisible=false
const contacts=new Map()
let gesture=null
function clearGesture(){
 contacts.clear();gesture=null
 $('world').classList.remove('panning')
}
function view(mode){
 viewMode=mode
 txt('camera',mode==='full'?'자동 추적':'전체 보기')
}
function homePlayer(){
 const me=mode===0?0:mode===2&&room?.me>=0?room.me:game.side
 return game.players[me]
}
function setView(x,y,z){
 cam={x:clamp(x,0,W-W/z),y:clamp(y,0,H-H/z),z}
}
function locate(){
 clearGesture()
 const p=homePlayer()
 view('follow')
 setView(p.x-W/(2*followZoom),H-H/followZoom,followZoom)
}
function camera(c,time,anim,shots,ms,p,beam){
 const f=1-Math.exp(-Math.min(100,Math.abs(time-camTime))/92)
 camTime=time
 if(viewMode==='full')setView(0,0,1)
 else if(viewMode==='follow'){
  let z=followZoom,cx=p.x,cy=H-H/(2*z)
  const live=shots.filter(v=>ms>=v.from&&ms<=v.until)
  if(beam&&anim){
   z=1;cx=W/2;cy=H/2
  }else if(live.length){
   const a=live[Math.floor(live.length/2)],k=clamp(Math.floor((ms-a.from)*.06),0,a.path.length-1)
   ;[cx,cy]=a.path[k]
   z=followZoom*1.32
  }else if(anim&&shots.length&&ms>=Math.max(...shots.map(a=>a.until))){
   const a=shots.reduce((a,b)=>a.until>b.until?a:b)
   cx=a.x;cy=a.y-90;z=followZoom*1.42
  }else if(!anim){
   cx=homePlayer().x
  }
  cam.z+=(z-cam.z)*f
  const w=W/cam.z,h=H/cam.z
  cam.x=clamp(cam.x+(clamp(cx-w/2,0,W-w)-cam.x)*f,0,W-w)
  // High-angle shells may pass above the map. Only automatic tracking follows them there.
  cam.y=Math.min(H-h,cam.y+(Math.min(cy-h/2,H-h)-cam.y)*f)
 }
 const scale=1920*cam.z/W
 c.scale(scale,scale);c.translate(-cam.x,-cam.y)
 if(cam.y<0)box(c,0,cam.y-5,W,10-cam.y,palettes[game.map][0])
 c.drawImage(sky,0,0,W,H)
}
function burst(c,x,y,r,col,a,vac=false){
 if(a<0||a>1)return
 c.save();c.globalAlpha=1-a;glow(c,x,y,r*1.45,col,.88)
 oval(c,x,y,Math.max(1,r*(vac?1-a:Math.sqrt(a))),r*.7*(vac?1-a:Math.sqrt(a)),col,5-4*a)
 for(let i=0;i<22;i++){
  let k=i*2.4,d=r*(.35+i%5*.2)*(vac?1-a:Math.pow(a,.62))
  let X=x+Math.cos(k)*d,Y=y+Math.sin(k)*d+35*a*a
  line(c,X,Y,X+Math.cos(k)*9,Y+Math.sin(k)*9,i%3?col:'#ffffff',3)
 }
 if(!vac)oval(c,x,y,r*.49*(1-a),r*.49*(1-a),'#fff9e7')
 c.restore()
}
function projectile(c,z,time,col,w){
 const age=time-z.from,a=Math.floor(age*.06)
 if(age<0)return
 let k=Math.min(a,z.path.length-1),[x,y]=z.path[k]
 if(age+z.from<=z.until+22){
  flight(c,z,k,x,y,col,age)
  if(y<cam.y){label(c,'▼',x,cam.y+45,col,27)}
  if(z.entry!=null&&k>z.path.length-23){
   line(c,x,z.entry,x,y,col,9);burst(c,x,z.entry,23,'#ffcf56',(k-z.path.length+22)/22)
  }
 }
 if(!z.out)burst(c,z.x,z.y,z.apex?27:w.r,z.kind==='vacuum'?col:z.kind==='heavy'?'#ff8a27':col,(time-z.until)/600,z.kind==='vacuum')
}
// A screen-space strip covers the full arena even when following a shot.
function radar(c,s,side,landing){
 const {w,h,x,y}=radarRect,sx=n=>x+n*w/W
 c.save()
 box(c,x-6,y-6,w+12,h+12,'#071625da')
 const sy=n=>y+h-clamp((H-n)/660,0,1)*h
 c.beginPath();c.moveTo(x,y+h)
 for(let j=0;j<s.land.length;j+=2)c.lineTo(sx(j*4),sy(s.land[j]))
 c.lineTo(x+w,y+h);c.closePath();c.fillStyle='#476580';c.fill()
 for(const b of s.blocks)box(c,sx(b.x),sy(b.y),52*w/W,4,'#89a6bd')
 c.strokeStyle='#c9f6ffd9';c.lineWidth=3;c.strokeRect(sx(cam.x),y,w/cam.z,h)
 for(const [j,p] of s.players.entries()){
  const px=sx(p.x),py=sy(ground(s,p.x))-9
  oval(c,px,py,11,11,'#071625');oval(c,px,py,8,8,j?'#ff9c47':'#63f5ff')
  if(j===side)label(c,'▼',px,py-12,'#fff',18)
 }
 if(landing!=null){
  const px=sx(landing)
  line(c,px,y+2,px,y+h-2,'#ffdc59',4)
 }
 c.restore()
}
function drawWorld(time){
 const s=launching?.copy||game,c=$('world').getContext('2d'),l=s.last,pend=s.pending
 if(launching){
  const impact=pend?pend.until:l.at+Math.min(...l.shots.map(z=>z.until))
  time=Math.min(time,launching.at+160,impact-1)
 }
 const anim=l&&time<s.start
 const displayed=anim?l.before:s,side=anim?l.i:s.side,p=displayed.players[side],u=U[p.type],q=anim?l.q:pend?pend.q:aim
 const ms=anim?time-l.at:pend?time-pend.at:0,ended=anim&&ms>=l.duration,a=ended?clamp((ms-l.duration)/390,0,1):0
 const shots=anim?l.shots:pend?[{...pend.z,kind:"elbow",from:0,until:pend.until-pend.at}]:[]
 if(shots.length&&!launching)mix.shot(anim?l.at:pend.at,ms,shots,q.gun===2)
 if(!sky)sky=scenery(s.map)
 // Pending elbow, predicted and confirmed shots share the firing turn.
 const shot=shots.length?side+'/' +(pend?s.turn:s.turn-1):''
 if(shot&&shot!==trackedShot){clearGesture();view('follow')}
 trackedShot=shot
 c.save();camera(c,time,anim,shots,ms,p,p.type===3&&q.gun===2)
 let shake=0
 for(const z of shots)if(!z.out&&ms>=z.until&&ms<z.until+235)shake=(1-(ms-z.until)/235)*(q.gun===2?7:3)
 c.translate(shake*Math.sin(ms),shake*Math.cos(ms*.38))
 for(let j=0;j<45;j++){
  let x=((j*277+time*(anim?l.wind:s.wind)*.011)%W+W)%W
  line(c,x,cam.y+67+j*73%405,x+12,cam.y+67+j*73%405,'#ffffff60',1.4)
 }
 terrain(c,ended?s:displayed,time)
 let landing=null
 const beam=p.type===3&&q.gun===2
 if(beam){
  const x=q.target,y=ground(displayed,x)
  box(c,x-66,64,132,y-64,'#e497ff36');line(c,x,67,x,y,u.color,2);oval(c,x,y,66,10,u.color,3)
  if(anim){
   for(let d of [0,12]){line(c,x-95,53+d,x+95,53+d,'#874eff',6);line(c,x-95,53+d,x+95,53+d,'#fff',1)}
   let k=x+clamp((ms-660)/215-1.5,-2.2,2.2)*34
   box(c,k-14,45,28,29,'#ba79ff');glow(c,k,73,43,'#f1cbff')
  }
 }else if(!anim&&!pend&&canPlay()){
  const z=E.preview(s,aim)
  const smoke=E.status(s,p).includes('smoke')
  let limit=smoke?15:z.path.length
  if(!smoke&&!z.out){
   landing=z.x
   const r=23+3*Math.sin(time/135)
   oval(c,z.x,z.y,r,r,'#071d31',7);oval(c,z.x,z.y,r,r,'#ffea87',4)
   for(let d of [-1,1]){
    line(c,z.x+16*d,z.y,z.x+33*d,z.y,'#fff5bd',4)
    line(c,z.x,z.y+16*d,z.x,z.y+33*d,'#fff5bd',4)
   }
  }
  for(let k=0;k<Math.min(limit,z.path.length);k+=3){
   const [x,y]=z.path[k];oval(c,x,y,5.2,5.2,'#0830409c');oval(c,x,y,3.3,3.3,'#fff')
  }
 }
 displayed.players.forEach((v,j)=>{
  let active=j===side,t=v.type,x=v.x,y=ground(displayed,v.x),moving=motion&&motion.i===j&&time<motion.until
  if(moving){const f=clamp((motion.until-time)/200,0,1);x+=(motion.x-x)*f;y=ground(displayed,x)}
  let to=s.players[j]
  if(ended){x+=(to.x-x)*a;y+=(ground(s,to.x)-y)*a;if(!to.hp&&s.reason==='낙사')y+=a*150}
  let face=active?q.dir:Math.sign(p.x-x)||-1
  const col=U[t].color
  let recoil=0,charging=active&&charge?aim.power/100:0
  if(active&&(anim||pend)){
   if(q.gun===2&&ms<575){recoil=-48*Math.sin(ms/575*Math.PI);charging=1}
   if(q.gun===2&&t===2&&ms>560&&ms<1500)recoil=Math.sin(ms/48)*46
   for(let z of shots)if(ms>=z.from&&ms<z.from+205&&z.kind!=='pellet'){
    recoil-=25*Math.sin((ms-z.from)/205*Math.PI)
    if(z.kind!=='beam')glow(c,...z.path[0],43,col,1-(ms-z.from)/205)
   }
  }
  if(!anim&&!pend&&active&&t===0)recoil+=q.shift*3
  else if(t===0)recoil+=v.shift*3
  oval(c,x,y+2,49,6,'#0514249e')
  const tilt=clamp(Math.atan(E.slope(displayed,v))*(t===1?.35:t===0?.15:.67),-.45,.45)
  robot(c,t,x,y,153,face,time,recoil,charging,moving?time/33:0,tilt)
  if(active&&t===3&&q.gun===1){
   glow(c,x-face*56,y-46,47,col,.75);robot(c,t,x-face*56,y,153,face,time,recoil,0,0,tilt,true)
  }
  if(!ended){
   const onlineName=mode===2&&v.name
   const hw=onlineName?88:68,bx=clamp(x,hw,W-hw)
   box(c,bx-hw,y-136,hw*2,32,'#071625eb')
   label(c,onlineName||(j?'P2  ':'P1  ')+U[t].id,bx,y-112,active?'#fff':col,onlineName?24:21,'center',hw*2-8)
   const health=clamp(v.hp/U[t].hp,0,1)
   box(c,bx-hw,y-104,hw*2,13,'#051322')
   box(c,bx-hw+3,y-102,(hw*2-6)*health,9,health<=.25?'#ff5263':health<=.5?'#ffc04b':'#5bffb0')
   if(active){
    let y1=y-147+3*Math.sin(time/180);label(c,'▼',x,y1,col,26)
    if(!anim&&!pend){
     if(canPlay()&&!beam){
      const X=x+face*12,Y=y-44,rad=q.angle*Math.PI/180
      line(c,X+face*74,Y,X+face*128,Y,'#ffffffaf',3)
      for(let j=0;j<=q.angle;j+=4)oval(c,X+face*103*Math.cos(j*Math.PI/180),Y-103*Math.sin(j*Math.PI/180),3,3,'#ffe675')
      line(c,X+face*71*Math.cos(rad),Y-71*Math.sin(rad),X+face*130*Math.cos(rad),Y-130*Math.sin(rad),'#ffe575',4)
      const px=clamp(x-face*143,58,W-58)
      box(c,px-53,y-116,106,68,'#061829dd')
      label(c,q.angle+'°',px,y-87,'#91f2ff',28);label(c,q.power+'%',px,y-57,'#ffdc6a',27)
     }
    }
   }
  }else if(v.hp!==to.hp){
   let py=Math.min(H-46,y-119-a*32)
   label(c,'−'+(v.hp-to.hp),x+2,py+2,'#66182a',42)
   label(c,'−'+(v.hp-to.hp),x,py,'#fff2a1',42)
   if(!to.hp)burst(c,x,y-30,91,'#ff7938',a)
  }
 })
 for(let z of shots)projectile(c,z,ms,u.color,u.guns[q.gun])
 c.restore()
 radarVisible=cam.z>1.04
 if(radarVisible)radar(c,ended?s:displayed,side,landing)
}
const touch=()=>!!globalThis.matchMedia?.('(pointer:coarse)').matches
const rotated=()=>touch()&&document.body.classList.contains('autoTurn')&&matchMedia('(orientation:portrait)').matches
let requestedFull=false,landscapeEpoch=0
async function landscape(){
 if(!touch())return
 const epoch=++landscapeEpoch
 document.body.classList.add('autoTurn')
 try{
  if(!document.fullscreenElement&&document.documentElement.requestFullscreen){
   await document.documentElement.requestFullscreen()
   requestedFull=true
   if(epoch!==landscapeEpoch){releaseLandscape();return}
  }
 }catch{}
 try{
  await screen.orientation?.lock?.('landscape')
  if(epoch!==landscapeEpoch)screen.orientation?.unlock?.()
 }catch{}
}
function releaseLandscape(){
 landscapeEpoch++
 if(!touch()&&!requestedFull)return
 document.body.classList.remove('autoTurn')
 try{screen.orientation?.unlock?.()}catch{}
 if(requestedFull&&document.fullscreenElement)document.exitFullscreen().catch(()=>{})
 requestedFull=false
}
$('rotate').onclick=releaseLandscape

function modeSet(n){
 $('levelLabel').hidden=n!==0;mode=n;Array.from($('modes').children).forEach((b,i)=>b.classList.toggle('on',i===n))
 $('joinRow').hidden=$('nickLabel').hidden=n!==2;$('rivalLabel').hidden=n===2
 txt('go',n===2?'방 만들기':'대전 시작');txt('rivalTitle',n===1?'2P 기체':'상대 기체')
 $('rejoin').hidden=!store.read('room','')
}
Array.from($('modes').children).forEach((b,j)=>b.onclick=()=>modeSet(j))
if(offline)$('modes').children[2].hidden=true
$('nick').value=store.read('nick','')
modeSet(2)
function show(page){
 for(let k of ['lobby','waiting','battle'])$(k).hidden=k!==page
 document.body.classList.toggle('playing',page==='battle')
}
let timer=0,misses=0,steps=[],queuedFire=null,movingNet=false,launching=null,moveTimer=0
function dropPrediction(){
 clearTimeout(moveTimer);steps=[];queuedFire=launching=null;movingNet=false
}
function home(){
 clearTimeout(timer);dropPrediction();misses=0;$('linkState').hidden=true
 mix.end();clearGesture();stopRepeat()
 releaseLandscape();session++;game=room=motion=null;aiAt=charge=delta=rev=0;busy=fetching=ending=false
 $('dialog').close();show('lobby');modeSet(mode)
}
$('camera').onclick=()=>{clearGesture();view(viewMode==='full'?'follow':'full')}
$('locate').onclick=locate
function explainMap(){txt('brief',E.briefs[+$('map').value])}
$('map').onchange=explainMap;explainMap()
function enter(g){
 dropPrediction();$('linkState').hidden=true
 mix.start()
 game=g;sky=null;trackedShot='';radarVisible=false;locate();frameKey='';ending=false;charge=0;choices=[{},{}];marks=[null,null];motion=null;aiAt=0
 $('dialog').close();show('battle');ready()
}
function start(round=1){
 if(mode===2)return online('create',{unit:type,map:+$('map').value,name:$('nick').value})
 enter(E.create(+$('map').value,mode?['플레이어 1','플레이어 2']:['나','컴퓨터'],now(),round,[type,+$('rival').value]))
}
$('start').onclick=()=>{landscape();start()}
$('join').onclick=()=>online('join',{unit:type,name:$('nick').value,code:$('code').value.toUpperCase().trim()})
$('watch').onclick=()=>online('watch',{code:$('code').value.toUpperCase().trim()})
$('rejoin').onclick=()=>online('read',{code:store.read('room','')})
$('cancel').onclick=home
$('copy').onclick=async()=>{try{await navigator.clipboard.writeText(room.code);toast('방 코드를 복사했습니다.')}catch{toast(room.code)}}
async function api(data){
 const r=await fetch('/worker-duel',{method:'POST',headers:{'Content-Type':'application/json','X-Alpha-Board':location.pathname.split('/')[2]},body:JSON.stringify(data),signal:AbortSignal.timeout?.(9000)})
 let v=await r.json();if(!r.ok||v.error)throw Error(v.error||'접속을 확인하세요.');v.elapsed=Number(r.headers.get('X-Duel-Elapsed'))||0;return v
}
function scheduleRead(delay=0){
 clearTimeout(timer)
 if(room&&!document.hidden&&!fetching&&!busy&&!movingNet&&!steps.length)
  timer=setTimeout(()=>online('read',{},true),delay)
}
document.addEventListener('visibilitychange',()=>{if(!document.hidden)scheduleRead()})
function connection(v){
 const status=$('linkState')
 const offline=!!v?.away&&room?.me>=0&&game?.winner<0
 if(!status.hidden&&!offline&&!misses&&game?.winner<0)toast('대전 연결이 복구되었습니다.')
 status.hidden=!offline&&!misses
 if(!status.hidden)status.textContent=misses?'서버에 다시 연결하는 중입니다.':'상대방과 통신이 끊겼습니다. 재접속을 기다리고 있습니다.'
}
async function online(action,obj={},poll=false){
 if((busy&&!poll)||(poll&&(fetching||busy||movingNet||steps.length||document.hidden)))return
 if(!poll&&action==='emote'&&(movingNet||steps.length||queuedFire))return toast('이동 후 보내 주세요.')
 if(!room&&!poll&&action!=='create')landscape()
 const gen=session,at=Date.now(),march=action==='move'
 if(poll)fetching=true
 else if(march)movingNet=true
 else busy=true
 try{
  const v=await api({action,code:room?.code,rev,round:game?.round,turn:game?.turn,...obj,wait:poll})
  if(gen!==session||v.rev<rev||(poll&&(busy||movingNet||steps.length||queuedFire)))return
  misses=0
  // Long-poll time belongs to the server, not the network round trip.
  const offset=v.now-Math.round((at+Date.now()+v.elapsed)/2)
  delta=!room||Math.abs(offset-delta)>500?offset:Math.round(delta*.8+offset*.2)
  if(!v.code){connection(v);return}
  rev=v.rev;room={...room,...v}
  if(!poll||!game){store.save('room',room.code);store.save('nick',$('nick').value)}
  if(!v.game){txt('roomCode',v.code);show('waiting');return}
  if(!game||v.game.round!==game.round)enter(v.game)
  else if(!(march&&steps.length&&v.game.turn===game.turn&&v.game.winner<0)){
   if(game.turn===v.game.turn)for(let j of [0,1])if(game.players[j].x!==v.game.players[j].x)motion={i:j,x:game.players[j].x,until:now()+200}
   game=v.game;ready()
  }
  connection(v)
  for(let j=0;j<2;j++){
   let em=v.emotes[j]
   if(em&&em.at>lastEmote&&now()-em.at<3200){toast(v.names[j]+' · '+emotes[em.emoji]);lastEmote=em.at}
  }
  if(action==='again'&&game.winner>=0)txt('rematch','상대 동의 대기 중')
 }catch(e){
  if(session!==gen)return
  if(!poll){
   if(!room)releaseLandscape()
   if(march||action==='fire'){dropPrediction();game=room.game;motion=null;rev=0}
   toast(e.message)
  }else if(++misses>=2)connection(null)
 }finally{
  if(session===gen){
   if(poll)fetching=false
   else if(march)movingNet=false
   else busy=false
   if(action==='fire')launching=null
   if(game?.winner>=0)dropPrediction()
   if(!busy&&!movingNet&&(steps.length||queuedFire))flushMoves()
   else scheduleRead(misses?Math.min(4000,misses*600):12)
  }
 }
}
const emotes=['멋진 한 발!','파이팅!','아깝다!','좋은 승부!']
$('emote').onclick=()=>{
 modal('응원 보내기',emotes.map((v,j)=>'<button id="em'+j+'">'+v+'</button>').join(' '))
 emotes.forEach((v,j)=>$('em'+j).onclick=()=>{$('dialog').close();online('emote',{emoji:j})})
}
$('rank').onclick=async()=>{
 const [w,l]=store.read('stats',[0,0])
 modal('대전 전적','<p>컴퓨터 대전　'+w+'승 '+l+'패</p><h3>온라인 순위 · 최근 1,000경기</h3><div id="rankRows">불러오는 중…</div>')
 if(offline){txt('rankRows','오프라인 모드입니다.');return}
 try{
  let {ranks}=await api({action:'rank'})
  if($('rankRows'))$('rankRows').innerHTML=ranks.map((r,i)=>'<p>'+(i+1)+'　'+r.name+(r.me?' (나)':'')+'　'+r.win+'승 '+r.loss+'패　'+r.streak+'연승</p>').join('')||'<p>아직 완료된 대전이 없습니다.</p>'
 }catch{if($('rankRows'))txt('rankRows','온라인 전적을 불러오지 못했습니다.')}
}
function record(i){const a=store.read('stats',[0,0]);a[i]++;store.save('stats',a)}
function endGame(){
 if(ending)return
 ending=true;charge=0
 if(!mode)record(game.winner)
 let i=game.winner,v=game.players[i]
 const left=room&&game.reason==='기권'
 if(left)$('dialog').close()
 modal(v.name+' 승리',(left?'<p role="alert" class="leftNotice">'+(room.me===i?'상대방이 대전에서 나가 통신이 끊겼습니다.':game.players[1-i].name+' 님이 대전에서 나갔습니다.')+'</p>':'')+'<h3>'+U[v.type].id+' · '+game.reason+'</h3><p>남은 체력 '+v.hp+' HP'+(room?'　이번 방 '+room.wins.join(' : ')+'　누적 '+(room.history||room.wins).join(' : '):'')+'</p><div class="row">'+(room?.me===-1?'':'<button class="primary" id="rematch">재대결</button>')+'<button id="done">기체 선택으로</button></div>')
 $('done').onclick=home
 if(left&&$('rematch'))$('rematch').hidden=true
 if(room?.me!==-1)$('rematch').onclick=()=>room?online('again'):start(game.round+1)
}
$('back').onclick=()=>{
 if(game.winner>=0){ending=false;return endGame()}
 if(room?.me===-1)return home()
 modal('대전을 종료할까요?','<p>진행 중인 대전은 기권 처리됩니다.</p><button id="quit">기권하고 나가기</button>')
 $('quit').onclick=async()=>{
  if(room){
   const gen=session
   $('quit').disabled=true
   clearTimeout(moveTimer);steps=[];queuedFire=null
   while(gen===session&&(busy||movingNet))await new Promise(resolve=>setTimeout(resolve,40))
   if(gen!==session||game.winner>=0)return
   await online('quit')
   if(gen!==session||!game)return
   if(game.winner<0){$('quit').disabled=false;return}
  }else if(!mode)record(1)
  home()
 }
}
const current=()=>game.players[game.side]
function mine(){return mode===0?game.side===0:mode===1||room?.me===game.side}
function canPlay(){return !queuedFire&&game&&game.winner<0&&!game.pending&&mine()&&!busy&&now()>=game.start&&now()<game.end}
function canDive(){return game&&game.winner<0&&game.pending&&mine()&&!busy&&now()<game.pending.until}
function ready(){
 const k=game.round+'/'+game.turn
 if(frameKey===k)return
 frameKey=k;charge=0;clearGesture();pinDrag=null;stopRepeat()
 if(frameKey&&game.winner<0&&game.turn>1&&!game.last&&!game.pending)toast('시간 초과 · '+current().name+' 차례')
 let p=current(),target=clamp(game.players[1-game.side].x,52,W-52)
 aim={dir:Math.sign(target-p.x)||1,angle:38,power:[44,66,58,66][p.type],gun:0,shift:p.shift,...choices[game.side],target}
 if(p.cd&&aim.gun===2)aim.gun=0
 aiAt=game.start+1200
 normalize()
}
function normalize(){
 let [lo,hi]=E.angles(game,current(),aim.dir)
 aim.angle=clamp(aim.angle,lo,hi)
}
// Predict our own movement only. The room still checks every step, the
// turn number and the shot, and is the only source of HP, score and wins.
function predictMove(a){
 if(steps.length>=E.maxMoves)return
 const next={...game,players:game.players.map(p=>({...p}))}
 try{E.act(next,game.side,{...a,turn:game.turn,round:game.round},now())}
 catch(e){toast(e.message);return}
 const i=game.side,x=current().x
 const start=motion?.i===i?x+(motion.x-x)*clamp((motion.until-now())/200,0,1):x
 motion={i,x:start,until:now()+200}
 steps.push(a.dir)
 if(next.winner<0){game=next;normalize()}
 else return flushMoves()
 if(steps.length===1)moveTimer=setTimeout(flushMoves,30)
}
function flushMoves(){
 if(!room||movingNet||busy||(!steps.length&&!queuedFire))return
 clearTimeout(moveTimer)
 const batch=steps;steps=[]
 if(queuedFire){
  const shot=queuedFire;queuedFire=null
  return online('fire',{...shot,steps:batch})
 }
 const dir=batch.pop()
 return online('move',{dir,steps:batch})
}
function action(a){
 const i=game.side,p=current(),x=p.x
 if(a.action==='fire')choices[i]={...aim}
 if(room){
  if(a.action==='move')return predictMove(a)
  if(a.action==='fire'){
   queuedFire=a
   // Show the initial trajectory while waiting, never a predicted hit.
   const copy=JSON.parse(JSON.stringify(game)),at=now()
   try{
    E.act(copy,i,{...a,turn:game.turn,round:game.round},at)
    launching={copy,at}
   }catch{launching=null}
   return flushMoves()
  }
  return online(a.action,a)
 }
 try{
  E.act(game,i,{...a,turn:game.turn,round:game.round},now())
  if(a.action==='move'){motion={x,i,until:now()+200};normalize()}
  ready()
 }catch(e){toast(e.message)}
}
function shoot(){if(canPlay()){normalize();action({action:'fire',...aim})}}
// A tap fires the preset. A long press starts a fresh, monotonic ramp.
// Local time keeps server clock corrections from changing shot strength.
const holdMs=260,rampMs=5000
let source=null,basePower=0
function press(id,primed=false){
 if(canDive()){action({action:'dive'});return}
 if(!canPlay()||charge)return
 source=id;basePower=aim.power;charge=performance.now()-(primed?holdMs:0)
}
function sampleCharge(){
 if(!charge||targeting())return false
 const elapsed=performance.now()-charge-holdMs
 if(elapsed<0)return false
 aim.power=1+Math.floor(99*Math.min(1,elapsed/rampMs))
 return true
}
function cancelCharge(){
 if(charge)aim.power=basePower
 charge=0;source=null
}
function release(id){
 if(!charge||id!==source)return
 if(!canPlay()||$('dialog').open)return cancelCharge()
 sampleCharge()
 charge=0;source=null;shoot()
}
function move(dir){if(canPlay()&&!charge){mix.play('step',.24);action({action:'move',dir})}}
function choose(g){if(canPlay()&&!charge&&(!current().cd||g!==2)){aim.gun=g;if(targeting()){clearGesture();view('full')}mix.play('click')}}
$('left').onclick=()=>move(-1);$('right').onclick=()=>move(1)
$('flip').onclick=()=>{if(canPlay()){aim.dir*=-1;normalize()}}
Array.from($('weapons').children).forEach((b,j)=>b.onclick=()=>choose(j))
for(let mode of ['speed','torque'])$(mode).onclick=()=>{if(canPlay())action({action:'mode',mode})}
const targeting=()=>current().type===3&&aim.gun===2
$('angle').oninput=e=>{if(canPlay())aim[targeting()?'target':'angle']=+e.target.value}
// A reference is local to this player, never part of a fire request.
let marks=[null,null],pinDrag=null
const powerBar=$('powerBar'),pinInput=$('power')
function pinPoint(e){
 const r=powerBar.getBoundingClientRect()
 const fraction=rotated()?(e.clientY-r.top)/r.height:(e.clientX-r.left)/r.width
 return 1+Math.round(clamp(fraction,0,1)*99)
}
function markPower(v){
 marks[game.side]=v
 showMark(v,true)
}
function showMark(v,enabled){
 const pin=$('powerPin'),label=$('pinLabel')
 pinInput.setAttribute('aria-valuenow',v??aim.power)
 pinInput.setAttribute('aria-disabled',String(!enabled))
 pinInput.tabIndex=enabled?0:-1
 pinInput.setAttribute('aria-valuetext',v==null?'기준선 없음':v+'%')
 pin.hidden=!enabled||v==null
 label.hidden=!enabled
 powerBar.classList.toggle('marked',!pin.hidden)
 powerBar.classList.toggle('endMark',v>50)
 if(!pin.hidden)powerBar.style.setProperty('--pin',100*(v-1)/99+'%')
 txt('pinLabel',v==null?'기준선 찍기':v+'%')
}
pinInput.onpointerdown=e=>{
 if(e.button!==0||pinDrag||!canPlay()||targeting()||charge)return
 e.preventDefault()
 const value=pinPoint(e)
 pinDrag={id:e.pointerId,start:value,old:marks[game.side],moved:false,at:e.timeStamp,
          tolerance:Math.max(2,Math.ceil((e.pointerType==='touch'?6:3)*99/powerBar.clientWidth))}
 pinInput.setPointerCapture(e.pointerId)
 // A short tap places a mark. Dragging it must never arm a shot.
 const pointer=pinDrag
 setTimeout(()=>{
  if(pinDrag!==pointer||pointer.moved||charge||!canPlay()||targeting())return
  press(pointer,true)
 },480)
}
pinInput.onpointermove=e=>{
 if(pinDrag?.id!==e.pointerId||!canPlay()||(charge&&source!==pinDrag))return
 const value=pinPoint(e)
 if(Math.abs(value-pinDrag.start)>pinDrag.tolerance)pinDrag.moved=true
 if(pinDrag.moved){
  if(source===pinDrag)cancelCharge()
  markPower(value)
 }
}
pinInput.onpointerup=e=>{
 if(pinDrag?.id!==e.pointerId)return
 const pointer=pinDrag,{start,old,moved}=pointer
 pinDrag=null
 const value=pinPoint(e)
 const tap=!moved&&Math.abs(start-value)<=pointer.tolerance
 if(source===pointer){
  if(tap&&e.timeStamp-pointer.at>=480)return release(pointer)
  cancelCharge()
 }
 if(!canPlay()||charge)return
 markPower(tap&&old!=null&&Math.abs(value-old)<=2?null:value)
}
pinInput.onlostpointercapture=pinInput.onpointercancel=e=>{
 if(pinDrag?.id===e.pointerId){
  if(source===pinDrag)cancelCharge()
  if(game)markPower(pinDrag.old)
  pinDrag=null
 }
}
pinInput.oncontextmenu=e=>e.preventDefault()
pinInput.onkeydown=e=>{
 if(!canPlay()||charge||targeting())return
 const value=marks[game.side]??aim.power
 const next={ArrowLeft:value-1,ArrowDown:value-1,ArrowRight:value+1,ArrowUp:value+1,
             PageUp:value+10,PageDown:value-10,Home:1,End:100,Delete:null,Backspace:null}
 if(!Object.hasOwn(next,e.key))return
 e.preventDefault();e.stopPropagation()
 markPower(next[e.key]===null?null:clamp(next[e.key],1,100))
}
$('shift').oninput=e=>{if(canPlay())aim.shift=+e.target.value}
let repeatTimer
function stopRepeat(){clearTimeout(repeatTimer)}
function adjust(k,d){
 if(!canPlay()||charge)return
 if(k==='power'){if(!targeting())aim.power=clamp(aim.power+d,1,100)}
 else if(targeting())aim.target=clamp(aim.target+d*8,52,W-52)
 else{aim.angle+=d;normalize()}
}
for(let k of ['angle','power'])for(let d of [-1,1]){
 const b=$(k+(d>0?'Plus':'Minus'))
 b.onpointerdown=e=>{
  if(e.button!==0)return
  e.preventDefault();stopRepeat();b.setPointerCapture(e.pointerId)
  adjust(k,d);mix.play('click',.45)
  const next=()=>{if(canPlay()){adjust(k,d);repeatTimer=setTimeout(next,82)}}
  repeatTimer=setTimeout(next,335)
 }
 b.onpointerup=b.onpointercancel=b.onlostpointercapture=stopRepeat
 b.onclick=e=>{if(!e.detail)adjust(k,d)}
 b.oncontextmenu=e=>e.preventDefault()
}
function boardPoint(e){
 const r=$('world').getBoundingClientRect()
 return rotated()?[(e.clientY-r.top)/r.height,(r.left+r.width-e.clientX)/r.width]:[(e.clientX-r.left)/r.width,(e.clientY-r.top)/r.height]
}
// Coordinates are fractions of the unrotated game canvas. Camera state is local only.
const world=$('world')
function jumpRadar(x){
 const focus=W*clamp((x*world.width-radarRect.x)/radarRect.w,0,1)
 const z=Math.max(followZoom,cam.z)
 view('manual')
 setView(focus-W/(2*z),Math.min(H,ground(game,focus))-H*.65/z,z)
}
function rebase(tap=false){
 const [a,b]=contacts.values()
 if(!a){clearGesture();return}
 const x=b?(a[0]+b[0])/2:a[0],y=b?(a[1]+b[1])/2:a[1]
 gesture={tap,x,y,origin:{...cam},span:b?Math.max(.001,Math.hypot(a[0]-b[0],(a[1]-b[1])/2)):0}
}
function zoomAt(origin,ax,ay,x,y,z){
 z=clamp(z,1,3.5)
 view('manual')
 setView(origin.x+W*(ax/origin.z-x/z),origin.y+H*(ay/origin.z-y/z),z)
}
world.onpointerdown=e=>{
 if(!game||e.button!==0||contacts.size>=2)return
 e.preventDefault()
 const pos=boardPoint(e)
 contacts.set(e.pointerId,pos)
 world.setPointerCapture(e.pointerId)
 rebase(contacts.size===1)
 const {x,y,w,h}=radarRect
 if(contacts.size===1&&radarVisible&&pos[0]*world.width>=x-8&&pos[0]*world.width<=x+w+8&&pos[1]*world.height<=y+h+24){
  gesture.radar=true;gesture.tap=false;jumpRadar(pos[0])
 }
}
function pan(e){
 if(!contacts.has(e.pointerId)||!gesture)return
 contacts.set(e.pointerId,boardPoint(e))
 const [a,b]=contacts.values(),{origin,x,y,span}=gesture
 if(b){
  const distance=Math.hypot(a[0]-b[0],(a[1]-b[1])/2)
  zoomAt(origin,x,y,(a[0]+b[0])/2,(a[1]+b[1])/2,origin.z*distance/span)
 }else if(gesture.radar)jumpRadar(a[0])
 else{
  if(Math.hypot((a[0]-x)*world.clientWidth,(a[1]-y)*world.clientHeight)<(gesture.tap?5:.01))return
  gesture.tap=false;world.classList.add('panning')
  zoomAt(origin,x,y,a[0],a[1],origin.z<=1.01?followZoom:origin.z)
 }
}
world.onpointermove=pan
world.onpointerup=e=>{
 if(!contacts.has(e.pointerId))return
 pan(e)
 if(gesture.tap&&canPlay()&&!charge&&targeting()){
  const [x]=contacts.get(e.pointerId)
  aim.target=clamp(Math.round(cam.x+x*W/cam.z),52,W-52)
 }
 contacts.delete(e.pointerId)
 rebase()
}
world.onlostpointercapture=world.onpointercancel=e=>{
 if(contacts.has(e.pointerId))clearGesture()
}
world.addEventListener('wheel',e=>{
 if(!game||contacts.size)return
 e.preventDefault()
 const [x,y]=boardPoint(e)
 zoomAt(cam,x,y,x,y,cam.z*Math.exp(-clamp(e.deltaY*(e.deltaMode?16:1),-200,200)*.002))
},{passive:false})
world.oncontextmenu=e=>e.preventDefault()
window.addEventListener('resize',clearGesture)
$('fire').onpointerdown=e=>{if(e.button===0&&!charge){e.preventDefault();$('fire').setPointerCapture(e.pointerId);press(e.pointerId)}}
$('fire').onpointerup=e=>release(e.pointerId)
$('fire').onlostpointercapture=$('fire').onpointercancel=e=>{if(source===e.pointerId)cancelCharge()}
$('fire').oncontextmenu=e=>e.preventDefault()
$('fire').onclick=e=>{if(!e.detail&&!charge){press('tap');release('tap')}}
function interruptInput(){cancelCharge();clearGesture();pinDrag=null;stopRepeat()}
window.addEventListener('blur',interruptInput)
document.addEventListener('visibilitychange',()=>{if(document.hidden)interruptInput()})
window.addEventListener('keydown',e=>{
 if(!game||$('dialog').open||e.ctrlKey||e.metaKey||e.altKey)return
 if(e.code==='Space'){e.preventDefault();if(!e.repeat)press('key');return}
 if(!canPlay())return
 let k=e.key.toLowerCase()
 if(['arrowleft','arrowright','arrowup','arrowdown'].includes(k))e.preventDefault()
 if(['1','2','3'].includes(k))choose(+k-1)
 if(k==='a'||k==='arrowleft')move(-1)
 if(k==='d'||k==='arrowright')move(1)
 if(['w','s','+','=','-'].includes(k))adjust('power',k==='s'||k==='-'?-1:1)
 if(k==='f'&&!e.repeat)$('flip').onclick()
 if(k==='arrowup'||k==='arrowdown'){
  let d=k==='arrowup'?1:-1
  if(targeting())aim.target=clamp(aim.target+d*8,52,W-52)
  else {aim.angle+=d;normalize()}
 }
})
window.addEventListener('keyup',e=>{if(e.code==='Space')release('key')})
function hud(time){
 let s=game,l=s.last,anim=l&&time<s.start,view=anim&&time<l.at+l.duration?l.before:s
 let i=anim?l.i:s.side,p=view.players[i],u=U[p.type],enabled=!!canPlay(),dive=!!canDive()
 const q=anim?l.q:s.pending?.q||aim,board=anim?l.before:s,op=board.players[i],beam=op.type===3&&q.gun===2
 if(enabled)normalize()
 view.players.forEach((v,j)=>{
  const col=U[v.type].color
  let el=$('hp'+j),code=v.name+v.hp+v.type
  if(el.dataset.code!==code){
   el.dataset.code=code;el.style.setProperty('--c',col)
   el.innerHTML='<div class="hpname"><b>'+v.name+'</b><span>'+U[v.type].id+'</span><strong>'+v.hp+' HP</strong></div><div class="health"><i style="width:'+100*v.hp/U[v.type].hp+'%"></i></div>'
  }
 })
 let w=anim?l.wind:s.wind
 txt('wind','바람 '+(w>0?'→ ':w<0?'← ':'')+Math.abs(w)+' m/s')
 const flight=anim||s.pending||launching||queuedFire
 const counting=!flight&&s.winner<0&&time>=s.start
 const seconds=Math.max(0,Math.ceil((s.end-time)/1000))
 const warning=counting&&seconds<=10
 txt('turnNumber',(anim?s.turn-1:s.turn)+'턴')
 txt('seconds',counting?seconds:flight?'포격 중':s.winner>=0?'종료':'준비')
 $('clockUnit').hidden=!counting
 $('clock').classList.toggle('status',!counting)
 $('clock').classList.toggle('urgent',warning)
 $('clock').classList.toggle('final',warning&&seconds<=3)
 mix.countdown(s.round+'/'+s.turn,warning&&mine()?seconds:0)
 txt('location',E.maps[s.map]+(room?' · '+room.code:''))
 txt('phase',anim?u.guns[l.q.gun].n:s.winner>=0?s.reason:time<s.start?'대전 준비':p.name+(mine()?' 차례':' 조준 중'))
 for(let id of ['angle','left','right','flip','shift','speed','torque'])$(id).disabled=!enabled
 $('speed').disabled=$('torque').disabled=!enabled||!!op.spent
 $('gear').hidden=op.type!==2;$('stroke').hidden=op.type!==0
 $('emote').hidden=!room||room.me===-1
 for(let k of ['speed','torque'])$(k).classList.toggle('on',op.mode===k)
 const budget=E.budget(board,op),left=Math.max(0,Math.floor(budget-op.spent))
 txt('fuel',left+' / '+budget)
 $('reserve').style.width=100*left/budget+'%'
 $('reserve').classList.toggle('low',left<budget*.25)
 $('left').disabled=$('right').disabled=!enabled||!left
 Array.from($('weapons').children).forEach((b,j)=>{
  b.disabled=!enabled||j===2&&!!op.cd;b.classList.toggle('on',j===q.gun)
  let key=op.type+'-'+j+'-'+op.cd
  if(b.dataset.id!==key){
   b.dataset.id=key;b.title=u.guns[j].n;b.setAttribute('aria-label',b.title)
   b.innerHTML=icon(ammoIcons[op.type][j])+(j===2?(op.cd?'SS '+op.cd:'SS'):j+1)
  }
 })
 let gun=u.guns[q.gun]
 txt('gunName',gun.n);txt('angText',beam?'폭격 위치':'각도')
 const [lo,hi]=beam?[52,W-52]:E.angles(board,op,q.dir)
 let input=$('angle');input.min=lo;input.max=hi;input.value=beam?q.target:q.angle
 showMark(marks[i],!beam&&enabled)
 $('shift').value=q.shift
 const prev=choices[i]||{}
 for(let k of ['angle','power']){
  const el=$(k),bar=$(k+'Bar'),v=k==='power'?q.power:+el.value,lower=k==='power'?1:lo,upper=k==='power'?100:hi
  const pct=n=>100*(n-lower)/Math.max(1,upper-lower)+'%'
  bar.style.setProperty('--pct',beam&&k==='power'?'0%':pct(v))
  let n=prev[k]
  bar.style.setProperty('--last',!beam&&n>=lower&&n<=upper?pct(n):'-10000px')
  const disabled=!enabled||k==='power'&&beam
  $(k+'Minus').disabled=disabled||v<=lower
  $(k+'Plus').disabled=disabled||v>=upper
 }
 txt('powerVal',beam?'자동':q.power+'%');txt('angVal',beam?Math.round(q.target*100/W)+'%':q.angle+'°')
 txt('flip','⇄')
 $('fire').disabled=!(enabled||dive)
 const filling=charge&&performance.now()-charge>=holdMs&&!beam
 txt('fireText',dive?'급강하':filling?'놓으면 발사':beam?'폭격':'발사')
 txt('fireHelp',dive?'지금 누르세요':filling?q.power+'%':beam?'지점 선택 후 발사':'길게 눌러 충전')
 let fields=E.status(s,current()).map(k=>E.zones[k][0])
 txt('hint',dive?'스페이스나 급강하 버튼을 누르세요.':anim?p.name+' · '+u.guns[l.q.gun].n:room?.me===-1?'관전 중':(fields.length?fields.join(' · ')+' 적용 중　':'')+gun.desc)
 txt('back',s.winner>=0?'결과 보기':'나가기')
}
let lastFrame=0,lastHud=0
function tick(ts){
 requestAnimationFrame(tick)
 if(ts-lastFrame<15)return
 lastFrame=ts
 if(!game){if(!room)hero(ts);return}
 let time=now()
 if(!room&&E.expire(game,time))ready()
 if(!mode&&game.side===1&&time>aiAt&&game.winner<0&&!game.pending&&time>=game.start){
  const a=E.bot(game,1,+$('level').value);aiAt=Infinity;aim={...aim,...a};action(a)
 }
 if(charge&&!canPlay())cancelCharge()
 mix.charging(sampleCharge())
 if(ts-lastHud>42||charge||game.pending){hud(time);lastHud=ts}
 drawWorld(time)
 if(game.winner>=0&&time>=game.start&&!ending){mix.play('ready');endGame()}
}
requestAnimationFrame(tick)
