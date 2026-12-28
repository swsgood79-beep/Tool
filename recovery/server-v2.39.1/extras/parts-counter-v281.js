(()=>{
'use strict';
    const SCALE = 0.1; // Three.js World Scale: 1 unit = 10 mm (1 cm)
    const MAX_RENDER = 2500;

    const DIST_CONFIG = {
      flat:  { factor: 1.00, label: '전체 균일 (100%)' },
      mound: { factor: 0.85, label: '중앙 볼록 (85%)' },
      tilt:  { factor: 0.80, label: '한쪽 쏠림 (80%)' }
    };

    const DEFAULT_BINS = [
      { id: 'bin_blue',   name: '파란 부품함 (사진 실측)', wb: 210, lb: 350, wt: 245, lt: 385, H: 180, isTapered: true },
      { id: 'bin_rect_m', name: '직각 중형통 (230×365)',   wb: 230, lb: 365, wt: 230, lt: 365, H: 160, isTapered: false },
      { id: 'bin_rect_s', name: '직각 소형통 (150×250)',   wb: 150, lb: 250, wt: 150, lt: 250, H: 120, isTapered: false },
      { id: 'bin_rect_l', name: '직각 대형통 (320×480)',   wb: 320, lb: 480, wt: 320, lt: 480, H: 220, isTapered: false }
    ];

    const DEFAULT_PARTS = [
      { id: 'part_cushion', name: '주황색 쿠션 (Ø35×18.5)', shape: 'cylinder', d1: 35, d2: 19, d3: 18.5, d4: 0,   color: '#d96b1f', packing: 60 },
      { id: 'part_block',   name: '사각 블록 (25×20×15)',   shape: 'box',      d1: 25, d2: 20, d3: 15,   d4: 0,   color: '#3b82f6', packing: 62 },
      { id: 'part_bolt',    name: 'M8 볼트 (L40)',          shape: 'bolt',     d1: 13, d2: 8,  d3: 40,   d4: 5.5, color: '#94a3b8', packing: 45 },
      { id: 'part_nut',     name: 'M10 육각너트',           shape: 'nut',      d1: 17, d2: 10, d3: 8,    d4: 0,   color: '#64748b', packing: 58 }
    ];

    const state = {
      unit: 'mm',
      selectedBinId: 'bin_blue',
      selectedPartId: 'part_cushion',
      bin: { wb: 210, lb: 350, wt: 245, lt: 385, H: 180, isTapered: true },
      part: { shape: 'cylinder', d1: 35, d2: 19, d3: 18.5, d4: 0, color: '#d96b1f' },
      fillH: 60,
      packing: 60,
      dist: 'flat',
      transparentBin: true,
      showPlane: true,
      seed: 1234
    };
    function calcBinVolumeCm3(h_mm) {
      const b = state.bin;
      const h = Math.max(0, Math.min(b.H, h_mm));
      const wt = b.isTapered ? b.wt : b.wb;
      const lt = b.isTapered ? b.lt : b.lb;
      const ratio = b.H > 0 ? h / b.H : 0;
      const wh = b.wb + (wt - b.wb) * ratio;
      const lh = b.lb + (lt - b.lb) * ratio;
      const volMm3 = (h / 6) * (b.wb * b.lb + wh * lh + (b.wb + wh) * (b.lb + lh));
      return volMm3 / 1000.0;
    }

    // Bounding & effective single-part volume (cm³), accounting for exact thickness & hollow wall nesting
    function calcPartVolumeDetailsCm3() {
      const p = state.part;
      const d1 = p.d1, d2 = Math.max(0, p.d2), d3 = p.d3;
      const d4 = Math.max(0, p.d4 != null ? p.d4 : 0);

      if (p.shape === 'cylinder') {
        const outerR = d1 / 2;
        const innerR = Math.min(outerR, d2 / 2);
        const vOuter = (Math.PI * outerR * outerR * d3) / 1000.0;
        const vSolid = (Math.PI * Math.max(0, outerR * outerR - innerR * innerR) * d3) / 1000.0;
        const vHole = Math.max(0, vOuter - vSolid);
        // Thinner wall (larger hole-to-OD ratio) allows neighboring parts to partially nest inside the hole
        const holeRatio = outerR > 0 ? innerR / outerR : 0;
        const nestFactor = 0.70 * Math.pow(holeRatio, 1.8);
        const vEffective = vSolid + vHole * (1 - nestFactor);
        return { vOuter, vSolid, vPart: Math.max(0, vEffective) };
      } else if (p.shape === 'box') {
        const w = d1, l = d2, h = d3;
        const vOuter = (w * l * h) / 1000.0;
        // d4 > 0 represents hollow box/frame wall thickness; d4 === 0 is a solid block
        if (d4 > 0 && d4 * 2 < Math.min(w, l)) {
          const inW = Math.max(0, w - 2 * d4);
          const inL = Math.max(0, l - 2 * d4);
          const vHollow = (inW * inL * h) / 1000.0;
          const vSolid = Math.max(0, vOuter - vHollow);
          const cavityRatio = Math.sqrt((inW * inL) / (w * l));
          const nestFactor = 0.65 * Math.pow(cavityRatio, 1.8);
          const vEffective = vSolid + vHollow * (1 - nestFactor);
          return { vOuter, vSolid, vPart: Math.max(0, vEffective) };
        }
        return { vOuter, vSolid: vOuter, vPart: vOuter };
      } else if (p.shape === 'bolt') {
        // d1=headD, d4=head thickness(height), d2=shaftD, d3=shaftL
        const hr = d1 / Math.sqrt(3);
        const hh = p.d4;
        const sr = d2 / 2;
        // Hex head prism volume + cylindrical shaft volume
        const vHead = ((Math.sqrt(3) / 2) * d1 * d1 * hh) / 1000.0;
        const vShaft = (Math.PI * sr * sr * d3) / 1000.0;
        const v = vHead + vShaft;
        return { vOuter: v, vSolid: v, vPart: Math.max(0, v) };
      } else if (p.shape === 'nut') {
        // d1=across-flats OD, d2=hole ID, d3=nut thickness(height)
        const apothem = d1 / 2;
        const ir = Math.min(apothem, d2 / 2);
        const vOuter = ((Math.sqrt(3) / 2) * d1 * d1 * d3) / 1000.0;
        const vHole = (Math.PI * ir * ir * d3) / 1000.0;
        const vSolid = Math.max(0, vOuter - vHole);
        const holeRatio = apothem > 0 ? ir / apothem : 0;
        const nestFactor = 0.55 * Math.pow(holeRatio, 1.8);
        const vEffective = vSolid + vHole * (1 - nestFactor);
        return { vOuter, vSolid, vPart: Math.max(0, vEffective) };
      }
      return { vOuter: 15, vSolid: 15, vPart: 15 };
    }

    function computeResult() {
      const distFactor = DIST_CONFIG[state.dist].factor;
      const packRatio = state.packing / 100.0;
      const { vOuter, vSolid, vPart } = calcPartVolumeDetailsCm3();
      const vEff = vPart / Math.max(0.15, packRatio);

      // Apply distribution profile factor to effective filled volume
      const vFill = calcBinVolumeCm3(state.fillH) * distFactor;
      const vFull = calcBinVolumeCm3(state.bin.H);

      const estCount = Math.max(0, Math.round(vFill / vEff));
      const fullCount = Math.max(0, Math.round(vFull / vEff));

      return { vOuter, vSolid, vPart, vEff, vFill, estCount, fullCount };
    }

    /**
     * =========================================================================
     * 4. THREE.JS 3D SCENE, BIN, DISTRIBUTION SURFACE & INSTANCED PARTS
     * =========================================================================
     */
    let scene, camera, renderer, controls;
    let binGroup = null, planeGroup = null, partMesh = null;

    function createRNG(seed) {
      let a = seed >>> 0;
      return function () {
        a |= 0; a = (a + 0x6D2B79F5) | 0;
        let t = Math.imul(a ^ (a >>> 15), 1 | a);
        t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
        return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
      };
    }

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
      // u in [-1, 1] (width), v in [-1, 1] (length)
      const baseH = state.fillH * SCALE;
      if (state.dist === 'mound') {
        const drop = 0.22 * (u * u + v * v);
        return Math.max(0.2, baseH * (1 - drop));
      }
      if (state.dist === 'tilt') {
        return Math.max(0.2, baseH * (0.80 + 0.20 * v));
      }
      return baseH;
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
        pos.setY(i, getSurfaceHeightCm(u, v));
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
 $('packing').value=state.packing;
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
 sample=null;$('known').disabled=false;$('apply').hidden=false;$('known').value='';$('reference').textContent='';$('packing').disabled=false;
 $('rates').hidden=false;$('release').hidden=true;
}
function update(refit=false){
 clearTimeout(timer);
 valid=false;
 buttons('profile','dist',state.dist);buttons('rates','pct',state.packing);
 $('guide').textContent=state.dist==='flat'?'통 안쪽 바닥부터 부품 윗면까지 재세요.':state.dist==='mound'?'가운데 가장 높은 곳을 재세요. 담긴 부피의 85%를 사용합니다.':'높은 쪽을 재세요. 담긴 부피의 80%를 사용합니다.';
 $('percent').textContent=sample?'표본 적용 중':state.packing+'%';
 try{
   read();
   const result=computeResult();
   const n=sample?Math.round(result.vFill*sample.density):result.estCount;
   const max=sample?Math.round(calcBinVolumeCm3(state.bin.H)*sample.density):result.fullCount;
   if(!Number.isSafeInteger(max)||max>1e10)throw Error('치수와 단위를 다시 확인하세요.');
   $('count').textContent=format(n);$('count').dataset.n=n;
   $('litres').textContent=format(result.vFill/1000)+' L';$('full').textContent=format(max)+'개';
   $('error').textContent='';valid=true;
 }catch(error){
   $('count').textContent='—';$('count').dataset.n='';$('error').textContent=error.message;
 }
 $('stats').hidden=!valid;$('apply').disabled=!valid||!state.fillH;
 $('canvas-wrapper').hidden=!valid;$('cap-notice').classList.toggle('hidden',!valid||!ready||Number($('count').dataset.n)<=MAX_RENDER);
 preview(refit);
}
function reset(){
 shape=0;view='iso';clearSample();
 Object.assign(state,{part:{...DEFAULT_PARTS[0]},bin:{...DEFAULT_BINS[0]},packing:60,dist:'flat',unit:'mm',fillH:60,seed:1234,transparentBin:true,showPlane:true});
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
 clearSample();
 if($('bin').value==='custom'){$('wb').focus();update();return}
 state.bin={...DEFAULT_BINS[+$('bin').value]};
 state.fillH=Math.min(state.fillH,state.bin.H);sync();
};
group('units','unit',unit=>{if(valid){state.unit=unit;sync()}});
group('shapes','index',index=>{
 if(shape===+index)return;
 clearSample();shape=+index;state.part={...DEFAULT_PARTS[shape]};state.packing=state.part.packing;sync();
});
group('views','view',drawView);
group('rates','pct',pct=>{$('packing').value=pct;state.packing=+pct;update()});
group('profile','dist',dist=>{if(state.dist!==dist)clearSample();state.dist=dist;update()});
$('packing').oninput=e=>{state.packing=+e.target.value;update()};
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
 $('known').disabled=true;$('apply').hidden=true;sample={density:n/computeResult().vFill};
 $('reference').textContent='기준 '+state.fillH.toFixed(2).replace(/\.?0+$/,'')+' mm · '+format(n)+'개. 이제 쌓인 높이만 바꾸세요.';
 $('packing').disabled=true;$('rates').hidden=true;$('release').hidden=false;update();
};
$('release').onclick=()=>{clearSample();update()};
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
