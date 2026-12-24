// Local +X always points downrange, including the auger's turn underground.
function munition(c,kind,age,col){
 const ink='#072138',light='#fffdea',steel='#96b4d1',a=age/90
 const shape=(color,...coords)=>{
  c.beginPath();c.moveTo(coords[0],coords[1])
  for(let i=2;i<coords.length;i+=2)c.lineTo(coords[i],coords[i+1])
  c.closePath();c.fillStyle=color;c.fill();c.strokeStyle=ink;c.lineWidth=2.2;c.stroke()
 }
 const rim=(x,y,r,t)=>{oval(c,x,y,r,r,t);oval(c,x,y,r,r,ink,2)}
 const jet=(x,y,len,t)=>{shape(t,x,y-6,x-len*(1+.15*Math.cos(3*a)),y,x,y+6);line(c,x-len*.55,y,x,y,light,3)}
 c.lineJoin='round';c.lineCap='round'
 switch(kind){
 case 'pulse':
  shape(col,-25,-12,12,-6,36,0,12,6,-25,12,-13,0)
  shape(light,-16,-3,28,0,-16,3)
  break
 case 'vacuum':
  rim(0,0,20,steel);rim(0,0,15,'#11265c')
  for(let j=0;j<3;j++){
   c.rotate(tau/3);c.beginPath();c.arc(0,0,23,a,a+1.4);c.strokeStyle=col;c.lineWidth=4;c.stroke()
   c.beginPath();c.arc(0,0,10,a,a+1.7);c.stroke()
  }
  rim(0,0,6,light);break
 case 'rail':
  for(const d of [-1,1])shape(steel,-38,d*11,14,d*8,27,d*4,-30,d*4)
  shape(light,-24,-5,17,-5,44,0,17,5,-24,5)
  line(c,-51,0,26,0,col,3);break
 case 'shell':
  jet(-15,0,20,'#ff581c')
  shape(col,-17,-13,4,-13,15,-9,24,0,15,9,4,13,-17,13)
  shape(steel,-20,-14,-11,-14,-11,14,-20,14)
  line(c,7,-10,7,10,ink,4);line(c,-6,-7,3,-7,light,4);break
 case 'drill':
  shape(steel,-15,-17,35,0,-15,17)
  for(let j=0;j<4;j++){
   const x=-14+j*10+((age/8)%10),r=(33-x)*.33
   line(c,x-3,-r,x+3,r,ink,5);line(c,x,-r,x+6,r,col,3)
  }
  shape(col,-26,-13,-16,-16,-16,16,-26,13);jet(-26,0,13,'#ff761c');break
 case 'heavy':
  jet(-24,0,26,col)
  shape(steel,-35,-24,-9,-15,-9,15,-35,24,-28,0)
  rim(4,0,25,ink);rim(7,0,20,col);rim(9,0,14,'#6f2931')
  for(const d of [-1,1])line(c,3,-6*d,15,6*d,light,4)
  break
 case 'twin':
  shape(col,-24,-11,17,-6,28,0,17,6,-24,11,-13,0)
  for(const y of [-4,4])line(c,-23,y,14,y,light,3)
  break
 case 'cluster':
  c.rotate(a*.5);rim(0,0,19,ink)
  for(let i=0;i<5;i++){c.rotate(tau/5);rim(16,0,9,col);rim(16,0,4,light)}
  rim(0,0,7,'#ffc144');break
 case 'pellet':
  shape(col,-10,-8,14,0,-10,8,-6,0);oval(c,2,0,3,3,light);break
 case 'guided':
  jet(-18,0,22,'#ff9a36')
  shape(col,-22,-19,0,-10,6,0,0,10,-22,19,-14,0)
  shape(light,-19,-8,13,-8,29,0,13,8,-19,8)
  rim(12,0,6,'#f33837');line(c,-13,0,-1,0,ink,4);break
 case 'elbow':
  shape(col,-23,-17,1,-17,26,0,1,17,-23,17,-1,0)
  for(const d of [-1,1])line(c,-5,d*12,12,0,light,4)
  break
 case 'sync':
  shape(col,-28,0,0,-15,28,0,0,15)
  rim(0,0,8,light)
  oval(c,0,0,18,20*Math.abs(Math.sin(a))+2,'#ffeaff',3)
  break
 case 'beam':
  for(const d of [-1,1])shape(col,-28,d*12,-13,d*21,21,d*9,0,d*9)
  shape(light,-22,-7,4,-7,34,0,4,7,-22,7);break
 }
}
function flight(c,z,k,x,y,col,age){
 const t=z.kind
 if(t==='beam'){
  line(c,x,70,x,y,col,23);line(c,x,70,x,y,'#ffefff',9)
 }else{
  const n=t==='rail'?33:t==='pellet'?9:t==='heavy'?13:18
  for(let j=Math.max(1,k-n+1);j<=k;j++){
   const [px,py]=z.path[j],f=1-(k-j)/n
   c.save();c.globalAlpha=f*.82
   if(t==='heavy'||t==='guided'||t==='shell'){
    oval(c,px,py+(j%3-1)*4,5+9*f,5+9*f,j%2?'#f99440':'#eae8d9')
   }else if(t==='sync'||t==='twin'){
    const gap=t==='sync'?11*Math.sin(j*.46):6
    for(const d of [-1,1])line(c,z.path[j-1][0],z.path[j-1][1]+d*gap,px,py+d*gap,d>0?col:'#fff',4)
   }else if(t==='vacuum'&&j%3===0)oval(c,px,py,12*f,12*f,col,3)
   else line(c,...z.path[j-1],px,py,col,t==='rail'?10:5)
   c.restore()
  }
 }
 const [ax,ay]=z.path[Math.max(0,k-1)],[bx,by]=z.path[Math.min(z.path.length-1,k+1)]
 glow(c,x,y,t==='pellet'?18:42,col,.8)
 c.save();c.translate(x,y);c.rotate(Math.atan2(by-ay,bx-ax));munition(c,t,age,col);c.restore()
}
