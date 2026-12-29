(()=>{
'use strict';
    const SCALE = 0.1; // Three.js World Scale: 1 unit = 10 mm (1 cm)
    const MAX_RENDER = 2500;


    const DEFAULT_BINS = [
      { id: 'bin_blue',   name: '파란 부품함 (사진 실측)', wb: 210, lb: 350, wt: 245, lt: 385, H: 180, isTapered: true },
      { id: 'bin_rect_m', name: '직각 중형통 (230×365)',   wb: 230, lb: 365, wt: 230, lt: 365, H: 160, isTapered: false },
      { id: 'bin_rect_s', name: '직각 소형통 (150×250)',   wb: 150, lb: 250, wt: 150, lt: 250, H: 120, isTapered: false },
      { id: 'bin_rect_l', name: '직각 대형통 (320×480)',   wb: 320, lb: 480, wt: 320, lt: 480, H: 220, isTapered: false }
    ];

    const DEFAULT_PARTS = [
      { id: 'part_cushion', name: '주황색 쿠션 (Ø35×18.5)', shape: 'cylinder', d1: 35, d2: 19, d3: 18.5, d4: 0,   color: '#d96b1f' },
      { id: 'part_block',   name: '사각 블록 (25×20×15)',   shape: 'box',      d1: 25, d2: 20, d3: 15,   d4: 0,   color: '#3b82f6' },
      { id: 'part_bolt',    name: 'M8 볼트 (L40)',          shape: 'bolt',     d1: 13, d2: 8,  d3: 40,   d4: 5.5, color: '#94a3b8' },
      { id: 'part_nut',     name: 'M10 육각너트',           shape: 'nut',      d1: 17, d2: 10, d3: 8,    d4: 0,   color: '#64748b' }
    ];

    const state = {
      unit: 'mm',
      selectedBinId: 'bin_blue',
      selectedPartId: 'part_cushion',
      bin: { wb: 210, lb: 350, wt: 245, lt: 385, H: 180, isTapered: true },
      part: { shape: 'cylinder', d1: 35, d2: 19, d3: 18.5, d4: 0, color: '#d96b1f' },
      fillH: 60,
      dist: 'flat',
      transparentBin: true,
      showPlane: true,
      seed: 1234
    };
    // Dimensionless loose packing, not a measured result for any individual SKU.
    // Zou & Yu (1996), doi:10.1016/0032-5910(96)03106-3. Digitized RLP data
    // for solid disks and rods, H.J.H. Brouwers arXiv:2209.09873v5 p32 Table 8.
    const cylinderRLP = [
      [.0094,.270],[.0119,.285],[.0172,.307],[.0225,.361],[.0579,.418],
      [.1229,.553],[.1656,.563],[1,.590],[4,.534],[5.6,.481],[8,.463],
      [11.2,.428],[16,.310],[22.4,.269],[32,.171],[44.8,.101],[64,.063]
    ];
    // Unshaken sequential addition of plastic cubes, Baker & Kudrolli,
    // Phys Rev E 82, 061304, Table II. The 0.01 SD is not count uncertainty.
    const cubePour = 0.57;
    function cylinderPour(aspect) {
      const table=cylinderRLP;
      if (aspect<=table[0][0]) return table[0][1];
      for(let i=1;i<table.length;i++){
        const [a,x]=table[i-1], [b,y]=table[i];
        if(aspect<=b)return x+(y-x)*Math.log(aspect/a)/Math.log(b/a);
      }
      return table[table.length-1][1];
    }

    // Units mm. Keep solid material, openings and the enclosing volume distinct.
    function geometry(p) {
      const {shape,d1:w,d2:l,d3:h,d4:t}=p;
      const disc=d=>Math.PI*d*d/4, hex=d=>Math.sqrt(3)*d*d/2;
      if(shape==='box'){
        const volume=w*l*h, hole=t?(w-2*t)*(l-2*t)*h:0;
        const [a,b,c]=[w,l,h].sort((x,y)=>x-y);
        const transverse=(b/a>c/b)?a:c;
        return {volume,solid:volume-hole,breadth:(w+l+h)/2,span:c,min:a,
          aspect:transverse/Math.sqrt(volume/transverse)};
      }
      if(shape==='bolt'){
        const shaft=disc(l)*h, head=hex(w)*t, volume=shaft+head, length=h+t;
        const radius=Math.sqrt(3)*w/Math.PI, flange=radius-l/2;
        return {volume,solid:volume,center:(shaft*t-head*h)/(2*volume),
          breadth:length/2+Math.PI*radius/2-flange*Math.atan2(h,flange)/2,
          span:Math.max(length,2*w/Math.sqrt(3)), min:Math.min(l,length),
          aspect:length/Math.sqrt(4*volume/(Math.PI*length))};
      }
      const nut=shape==='nut',area=nut?hex(w):disc(w);
      return {volume:area*h,solid:(area-disc(l))*h,min:Math.min(w,h),
        breadth:h/2+(nut?2*Math.sqrt(3):Math.PI)*w/4,
        span:Math.max(nut?2*w/Math.sqrt(3):w,h),aspect:h/Math.sqrt(4*area/Math.PI)};
    }

    // A rotated part is sampled by vertical rays at grid-cell centers. Intersect
    // each ray with the actual solid primitives. Preserve through-holes and the
    // stepped section of a hex bolt, rather than enclosing every part in a ball.
    function footprint(p,g,step,side,rng) {
      const {shape,d1:w,d2:l,d3:h,d4:t}=p;
      const z=2*rng()-1, sn=Math.sqrt(1-z*z);
      const yaw=2*Math.PI*rng(),spin=2*Math.PI*rng();
      const cs=Math.cos(spin),ss=Math.sin(spin),cy=Math.cos(yaw),sy=Math.sin(yaw);
      const ax=-sn*cs, ay=sn*ss, az=z;
      let x,y,a,lo,hi,lower,upper,depth;
      function slab(v,d,r) {
        if(Math.abs(d)<1e-10)return Math.abs(v)<=r;
        const t1=(-r-v)/d,t2=(r-v)/d;
        lo=Math.max(lo,Math.min(t1,t2));hi=Math.min(hi,Math.max(t1,t2));
        return lo<hi;
      }
      function intersect(type,r,s,mid,half) {
        lo=-Infinity;hi=Infinity;
        if(!slab(a-mid,az,half))return false;
        if(type===0){
          const aa=ax*ax+ay*ay, dot=x*ax+y*ay;
          const det=dot*dot-aa*(x*x+y*y-r*r);
          if(det<=0)return false;
          const q=Math.sqrt(det);
          lo=Math.max(lo,(-dot-q)/aa);hi=Math.min(hi,(-dot+q)/aa);
          return lo<hi;
        }
        if(!slab(x,ax,r))return false;
        if(type===1)return slab(y,ay,s);
        const j=Math.sqrt(3)/2;
        return slab(.5*x+j*y,.5*ax+j*ay,r)&&slab(.5*x-j*y,.5*ax-j*ay,r);
      }
      function add() {
        lower=Math.min(lower,lo);upper=Math.max(upper,hi);depth+=hi-lo;
      }
      const cells=[];
      const R=Math.ceil(g.span/step);
      let left=R,right=-R,top=R,bottom=-R;
      const kind=shape==='box'?1:shape==='nut'?2:0;
      const hollow=kind===1?t>0:l>0;
      for(let j=-R;j<=R;j++)for(let i=-R;i<=R;i++){
        const X=(cy*i+sy*j)*step,Y=(cy*j-sy*i)*step;
        x=cs*z*X+ss*Y;y=-ss*z*X+cs*Y;a=sn*X;
        lower=Infinity;upper=-Infinity;depth=0;
        if(shape==='bolt'){
          if(intersect(2,w/2,0,-h/2,t/2))add();
          if(intersect(0,l/2,0,t/2,h/2))add();
        } else if(intersect(kind,w/2,l/2,0,h/2)){
          add();
          if(hollow&&intersect(kind===1?1:0,kind===1?w/2-t:l/2,l/2-t,0,h/2)){
            depth-=hi-lo;
            if(lo<=lower+1e-9)lower=hi;
            if(hi>=upper-1e-9)upper=lo;
          }
        }
        if(depth<=1e-9||lower>=upper)continue;
        left=Math.min(left,i);right=Math.max(right,i);top=Math.min(top,j);bottom=Math.max(bottom,j);
        const offset=(g.center||0)*az;
        cells.push(i,j,(lower-offset)/step,(upper-offset)/step,depth/step);
      }
      if(!cells.length)return null;
      const offsets=new Int32Array(cells.length/5);
      const low=new Float64Array(offsets.length),high=new Float64Array(offsets.length),mass=new Float64Array(offsets.length);
      let total=0;
      for(let k=0;k<offsets.length;k++){
        offsets[k]=cells[k*5]-left+(cells[k*5+1]-top)*side;
        low[k]=cells[k*5+2];high[k]=cells[k*5+3];mass[k]=cells[k*5+4];total+=mass[k];
      }
      return {offsets,low,high,mass,total,nx:side-right+left,ny:side-bottom+top};
    }

    // Three reproducible pours into a representative bed. Drop under gravity
    // to first contact; the lowest center of mass among local trials settles.
    // No DEM or friction fit. Compare like-for-like pours, never use the
    // absolute raster packing fraction as if this were a field calibration.
    function trialPour(p,g,step,side) {
      const rot=createRNG(927),stamps=[];
      for(let i=0;i<36;i++){
        const stamp=footprint(p,g,step,side,rot);
        if(stamp&&stamp.nx>0&&stamp.ny>0)stamps.push(stamp);
      }
      if(stamps.length<18)return null;
      const edge= Math.max(1,Math.min(Math.floor(side/4),Math.round(g.breadth/(2*step))));
      let edgeHeight=0,centerHeight=0;
      let edgeMass=0,centerMass=0,totalHeight=0;
      const poses=3, drops=240;
      for(let rep=0;rep<poses;rep++){
        const random=createRNG(1447+rep*7919);
        const floor=new Float64Array(side*side),material=new Float64Array(side*side);
        for(let k=0;k<drops;k++){
          let best=Infinity,start=0,chosen;
          const x=random(),y=random();
          for(let n=0;n<6;n++){
            const item=stamps[Math.floor(random()*stamps.length)];
            const u=(x+(random()-.5)*.35+1)%1, v=(y+(random()-.5)*.35+1)%1;
            const base=Math.floor(u*item.nx)+side*Math.floor(v*item.ny);
            let rise=-Infinity;
            for(let j=0;j<item.offsets.length;j++){
              rise=Math.max(rise,floor[base+item.offsets[j]]-item.low[j]);
              if(rise>=best)break;
            }
            if(rise<best){best=rise;chosen=item;start=base}
          }
          for(let j=0;j<chosen.offsets.length;j++){
            const pos=start+chosen.offsets[j];
            floor[pos]=best+chosen.high[j];
            material[pos]+=chosen.mass[j]/chosen.total;
          }
        }
        for(let y=0;y<side;y++)for(let x=0;x<side;x++){
          const i=y*side+x;
          if(x<edge||y<edge||x>=side-edge||y>=side-edge){edgeMass+=material[i];edgeHeight+=floor[i]}
          else {centerMass+=material[i];centerHeight+=floor[i]}
          totalHeight+=floor[i];
        }
      }
      if(!centerMass||!totalHeight)return null;
      const center=centerMass/centerHeight,near=edgeHeight?edgeMass/edgeHeight:center;
      return {density:(poses*drops*g.volume)/(totalHeight*step**3),
        wallLoss:Math.max(0,1-near/center),drops:poses*drops};
    }
    function referencePart(p,g){
      // Reference shapes have the same external volume. A turned bolt uses
      // an equivalent cylinder including the head; a nut keeps its thickness.
      if(p.shape==='box'){
        const side=Math.cbrt(g.volume);
        return {shape:'box',d1:side,d2:side,d3:side,d4:0};
      }
      const h=p.d3+(p.shape==='bolt'?p.d4:0);
      return {shape:'cylinder',d1:p.shape==='cylinder'?p.d1:Math.sqrt(4*g.volume/(Math.PI*h)),d2:0,d3:h,d4:0};
    }

    // Per-page cache. Height, bin, colour and the illustrative scene never
    // change the repeatable drop sequence. Nothing is written to the device.
    const pours=new Map();
    function packingModel(p){
      const key=[p.shape,p.d1,p.d2,p.d3,p.d4].join('/');
      if(pours.has(key))return pours.get(key);
      const physical=geometry(p);
      // Give geometrically similar parts the same raster, even after a unit change.
      const scale=Math.max(p.d1,p.d2,p.d3,p.d4);
      p={...p};
      for(const name of ['d1','d2','d3','d4'])p[name]=+(p[name]/scale).toFixed(10);
      const g=geometry(p),ref=referencePart(p,g),refGeo=geometry(ref);
      const same=p.shape===ref.shape && p.d1===ref.d1 && p.d2===ref.d2 && p.d3===ref.d3 && p.d4===ref.d4;
      let nominal=p.shape==='box'?cubePour:cylinderPour(refGeo.aspect);
      const side=88,step=Math.max(g.span,refGeo.span)/16;
      const actual=trialPour(p,g,step,side);
      const baseline=same?actual:trialPour(ref,refGeo,step,side);
      const resolved=actual&&baseline&&Math.min(g.min,refGeo.min)>=step;
      if(!resolved&&p.shape==='box')nominal=cylinderPour(g.aspect);
      const gain=resolved ? actual.density/baseline.density : 1;
      const model={
        ...physical,bulk:Math.min(.90,nominal*gain),
        wallLoss:resolved?actual.wallLoss:0, drops:actual?actual.drops:0,
        resolved:!!resolved,reference:nominal, gain
      };
      if(pours.size>=12)pours.delete(pours.keys().next().value);
      pours.set(key,model);
      return model;
    }
    // Compare wall effects only on the volume actually occupied by parts.
    // For W(z), L(z) linear in height, clipped inner area is piecewise quadratic.
    function innerVolumeCm3(b, z, inset) {
      const w0 = b.wb - inset, l0 = b.lb - inset;
      const dw = b.isTapered ? (b.wt-b.wb)/b.H : 0;
      const dl = b.isTapered ? (b.lt-b.lb)/b.H : 0;
      let lo = 0, hi = z;
      for (const [x, dx] of [[w0,dw],[l0,dl]]) {
        if (dx > 0) lo = Math.max(lo, -x/dx);
        else if (dx < 0) hi = Math.min(hi, -x/dx);
        else if (x <= 0) return 0;
      }
      if (lo >= hi) return 0;
      const area = t => (w0 + dw*t)*(l0 + dl*t);
      return (hi-lo)*(area(lo)+4*area((hi+lo)/2)+area(hi))/6000;
    }

    function profileScale(dist, u, v) {
      if (dist === 'mound') return 1 - .22*(u*u+v*v);
      if (dist === 'tilt') return .80+.20*v;
      return 1;
    }

    // Equal-area coordinates in a tapered bin. Use the same surface as the viewer.
    // A cubic volume at a quadratic height is degree <=6 in each axis.
    function filledVolume(h, dist, inset) {
      if (dist === 'flat') return innerVolumeCm3(state.bin,h,inset);
      const g = [[.3399810435848563,.6521451548625461],[.8611363115940526,.3478548451374538]];
      let result = 0;
      for (const [x,wx] of g) for (const [y,wy] of g) {
        for (const v of [y,-y]) result += wx*wy*.5*innerVolumeCm3(state.bin,h*profileScale(dist,x,v),inset);
      }
      return result;
    }

    function createRNG(seed) {
      let a = seed >>> 0;
      return function () {
        a |= 0; a = (a + 0x6D2B79F5) | 0;
        let t = Math.imul(a ^ (a >>> 15), 1 | a);
        t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
        return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
      };
    }

    function computeResult() {
      const p=state.part,b=state.bin;
      const g=sample?geometry(p):packingModel(p);
      const filled = (h,dist) => {
        const v=filledVolume(h,dist,0);
        if(sample)return {v,ratio:null,n:Math.round(v*sample.density)};
        const core=filledVolume(h,dist,g.breadth);
        const floorCore=Math.max(0,1-g.breadth/b.wb)*Math.max(0,1-g.breadth/b.lb);
        const inside=v?core/v:floorCore;
        const bulk=g.bulk*(1-g.wallLoss*(1-inside));
        return {v,ratio:bulk*g.solid/g.volume,n:Math.round(v*1000*bulk/g.volume)};
      };
      const current=filled(state.fillH,state.dist),full=filled(b.H,'flat');
      return {vFill:current.v,ratio:current.ratio,estCount:current.n,fullCount:full.n,model:g};
    }

    /**
     * =========================================================================
     * 4. THREE.JS 3D SCENE, BIN, DISTRIBUTION SURFACE & INSTANCED PARTS
     * =========================================================================
     */
    let scene, camera, renderer, controls;
    let binGroup = null, planeGroup = null, partMesh = null;

    function mergeGeometries(geos) {
      let total = 0;
      const arr = geos.map(g => {
        const ng = g.index ? g.toNonIndexed() : g.clone();
        if (!ng.attributes.normal) ng.computeVertexNormals();
        total += ng.attributes.position.count;
        return ng;
      });
      const pos = new Float32Array(total * 3);
      const nor = new Float32Array(total * 3);
      let off = 0;
      for (const g of arr) {
        pos.set(g.attributes.position.array, off);
        nor.set(g.attributes.normal.array, off);
        off += g.attributes.position.array.length;
        g.dispose();
      }
      const m = new THREE.BufferGeometry();
      m.setAttribute('position', new THREE.BufferAttribute(pos, 3));
      m.setAttribute('normal', new THREE.BufferAttribute(nor, 3));
      return m;
    }

    function buildPartGeometry() {
      const p = state.part;
      const d1 = p.d1 * SCALE;
      const d2 = Math.max(0, p.d2) * SCALE;
      const d3 = p.d3 * SCALE;

      if (p.shape === 'box') {
        const w = d1;
        const l = d2;
        const h = d3;
        const wall = Math.max(0, (p.d4 || 0) * SCALE);
        // Render hollow box/housing when wall thickness is specified
        if (wall > 0 && wall * 2 < Math.min(w, l)) {
          const sh = new THREE.Shape();
          sh.moveTo(-w / 2, -l / 2);
          sh.lineTo(w / 2, -l / 2);
          sh.lineTo(w / 2, l / 2);
          sh.lineTo(-w / 2, l / 2);
          sh.closePath();

          const iw = w / 2 - wall;
          const il = l / 2 - wall;
          const hole = new THREE.Path();
          hole.moveTo(-iw, -il);
          hole.lineTo(-iw, il);
          hole.lineTo(iw, il);
          hole.lineTo(iw, -il);
          hole.closePath();
          sh.holes.push(hole);

          const bevelSz = Math.min(wall * 0.15, 0.04);
          const geo = new THREE.ExtrudeGeometry(sh, {
            depth: h,
            bevelEnabled: false, curveSegments: 8,
            bevelThickness: Math.min(h * 0.03, bevelSz),
            bevelSize: bevelSz,
            bevelSegments: 1
          });
          geo.rotateX(-Math.PI / 2);
          geo.translate(0, -h / 2, 0);
          return geo;
        }
        return new THREE.BoxGeometry(w, h, l);
      }
      if (p.shape === 'bolt') {
        const hr = d1 / Math.sqrt(3);
        const hh = p.d4 * SCALE;
        const sr = d2 / 2, sl = d3;
        const tot = hh + sl;
        const g1 = new THREE.CylinderGeometry(hr, hr, hh, 6);
        g1.translate(0, tot / 2 - hh / 2, 0);
        const g2 = new THREE.CylinderGeometry(sr, sr, sl, 10);
        g2.translate(0, -tot / 2 + sl / 2, 0);
        return mergeGeometries([g1, g2]);
      }
      if (p.shape === 'nut') {
        const apothem = d1 / 2;
        const outerR = d1 / Math.sqrt(3);
        const innerR = Math.max(0, Math.min(apothem, d2 / 2));
        const wallT = Math.max(0.04, apothem - innerR);
        const bevelSz = Math.min(outerR * 0.03, wallT * 0.22);
        const bevelTh = Math.min(d3 * 0.04, wallT * 0.22);
        const sh = new THREE.Shape();
        for (let i = 0; i < 6; i++) {
          const ang = (i / 6) * Math.PI * 2;
          const x = Math.cos(ang) * outerR, y = Math.sin(ang) * outerR;
          if (i === 0) sh.moveTo(x, y); else sh.lineTo(x, y);
        }
        sh.closePath();
        if (innerR > 0) {
          const hole = new THREE.Path();
          hole.absarc(0, 0, innerR, 0, Math.PI * 2, true);
          sh.holes.push(hole);
        }
        const geo = new THREE.ExtrudeGeometry(sh, { depth: d3, bevelEnabled: false, curveSegments: 8, bevelThickness: bevelTh, bevelSize: bevelSz, bevelSegments: 1 });
        geo.rotateX(-Math.PI / 2);
        geo.translate(0, -d3 / 2, 0);
        return geo;
      }

      // Cylinder / Cushion (supports arbitrary thin or solid wall thickness)
      const outerR = d1 / 2;
      const innerR = Math.max(0, Math.min(outerR, d2 / 2));
      const wallT = Math.max(0.04, outerR - innerR);
      const bevelSz = Math.min(outerR * 0.025, wallT * 0.22);
      const bevelTh = Math.min(d3 * 0.03, wallT * 0.22);
      const sh = new THREE.Shape();
      sh.absarc(0, 0, outerR, 0, Math.PI * 2, false);
      if (innerR > 0) {
        const hole = new THREE.Path();
        hole.absarc(0, 0, innerR, 0, Math.PI * 2, true);
        sh.holes.push(hole);
      }
      const geo = new THREE.ExtrudeGeometry(sh, { depth: d3, bevelEnabled: false, curveSegments: 8, bevelThickness: bevelTh, bevelSize: bevelSz, bevelSegments: 1 });
      geo.rotateX(-Math.PI / 2);
      geo.translate(0, -d3 / 2, 0);
      return geo;
    }

    function disposeGroup(grp) {
      if (!grp) return;
      scene.remove(grp);
      grp.traverse(o => {
        if (o.geometry) o.geometry.dispose();
        if (o.material) {
          if (Array.isArray(o.material)) o.material.forEach(m => m.dispose());
          else o.material.dispose();
        }
      });
    }

    function buildBinMesh() {
      disposeGroup(binGroup);
      binGroup = new THREE.Group();
      const b = state.bin;
      const bw = b.wb * SCALE, bl = b.lb * SCALE;
      const tw = (b.isTapered ? b.wt : b.wb) * SCALE;
      const tl = (b.isTapered ? b.lt : b.lb) * SCALE;
      const h = b.H * SCALE;
      const wallT = 0.35;

      const isTrans = state.transparentBin;
      const wallMat = new THREE.MeshStandardMaterial({
        color: 0x1d4ed8,
        roughness: 0.36,
        metalness: 0.06,
        transparent: isTrans,
        opacity: isTrans ? 0.30 : 1.0,
        side: THREE.DoubleSide,
        depthWrite: !isTrans
      });
      const floorMat = new THREE.MeshStandardMaterial({ color: 0x173ea6, roughness: 0.45 });

      const floor = new THREE.Mesh(new THREE.BoxGeometry(bw + wallT * 2, wallT, bl + wallT * 2), floorMat);
      floor.position.y = -wallT / 2;
      floor.receiveShadow = true;
      binGroup.add(floor);

      function makeQuad(p0, p1, p2, p3) {
        const g = new THREE.BufferGeometry();
        g.setAttribute('position', new THREE.BufferAttribute(new Float32Array([...p0, ...p1, ...p2, ...p0, ...p2, ...p3]), 3));
        g.computeVertexNormals();
        return new THREE.Mesh(g, wallMat);
      }

      const bhw = bw / 2, bhl = bl / 2, thw = tw / 2, thl = tl / 2;
      binGroup.add(makeQuad([-bhw, 0, -bhl], [bhw, 0, -bhl], [thw, h, -thl], [-thw, h, -thl]));
      binGroup.add(makeQuad([bhw, 0, bhl], [-bhw, 0, bhl], [-thw, h, thl], [thw, h, thl]));
      binGroup.add(makeQuad([-bhw, 0, bhl], [-bhw, 0, -bhl], [-thw, h, -thl], [-thw, h, thl]));
      binGroup.add(makeQuad([bhw, 0, -bhl], [bhw, 0, bhl], [thw, h, thl], [thw, h, -thl]));

      // Upper rim
      const rimMat = new THREE.MeshStandardMaterial({ color: 0x2563eb, roughness: 0.3 });
      const rw = 0.7, rh = 0.4;
      const rB = new THREE.Mesh(new THREE.BoxGeometry(tw + rw * 2, rh, rw), rimMat); rB.position.set(0, h, -thl - rw / 2);
      const rF = new THREE.Mesh(new THREE.BoxGeometry(tw + rw * 2, rh, rw), rimMat); rF.position.set(0, h, thl + rw / 2);
      const rL = new THREE.Mesh(new THREE.BoxGeometry(rw, rh, tl), rimMat); rL.position.set(-thw - rw / 2, h, 0);
      const rR = new THREE.Mesh(new THREE.BoxGeometry(rw, rh, tl), rimMat); rR.position.set(thw + rw / 2, h, 0);
      binGroup.add(rB, rF, rL, rR);

      // Edge lines
      const edges = [
        new THREE.Vector3(-bhw, 0, -bhl), new THREE.Vector3(bhw, 0, -bhl),
        new THREE.Vector3(bhw, 0, -bhl), new THREE.Vector3(bhw, 0, bhl),
        new THREE.Vector3(bhw, 0, bhl), new THREE.Vector3(-bhw, 0, bhl),
        new THREE.Vector3(-bhw, 0, bhl), new THREE.Vector3(-bhw, 0, -bhl),
        new THREE.Vector3(-bhw, 0, -bhl), new THREE.Vector3(-thw, h, -thl),
        new THREE.Vector3(bhw, 0, -bhl), new THREE.Vector3(thw, h, -thl),
        new THREE.Vector3(bhw, 0, bhl), new THREE.Vector3(thw, h, thl),
        new THREE.Vector3(-bhw, 0, bhl), new THREE.Vector3(-thw, h, thl)
      ];
      binGroup.add(new THREE.LineSegments(
        new THREE.BufferGeometry().setFromPoints(edges),
        new THREE.LineBasicMaterial({ color: 0x60a5fa, transparent: true, opacity: 0.45 })
      ));

      scene.add(binGroup);
    }

    // Computes local surface height (cm) based on selected distribution profile
    function getSurfaceHeightCm(u, v) {
      return state.fillH*SCALE*profileScale(state.dist,u,v);
    }

    // Translucent 3D height/distribution surface mesh
    function buildDistributionSurface() {
      disposeGroup(planeGroup);
      if (!state.showPlane || !state.fillH) return;
      planeGroup = new THREE.Group();

      const b = state.bin;
      const ratio = Math.min(1, Math.max(0, state.fillH / b.H));
      const wt = b.isTapered ? b.wt : b.wb;
      const lt = b.isTapered ? b.lt : b.lb;
      const w = (b.wb + (wt - b.wb) * ratio) * SCALE;
      const l = (b.lb + (lt - b.lb) * ratio) * SCALE;

      const geo = new THREE.PlaneGeometry(w, l, 12, 12);
      geo.rotateX(-Math.PI / 2);
      const pos = geo.attributes.position;
      for (let i = 0; i < pos.count; i++) {
        const x = pos.getX(i);
        const z = pos.getZ(i);
        const u = w > 0 ? x / (w / 2) : 0;
        const v = l > 0 ? z / (l / 2) : 0;
        const y=getSurfaceHeightCm(u,v);
        pos.setXYZ(i,u*(b.wb+(wt-b.wb)*y/(b.H*SCALE))*SCALE/2,y,v*(b.lb+(lt-b.lb)*y/(b.H*SCALE))*SCALE/2);
      }
      geo.computeVertexNormals();

      const mat = new THREE.MeshBasicMaterial({
        color: 0x38bdf8,
        transparent: true,
        opacity: 0.16,
        side: THREE.DoubleSide,
        depthWrite: false
      });
      planeGroup.add(new THREE.Mesh(geo, mat));

      const wire = new THREE.Mesh(geo, new THREE.MeshBasicMaterial({
        color: 0x38bdf8,
        wireframe: true,
        transparent: true,
        opacity: 0.35
      }));
      planeGroup.add(wire);

      scene.add(planeGroup);
    }

    function rebuildParts3D(estCount) {
      const renderCount = Math.min(estCount, MAX_RENDER);
      document.getElementById('cap-notice').classList.toggle('hidden', estCount <= MAX_RENDER);

      if (partMesh) {
        scene.remove(partMesh);
        partMesh.geometry.dispose();
        partMesh.material.dispose();
      }

      const geo = buildPartGeometry();
      const isMetal = state.part.shape === 'bolt' || state.part.shape === 'nut';
      const mat = new THREE.MeshStandardMaterial({
        color: new THREE.Color(state.part.color || '#d96b1f'),
        roughness: isMetal ? 0.32 : 0.45,
        metalness: isMetal ? 0.55 : 0.08
      });

      partMesh = new THREE.InstancedMesh(geo, mat, MAX_RENDER);
      partMesh.castShadow = true;
      partMesh.receiveShadow = true;
      partMesh.frustumCulled = false;
      partMesh.count = renderCount;

      if (renderCount === 0) {
        scene.add(partMesh);
        return;
      }

      const rng = createRNG(state.seed);
      const dummy = new THREE.Object3D();
      const b = state.bin;
      const binH = b.H * SCALE;
      const wt = b.isTapered ? b.wt : b.wb;
      const lt = b.isTapered ? b.lt : b.lb;

      const maxPartDim = Math.max(state.part.d1, state.part.d2, state.part.d3) * SCALE;
      const colR = Math.max(0.25, maxPartDim * 0.42);
      const minDist = colR * 1.85;
      const minDistSq = minDist * minDist;
      const wallMargin = colR * 1.02;
      const floorY = Math.max(0.25, colR * 0.68);

      function getHalfBounds(y) {
        const t = Math.max(0, Math.min(1, y / binH));
        return {
          hw: ((b.wb + (wt - b.wb) * t) * SCALE) / 2,
          hl: ((b.lb + (lt - b.lb) * t) * SCALE) / 2
        };
      }

      const items = [];
      for (let i = 0; i < renderCount; i++) {
        // Sample (u, v) in [-1, 1] and cap height by distribution surface
        const u = rng() * 2 - 1;
        const v = rng() * 2 - 1;
        const maxLocalY = Math.max(floorY, getSurfaceHeightCm(u, v) - colR * 0.25);
        const y = floorY + rng() * Math.max(0.1, maxLocalY - floorY);
        const { hw, hl } = getHalfBounds(y);
        const x = u * Math.max(0.05, hw - wallMargin);
        const z = v * Math.max(0.05, hl - wallMargin);

        items.push({
          x, y, z,
          rx: rng() * Math.PI * 2,
          ry: rng() * Math.PI * 2,
          rz: rng() * Math.PI * 2
        });
      }

      // Fast collision relaxation
      const iters = renderCount > 650 ? 3 : (renderCount > 250 ? 6 : 10);
      for (let it = 0; it < iters; it++) {
        for (let i = 0; i < items.length; i++) {
          const a = items[i];
          const endJ = renderCount > 400 ? Math.min(items.length, i + 65) : items.length;
          for (let j = i + 1; j < endJ; j++) {
            const bItem = items[j];
            const dx = bItem.x - a.x, dy = bItem.y - a.y, dz = bItem.z - a.z;
            const d2 = dx * dx + dy * dy + dz * dz;
            if (d2 < minDistSq && d2 > 0.0001) {
              const d = Math.sqrt(d2);
              const push = (minDist - d) * 0.36;
              const nx = dx / d, ny = dy / d, nz = dz / d;
              a.x -= nx * push; a.y -= ny * push * 0.45; a.z -= nz * push;
              bItem.x += nx * push; bItem.y += ny * push * 0.45; bItem.z += nz * push;
            }
          }
        }
        for (let i = 0; i < items.length; i++) {
          const p = items[i];
          const { hw, hl } = getHalfBounds(p.y);
          const mx = Math.max(0.05, hw - wallMargin);
          const mz = Math.max(0.05, hl - wallMargin);
          p.x = Math.max(-mx, Math.min(mx, p.x));
          p.z = Math.max(-mz, Math.min(mz, p.z));
          const u = mx > 0 ? p.x / mx : 0;
          const v = mz > 0 ? p.z / mz : 0;
          const maxLocalY = Math.max(floorY, getSurfaceHeightCm(u, v) - colR * 0.2);
          p.y = Math.max(floorY, Math.min(maxLocalY, p.y - 0.03));
        }
      }

      for (let i = 0; i < items.length; i++) {
        const p = items[i];
        dummy.position.set(p.x, p.y, p.z);
        dummy.rotation.set(p.rx, p.ry, p.rz);
        dummy.updateMatrix();
        partMesh.setMatrixAt(i, dummy.matrix);
      }
      partMesh.instanceMatrix.needsUpdate = true;
      scene.add(partMesh);
    }
    function initThree() {
      const container = document.getElementById('canvas-wrapper');
      container.innerHTML = '';
      scene = new THREE.Scene();
      scene.background = new THREE.Color(0x0b1c32);

      camera = new THREE.PerspectiveCamera(40, container.clientWidth / container.clientHeight, 0.02, 20000);
      renderer = new THREE.WebGLRenderer({ antialias: true, powerPreference: 'default' });
      renderer.setSize(container.clientWidth, container.clientHeight);
      renderer.setPixelRatio(Math.min(window.devicePixelRatio, 1.5));
      renderer.shadowMap.enabled = false;
      container.appendChild(renderer.domElement);

      controls = new THREE.OrbitControls(camera, renderer.domElement);
      controls.enableDamping = false;
      controls.dampingFactor = 0.06;

      scene.add(new THREE.HemisphereLight(0xe2e8f0, 0x0f172a, 0.7));
      const dir = new THREE.DirectionalLight(0xfff7ed, 0.85);
      dir.position.set(35, 65, 40);
      dir.castShadow = true;
      scene.add(dir);

      const fill = new THREE.DirectionalLight(0x93c5fd, 0.35);
      fill.position.set(-40, 25, -35);
      scene.add(fill);

      const grid = new THREE.GridHelper(120, 24, 0x1e293b, 0x0f172a);
      grid.position.y = -0.4;
      scene.add(grid);

    }
const $=id=>document.getElementById(id);
const fields=[
 ['외경','내경','높이'],
 ['가로','세로','높이','벽 두께'],
 ['머리 대변','축 지름','축 길이','머리 두께'],
 ['대변','내경','두께']
];
const format=n=>n.toLocaleString('ko-KR');
const scale=()=>state.unit==='cm'?10:1;
const display=v=>Number((v/scale()).toFixed(7));
let shape=0, sample=null, timer, view='iso', ready=false, valid=false;
const paint=()=>{if(ready)renderer.render(scene,camera)};
function drawView(mode){
 view=mode;
 if(!ready)return;
 const b=state.bin,h=b.H*SCALE;
 const w=Math.max(b.wb,b.isTapered?b.wt:0)*SCALE,l=Math.max(b.lb,b.isTapered?b.lt:0)*SCALE;
 const r=Math.hypot(w,h,l)/2;
 const distance=1.04*r/Math.sin(Math.atan(Math.tan(Math.PI/9)*Math.min(1,camera.aspect)));
 controls.target.set(0,h/2,0);
 camera.position.set(...(mode==='top'?[0,1,0.0001]:mode==='side'?[1,0,0]:[1,.95,.66]));
 camera.position.setLength(distance).add(controls.target);
 controls.minDistance=r*.3;controls.maxDistance=distance*3;
 controls.update();paint();
}
function fallback(){
 ready=false;
 $('canvas-wrapper').textContent='이 기기에서는 3D를 표시할 수 없습니다. 수량 계산은 계속 사용할 수 있어요.';
 $('views').hidden=true;document.querySelector('.checks').hidden=true;
}
function preview(refit=false){
 clearTimeout(timer);
 if(!ready||!valid)return;
 timer=setTimeout(()=>{
   if(!ready||!valid)return;
   try{
    buildBinMesh();buildDistributionSurface();rebuildParts3D(Number($('count').dataset.n));
    if(refit)drawView(view);else paint();
   }catch(e){fallback()}
 },95);
}
function fieldRow(id,entries,data){
 const row=$(id);
 row.replaceChildren();row.classList.toggle('four',entries.length===4);
 for(const [key,name] of entries){
   const label=document.createElement('label'),input=document.createElement('input');
   input.type='number';input.step='any';input.inputMode='decimal';input.id=key;input.value=display(data[key]);
   label.textContent=name;label.append(input);row.append(label);
 }
}
function buttons(id,key,value){
 for(const button of $(id).querySelectorAll('button'))button.setAttribute('aria-pressed',String(button.dataset[key]===String(value)));
}
// Measurement guides are schematic. All artwork and labels are fixed constants.
function renderGuide(){
 const guide=$('measure');
 const focus=document.activeElement;
 const selected=$('dims').contains(focus)?Number(focus.id.slice(1)):0;
 const opening=(shape===0||shape===1) && $(shape?'d4':'d2').valueAsNumber>0;
 const key=[shape,opening,selected].join('-');
 if(guide.dataset.key===key)return;
 guide.dataset.key=key;
 const H='#f6faff';
 const lines=(d,color='#346898',fill='none')=>'<path d="'+d+'" fill="'+fill+'" stroke="'+color+'" stroke-width="1.4" stroke-linejoin="round"/>';
 const circle=(x,y,r,fill)=>'<circle cx="'+x+'" cy="'+y+'" r="'+r+'" fill="'+fill+'" stroke="#326698" stroke-width="1.6"/>';
 const tag=(x,y,label,cls='')=>'<text class="'+cls+'" x="'+x+'" y="'+y+'" text-anchor="middle">'+label+'</text>';
 const ext=d=>'<path class="extension" d="'+d+'"/>';
 const dim=(id,x,y,X,Y,tx,ty,extra='',label=fields[shape][id-1])=>{
  const len=Math.hypot(X-x,Y-y),angle=Math.atan2(Y-y,X-x)*180/Math.PI;
  const arrow=Math.min(6,len/3);
  const head='<path d="M0 0L'+arrow+' -3.2v6.4Z" fill="currentColor"/>';
  return '<g data-field="d'+id+'" class="mark'+(selected===id?' active':'')+'">'+extra+
   '<g transform="translate('+x+' '+y+') rotate('+angle+')"><path d="M0 0H'+len+'" stroke="currentColor"/>'+head+
   '<g transform="translate('+len+' 0) rotate(180)">'+head+'</g></g>'+
   '<rect x="'+(tx-33)+'" y="'+(ty-18)+'" width="66" height="26" fill="transparent"/>'+tag(tx,ty,label)+'</g>';
 };
 const defs='<defs><linearGradient id="metal"><stop stop-color="#72afe8"/><stop offset=".35" stop-color="#d1edff"/><stop offset="1" stop-color="#5799de"/></linearGradient><linearGradient id="steel" x2="0" y2="100%"><stop stop-color="#83bdf1"/><stop offset=".38" stop-color="#e4f4ff"/><stop offset="1" stop-color="#69a6de"/></linearGradient></defs>';
 const hex=(x,y)=>lines('M'+x+' '+(y-51)+'l44 25.5v51L'+x+' '+(y+51)+'l-44 -25.5v-51Z','#346898','#b9dfff');
 const note=(x,y,s)=>tag(x,y,s,'part-note');
 let art='',tip='';
 if(shape===0||shape===3){
  const nut=shape===3;
  const open=nut||opening;
  art=note(91,18,'위에서 본 모습')+note(251,18,'옆에서 본 모습');
  art+=nut?hex(91,87):circle(91,87,47,'#b9dfff');
  if(open)art+=circle(91,87,24,H);
  const w=nut?44:47,top=nut?70:55,bottom=174-top;
  art+=lines('M196 '+top+'h90V'+bottom+'h-90Z','#346898','url(#metal)');
  if(nut)art+=lines('M218 70v34M264 70v34','#487ba7');
  if(open)art+='<path d="M217 '+top+'V'+bottom+'M265 '+top+'V'+bottom+'" stroke="#376e9e" stroke-dasharray="4 3"/>';
  art+=dim(1,91-w,147,91+w,147,91,166,ext('M'+(91-w)+' 89v64M'+(91+w)+' 89v64'));
  if(open)art+=dim(2,67,87,115,87,91,77);
  else art+='<g data-field="d2" class="mark'+(selected===2?' active':'')+'">'+tag(91,91,'내경 0')+'</g>';
  art+=dim(3,300,top,300,bottom,300,top-9,ext('M288 '+top+'h18M288 '+bottom+'h18'));
  tip=nut?'대변은 서로 마주 보는 평평한 두 면 사이의 거리예요.':'구멍이 없는 원통은 내경에 0을 입력하세요.';
 }else if(shape===1){
  art=lines('M61 95H225V131H61Z','#316799','#69aceb')+
      lines('M225 95L277 41V77L225 131Z','#316799','#367fc7')+
      lines('M61 95L113 41H277L225 95Z','#316799','#c6e7ff');
  if(opening){
    art+=lines('M99 82L126 54H239L212 82Z','#316799','#659cd0')+
      lines('M99 82L126 54V82Z','#316799','#387abd')+
      lines('M111 82L123 70H223L212 82Z','#316799',H)+
      lines('M140 82H166L153 95H127Z','#d87510','#ffae3b');
  }
  art+=dim(1,61,145,225,145,143,164,ext('M61 133v17M225 133v17'))+
       dim(2,49,87,101,33,49,48,ext('M44 85l14 9M97 30l14 9'))+
       dim(3,293,41,293,77,293,31,ext('M279 41h20M279 77h20'));
  if(opening){
    art+=dim(4,154,82,141,95,173,21,ext('M154 82L205 28H173'));
  }else{
    art+='<g data-field="d4" class="mark'+(selected===4?' active':'')+'">'+tag(190,26,'벽 두께 0')+'</g>';
  }
  tip=opening?'벽 두께는 구멍 가장자리부터 바깥 가장자리까지의 폭이에요.':'가운데가 막혀 있으면 벽 두께는 0입니다. 뚫린 경우 테두리 폭을 입력하세요.';
 }else{
  art=note(64,20,'머리 정면')+hex(64,84)+
    lines('M158 62H296L301 67V101L296 106H158Z','#346898','url(#steel)')+
    lines('M131 41H171V127H131L125 121V47Z','#346898','#a4d2fa')+
    lines('M125 64H171V104H125Z','#346898','#6faee4');
  for(let x=207;x<296;x+=7)art+=lines('M'+x+' 63l-8 42','#548ab8');
  art+=dim(1,20,145,108,145,64,164,ext('M20 112v38M108 112v38'))+
    dim(2,315,62,315,106,297,52,ext('M297 62h24M297 106h24'))+
    dim(3,171,145,301,145,236,164,ext('M171 129v21M301 105v45'))+
    dim(4,125,31,171,31,148,19,ext('M125 26v18M171 26v13'));
  tip='축 길이는 머리 아래부터 끝까지 재세요. 대변은 평평한 두 면 사이의 거리예요.';
 }
 guide.innerHTML=defs+art;
 $('tip').textContent=tip;
 $('dims').querySelectorAll('input').forEach((input,i)=>input.parentNode.classList.toggle('measuring',i===selected-1));
}
$('measure').addEventListener('click',e=>{
 const item=e.target.closest('[data-field]');
 if(!item)return;
 const input=$(item.dataset.field);
 input.focus({preventScroll:true});
 input.select();
});
$('dims').addEventListener('focusin',renderGuide);
$('dims').addEventListener('focusout',()=>requestAnimationFrame(renderGuide));
$('dims').addEventListener('input',renderGuide);

function sync(){
 buttons('units','unit',state.unit);buttons('shapes','index',shape);
 document.querySelectorAll('.unit').forEach(e=>e.textContent=state.unit);
 fieldRow('dims',fields[shape].map((v,i)=>['d'+(i+1),v]),state.part);
 $('measure').dataset.key='';renderGuide();$('color').value=state.part.color;
 const b=state.bin;
 fieldRow('bottom',[['wb','바닥 가로'],['lb','바닥 세로'],['H','통 높이']],b);
 fieldRow('topDims',[['wt','윗면 가로'],['lt','윗면 세로']],b);
 $('topDims').hidden=!b.isTapered;$('taper').checked=b.isTapered;
 $('transparent').checked=state.transparentBin;$('surface').checked=state.showPlane;
 $('fill').value=display(state.fillH);
 update(true);
}
function read(){
 const dim=(id,zero=false)=>{
   const input=$(id),v=input.valueAsNumber*scale();
   if(!Number.isFinite(v)||v>10000||v<(zero?0:.01))throw Error(input.parentNode.firstChild.textContent+' 값을 확인하세요.');
   return v;
 };
 const b=state.bin,p=state.part;
 for(const key of ['wb','lb','H',...(b.isTapered?['wt','lt']:[])])b[key]=dim(key);
 $('limit').textContent=display(b.H)+' '+state.unit;
 $('height').max=b.H;$('height').step='any';
 const name=$('bin').value==='0'?'A 박스 예시':'부품함';
 $('currentBin').textContent=name+' · 바닥 '+display(b.wb)+' × '+display(b.lb)+' '+state.unit;
 const height=$('fill').valueAsNumber*scale();
 if(!Number.isFinite(height)||height<0||height>b.H+1e-7)throw Error('쌓인 높이는 0~'+display(b.H)+' '+state.unit+'로 입력하세요.');
 state.fillH=Math.min(height,b.H);$('height').value=state.fillH;
 p.d1=dim('d1');p.d2=dim('d2',shape===0);p.d3=dim('d3');p.d4=$('d4')?dim('d4',shape===1):0;
 if((shape===0||shape===3)&&p.d2>=p.d1)throw Error('내경은 바깥 치수보다 작아야 합니다.');
 if(shape===1&&p.d4*2>=Math.min(p.d1,p.d2))throw Error('벽 두께는 짧은 변의 절반 미만이어야 합니다.');
 if(shape===2&&p.d2>p.d1)throw Error('축 지름이 머리 대변보다 큽니다.');
 const w=Math.max(b.wb,b.isTapered?b.wt:0),l=Math.max(b.lb,b.isTapered?b.lt:0);
 if(Math.max(p.d1,p.d2,p.d3+(shape===2?p.d4:0))>Math.hypot(w,l,b.H))throw Error('통보다 큰 부품입니다. 단위와 치수를 확인하세요.');
}
function clearSample(){
 sample=null;$('known').disabled=false;$('apply').hidden=false;$('known').value='';$('reference').textContent='';
 $('release').hidden=true;
}
function packingHint(result){
 if(sample)return '표본 수량과 담긴 부피를 기준으로 계산합니다. 부품, 통 또는 쌓인 모양을 바꾸면 자동 계산으로 돌아갑니다.';
 const m=result.model;
 if(!m.resolved)return '길이와 두께 차이가 커서 가상 적재 보정 없이 비슷한 비율의 원통·원판 자료로 추정했습니다.';
 const basis=[state.part.d2?'외경이 같은 원통':'원통·원판','부피가 같은 정육면체','머리까지 포함한 등가 원통','두께가 같은 등가 원판'][shape];
 return basis+' 실험값 기준 · 가상 적재 3회 (총 '+format(m.drops)+'개) · 통 벽면 효과 반영';
}
function update(refit=false){
 clearTimeout(timer);
 valid=false;
 buttons('profile','dist',state.dist);
 $('guide').textContent=state.dist==='flat'?'통을 흔들거나 누르지 말고 윗면을 고르게 편 뒤 바닥부터 높이를 재세요.':state.dist==='mound'?'가운데 가장 높은 곳을 재세요. 가운데가 볼록한 모양을 가정한 추정치입니다.':'높은 쪽을 재세요. 한쪽으로 기울어진 모양을 가정한 추정치입니다.';
 try{
   read();
   if(state.fillH>0&&state.fillH+1e-7<geometry(state.part).min)throw Error('쌓인 높이가 부품 한 개 두께보다 작습니다. 높이와 단위를 확인하세요.');
   const result=computeResult();
   const {estCount:n,fullCount:max,ratio}=result;
   if(!Number.isSafeInteger(max)||max>1e10)throw Error('치수와 단위를 다시 확인하세요.');
   $('packMode').textContent=sample?'표본 기준':'자동 충전율';
   $('percent').textContent=sample?format(sample.count)+'개':(ratio*100).toFixed(1)+'%';
   $('packingHint').textContent=packingHint(result);
   $('count').textContent=format(n);$('count').dataset.n=n;
   $('litres').textContent=format(result.vFill/1000)+' L';$('full').textContent=format(max)+'개';
   $('error').textContent='';valid=true;
 }catch(error){
   $('percent').textContent='—';$('packingHint').textContent='';
   $('count').textContent='—';$('count').dataset.n='';$('error').textContent=error.message;
 }
 $('stats').hidden=!valid;$('apply').disabled=!valid||!state.fillH;
 $('canvas-wrapper').hidden=!valid;$('cap-notice').classList.toggle('hidden',!valid||!ready||Number($('count').dataset.n)<=MAX_RENDER);
 preview(refit);
}
function reset(){
 resetFavorites();
 shape=0;view='iso';clearSample();
 Object.assign(state,{part:{...DEFAULT_PARTS[0]},bin:{...DEFAULT_BINS[0]},dist:'flat',unit:'mm',fillH:60,seed:1234,transparentBin:true,showPlane:true});
 $('bin').value='0';$('cal').open=false;sync();
}
function group(id,key,action){
 $(id).addEventListener('click',e=>{
  const button=e.target.closest('button');
  if(button)action(button.dataset[key]);
 });
}
DEFAULT_BINS.forEach((b,i)=>$('bin').add(new Option(i?b.name:'A 박스 · 파란 부품함 (기본 예시)',i)));
$('bin').add(new Option('직접 입력','custom'));
$('bin').onchange=()=>{
 resetFavorites('bin');
 clearSample();
 if($('bin').value==='custom'){$('wb').focus();update();return}
 state.bin={...DEFAULT_BINS[+$('bin').value]};
 state.fillH=Math.min(state.fillH,state.bin.H);sync();
};
group('units','unit',unit=>{if(valid){state.unit=unit;sync()}});
group('shapes','index',index=>{
 if(shape===+index)return;
 resetFavorites('part');clearSample();shape=+index;state.part={...DEFAULT_PARTS[shape]};sync();
});
group('views','view',drawView);
group('profile','dist',dist=>{if(state.dist!==dist)clearSample();state.dist=dist;update()});
$('fill').oninput=()=>update();
$('height').oninput=e=>{$('fill').value=display(Math.min(state.bin.H,Math.round(e.target.valueAsNumber*10)/10));update()};
$('dims').oninput=()=>{clearSample();update()};
for(const id of ['bottom','topDims'])$(id).oninput=()=>{clearSample();$('bin').value='custom';update(true)};
$('taper').onchange=e=>{
 state.bin.isTapered=e.target.checked;$('topDims').hidden=!state.bin.isTapered;
 $('bin').value='custom';clearSample();update(true);
};
$('color').oninput=e=>{state.part.color=e.target.value;preview()};
$('transparent').onchange=e=>{state.transparentBin=e.target.checked;preview()};
$('surface').onchange=e=>{state.showPlane=e.target.checked;preview()};
$('mix').onclick=()=>{state.seed++;preview()};
$('apply').onclick=()=>{
 const n=$('known').valueAsNumber;
 if(!valid||!state.fillH)return;
 if(!Number.isSafeInteger(n)||n<1||n>1e8){$('known').focus();$('known').reportValidity();return}
 $('known').disabled=true;$('apply').hidden=true;sample={count:n,density:n/computeResult().vFill};
 $('reference').textContent='기준 '+state.fillH.toFixed(2).replace(/\.?0+$/,'')+' mm · '+format(n)+'개. 이제 쌓인 높이만 바꾸세요.';
 $('release').hidden=false;update();
};
$('release').onclick=()=>{clearSample();update()};
// Shared favorites hold only dimensions and part color. Measurement state is local.
const resetFavorites=(()=>{
 const panel=$('favorites'),form=$('favForm'),status=$('favStatus'),retry=$('favRetry');
 const url=location.pathname.replace(/\/+$/,'')+'/favorites';
 const kinds={
   part:{label:'부품',list:$('favPart'),save:$('savePart')},
   bin:{label:'부품함',list:$('favBin'),save:$('saveBin')}
 };
 let records=[],editor='',busy=false,loaded=false;
 const selected=kind=>records.find(item=>item[kind]&&item.id===kinds[kind].list.value);
 function message(text='',error=false,reload=false){
   status.textContent=text;status.classList.toggle('fav-error',error);
   retry.hidden=!reload;status.parentNode.hidden=!text&&!reload;
 }
 function controls(){
   for(const {list,save} of Object.values(kinds)){
     list.disabled=busy||list.length<2;
     if(save)save.disabled=busy||!loaded;
   }
   if(form)for(const control of form.elements)control.disabled=busy;
   retry.disabled=busy;
 }
 function closeEditor(){
   editor='';
   if(!form)return;
   form.hidden=true;form.reset();
   for(const {save} of Object.values(kinds))save.setAttribute('aria-expanded','false');
 }
 function resetSelection(kind){
   closeEditor();
   for(const {list} of (kind?[kinds[kind]]:Object.values(kinds)))list.value='';
   if(retry.hidden&&!busy)message();
 }
 function showList(data,kindSaved){
   const next=data.favorites;
   let stale=false;
   for(const [kind,{label,list}] of Object.entries(kinds)){
     const old=selected(kind),items=next.filter(item=>item[kind]);
     const option=new Option(items.length?label+' 선택':'저장된 '+label+' 없음','');
     list.replaceChildren(option);
     for(const item of items)list.add(new Option(item.name,item.id));
     if(kindSaved===kind&&data.savedId)list.value=data.savedId;
     else if(old){
       if(items.some(item=>item.id===old.id&&item.revision===old.revision))list.value=old.id;
       else stale=true;
     }
   }
   records=next;loaded=true;closeEditor();
   message((kindSaved?kinds[kindSaved].label+' 즐겨찾기를 저장했습니다. ':'')+
       (stale?'변경된 즐겨찾기를 다시 선택하세요.':''));
 }
 async function request(record,kind){
   if(busy)return;
   busy=true;controls();message(record?'저장 중…':'');
   const controller=new AbortController(),timeout=setTimeout(()=>controller.abort(),15000);
   try{
     const options={cache:'no-store',signal:controller.signal,headers:{Accept:'application/json'}};
     if(record){
       options.method='POST';
       options.body=new URLSearchParams({csrf:panel.dataset.csrf,favorite:JSON.stringify(record)});
     }
     const response=await fetch(url,options);
     if(response.redirected||response.status===401||/text\/html/i.test(response.headers.get('content-type')||'')){
       message('접속이 만료되었습니다. 페이지를 새로고침해 주세요.',true,true);return;
     }
     const data=await response.json();
     if(!response.ok){
       message(data.error||'즐겨찾기 요청을 처리하지 못했습니다.',true,response.status!==400);return;
     }
     if(!Array.isArray(data.favorites))throw Error();
     showList(data,kind);
   }catch{
     message(record?'저장 여부를 확인할 수 없습니다. 목록을 다시 불러와 확인하세요.':'즐겨찾기를 불러오지 못했습니다. 연결을 확인하세요.',true,true);
   }finally{
     clearTimeout(timeout);busy=false;controls();
   }
 }
 function load(kind){
   closeEditor();
   const item=selected(kind);
   if(!item){message();return}
   // Preserve even partially typed values on the other side if read() stopped early.
   const inputs=kind==='part'?'#bottom input,#topDims input':'#dims input';
   const pending=valid?[]:Array.from(document.querySelectorAll(inputs),el=>[el.id,el.value]);
   if(kind==='part'){
     shape=DEFAULT_PARTS.findIndex(p=>p.shape===item.part.shape);
     state.part={...item.part};
   }else{
     state.bin={...item.bin};$('bin').value='custom';
   }
   state.fillH=0;clearSample();$('cal').open=false;sync();
   if(pending.length){
     for(const [id,value] of pending)$(id).value=value;
     update(true);
   }
   message(kinds[kind].label+'을 불러왔습니다.');
 }
 // Read the chosen group separately so a missing fill height cannot block a save.
 function snapshot(kind){
   const mm=id=>Number(($(id).valueAsNumber*scale()).toFixed(7));
   if(kind==='part')return {shape:state.part.shape,d1:mm('d1'),d2:mm('d2'),d3:mm('d3'),
     d4:$('d4')?mm('d4'):0,color:$('color').value};
   const wb=mm('wb'),lb=mm('lb'),isTapered=$('taper').checked;
   return {wb,lb,wt:isTapered?mm('wt'):wb,lt:isTapered?mm('lt'):lb,H:mm('H'),isTapered};
 }
 function details(){
   if(!editor)return;
   const d=snapshot(editor);
   let text;
   if(editor==='part'){
     text=['원통·링','사각','볼트','너트'][shape]+' · '+fields[shape].map((title,i)=>title+' '+d['d'+(i+1)]).join(' · ');
   }else{
     text='바닥 '+d.wb+' × '+d.lb+(d.isTapered?' · 윗면 '+d.wt+' × '+d.lt:'')+' · 높이 '+d.H;
   }
   $('favDetails').textContent=text.includes('NaN')?'치수를 모두 입력해 주세요.':text+' mm';
 }
 function openEditor(kind){
   const item=selected(kind);
   closeEditor();message();
   editor=kind;form.hidden=false;
   kinds[kind].save.setAttribute('aria-expanded','true');
   $('favLabel').textContent=kinds[kind].label+' 즐겨찾기 이름';
   $('favName').value=item?item.name:'';
   $('favUpdate').hidden=!item;
   $('favCreate').classList.toggle('primary',!item);
   details();$('favName').focus();$('favName').select();
 }
 function submit(edit){
   if(!editor||busy)return;
   const name=$('favName').value.trim(),data=snapshot(editor);
   if(!name){message('이름을 입력해 주세요.',true);$('favName').focus();return}
   if(Object.values(data).some(Number.isNaN)){message('치수를 모두 입력해 주세요.',true);return}
   const record={name,[editor]:data};
   if(edit){
     const item=selected(editor);
     if(!item)return;
     record.id=item.id;record.revision=item.revision;
   }
   request(record,editor);
 }
 for(const [kind,{list,save}] of Object.entries(kinds)){
   list.onchange=()=>load(kind);
   if(save)save.onclick=()=>openEditor(kind);
 }
 if(form){
   form.onsubmit=e=>{e.preventDefault();submit(false)};
   $('favUpdate').onclick=()=>submit(true);
   $('favCancel').onclick=()=>{
     const button=kinds[editor].save;
     closeEditor();button.focus();if(retry.hidden)message();
   };
   form.onkeydown=e=>{if(e.key==='Escape'&&!e.isComposing)$('favCancel').click()};
   for(const id of ['dims','bottom','topDims','taper','shapes','bin']){
     $(id).addEventListener(id==='shapes'?'click':'input',()=>queueMicrotask(details));
   }
 }
 retry.onclick=()=>request();
 window.addEventListener('pageshow',e=>{if(e.persisted)request()});
 request();
 return resetSelection;
})();
$('reset').onclick=reset;
window.addEventListener('pageshow',e=>{if(e.persisted)reset()});
reset();
window.addEventListener('DOMContentLoaded',()=>{
 try{
   if(!window.WebGLRenderingContext||!document.createElement('canvas').getContext('webgl'))return fallback();
   initThree();ready=true;
   controls.addEventListener('change',paint);
   renderer.domElement.addEventListener('webglcontextlost',fallback,{once:true});
   const resize=()=>{
    const el=$('canvas-wrapper');
    if(!ready||!el.clientWidth||!el.clientHeight)return;
    camera.aspect=el.clientWidth/el.clientHeight;camera.updateProjectionMatrix();
    renderer.setSize(el.clientWidth,el.clientHeight);drawView(view);
   };
   if(window.ResizeObserver)new ResizeObserver(resize).observe($('canvas-wrapper'));
   else window.addEventListener('resize',resize);
   resize();preview(true);
 }catch(e){fallback()}
});
})();
