'use client';

import { useRef, useEffect, useState, useCallback } from 'react';
import * as THREE from 'three';
import * as CANNON from 'cannon-es';
import type { DiceRollResult } from '@/lib/types';

interface DiceOverlayProps {
  dice: string;
  rollLabel: string;
  modifier: number;
  onComplete: (results: DiceRollResult[], total: number) => void;
  visible: boolean;
}

interface ParsedDice {
  count: number;
  sides: number;
  keepHighest?: number;
  keepLowest?: number;
}

function parseDiceExpression(expr: string): ParsedDice {
  const match = expr.match(/^(\d+)?d(\d+)(kh(\d+)|kl(\d+))?$/i);
  if (!match) return { count: 1, sides: 20 };
  return {
    count: match[1] ? parseInt(match[1]) : 1,
    sides: parseInt(match[2]),
    keepHighest: match[4] ? parseInt(match[4]) : undefined,
    keepLowest: match[5] ? parseInt(match[5]) : undefined,
  };
}

function diceTypeFromSides(sides: number): string {
  return `d${sides}`;
}

// =====================================================
// CANVAS TEXTURES — white numbers on colored faces
// =====================================================

function createFaceCanvas(num: number, bgColor: number, size = 256): THREE.CanvasTexture {
  const canvas = document.createElement('canvas');
  canvas.width = size;
  canvas.height = size;
  const ctx = canvas.getContext('2d')!;
  // Background
  const r = (bgColor >> 16) & 0xff, g = (bgColor >> 8) & 0xff, b = bgColor & 0xff;
  ctx.fillStyle = `rgb(${r},${g},${b})`;
  ctx.fillRect(0, 0, size, size);
  // Number — shrink font for multi-digit numbers
  ctx.fillStyle = '#ffffff';
  const fontSize = num >= 10 ? size * 0.32 : size * 0.45;
  ctx.font = `bold ${fontSize}px "Segoe UI", Arial, sans-serif`;
  ctx.textAlign = 'center';
  ctx.textBaseline = 'middle';
  ctx.fillText(String(num), size / 2, size / 2);
  // Underline 6 and 9 to distinguish them
  if (num === 6 || num === 9) {
    const w = ctx.measureText(String(num)).width;
    ctx.fillRect(size / 2 - w / 2, size * 0.72, w, size * 0.03);
  }
  const tex = new THREE.CanvasTexture(canvas);
  tex.colorSpace = THREE.SRGBColorSpace;
  return tex;
}

function createFaceMaterials(faceMap: number[], bgColor: number): THREE.MeshStandardMaterial[] {
  return faceMap.map(num => new THREE.MeshStandardMaterial({
    map: createFaceCanvas(num, bgColor),
    metalness: 0.1,
    roughness: 0.4,
  }));
}

// =====================================================
// DICE COLORS
// =====================================================

const DICE_COLORS: Record<number, number> = {
  4:  0x7744aa,
  6:  0xcc3333,
  8:  0x2288aa,
  10: 0xbb6622,
  12: 0x3366aa,
  20: 0x222244,
};

// =====================================================
// FACE MAPS — geometry face index → die number
// Standard D&D: opposing faces sum to max+1
// =====================================================

function getFaceMap(sides: number): number[] {
  switch (sides) {
    case 4:  return [4, 3, 1, 2];
    case 6:  return [4, 3, 1, 6, 2, 5]; // +x -x +y -y +z -z
    case 8:  return [8, 2, 6, 4, 1, 7, 3, 5];
    case 12: return [1, 12, 2, 11, 3, 10, 4, 9, 5, 8, 6, 7];
    case 20: return [20, 2, 8, 14, 12, 18, 4, 10, 6, 16, 1, 19, 11, 17, 13, 3, 9, 15, 5, 7];
    default: return [20, 2, 8, 14, 12, 18, 4, 10, 6, 16, 1, 19, 11, 17, 13, 3, 9, 15, 5, 7];
  }
}

// =====================================================
// GEOMETRY — with groups + rewritten UVs for textures
// =====================================================

function createDiceGeometry(sides: number, radius: number): THREE.BufferGeometry {
  let geometry: THREE.BufferGeometry;

  switch (sides) {
    case 4:
      geometry = new THREE.TetrahedronGeometry(radius, 0);
      addTriangleGroups(geometry, 4);
      rewriteTriangleUVs(geometry, 4);
      break;
    case 6:
      geometry = new THREE.BoxGeometry(radius * 1.15, radius * 1.15, radius * 1.15);
      // BoxGeometry already has 6 groups with correct UVs
      break;
    case 8:
      geometry = new THREE.OctahedronGeometry(radius, 0);
      addTriangleGroups(geometry, 8);
      rewriteTriangleUVs(geometry, 8);
      break;
    case 12:
      geometry = new THREE.DodecahedronGeometry(radius, 0);
      addPentagonGroups(geometry);
      rewritePentagonUVs(geometry);
      break;
    case 20:
    default:
      geometry = new THREE.IcosahedronGeometry(radius, 0);
      addTriangleGroups(geometry, 20);
      rewriteTriangleUVs(geometry, 20);
      break;
  }

  return geometry;
}

function addTriangleGroups(geometry: THREE.BufferGeometry, faceCount: number): void {
  geometry.clearGroups();
  for (let i = 0; i < faceCount; i++) {
    geometry.addGroup(i * 3, 3, i);
  }
}

function addPentagonGroups(geometry: THREE.BufferGeometry): void {
  // Dodecahedron: 12 pentagons, each triangulated into 3 tris = 9 verts
  geometry.clearGroups();
  for (let i = 0; i < 12; i++) {
    geometry.addGroup(i * 9, 9, i);
  }
}

// Rewrite UVs so each triangular face fills the texture canvas
function rewriteTriangleUVs(geometry: THREE.BufferGeometry, faceCount: number): void {
  const uv = geometry.getAttribute('uv');
  for (let i = 0; i < faceCount; i++) {
    const base = i * 3;
    // Map triangle to fill center of texture: equilateral triangle in UV space
    uv.setXY(base,     0.5, 0.95); // top center
    uv.setXY(base + 1, 0.05, 0.05); // bottom left
    uv.setXY(base + 2, 0.95, 0.05); // bottom right
  }
  uv.needsUpdate = true;
}

// Rewrite UVs for dodecahedron — each pentagon (3 triangles) shares one material
function rewritePentagonUVs(geometry: THREE.BufferGeometry): void {
  const pos = geometry.getAttribute('position');
  const uv = geometry.getAttribute('uv');

  for (let p = 0; p < 12; p++) {
    const base = p * 9; // 3 triangles × 3 verts

    // Find centroid of this pentagon's vertices
    let cx = 0, cy = 0, cz = 0;
    for (let v = 0; v < 9; v++) {
      cx += pos.getX(base + v);
      cy += pos.getY(base + v);
      cz += pos.getZ(base + v);
    }
    cx /= 9; cy /= 9; cz /= 9;

    // Build a local 2D coordinate frame on this face
    // Use the face normal as Z, then construct X and Y tangent vectors
    const normal = new THREE.Vector3(cx, cy, cz).normalize();
    const tangentU = new THREE.Vector3();
    if (Math.abs(normal.y) < 0.9) {
      tangentU.crossVectors(normal, new THREE.Vector3(0, 1, 0)).normalize();
    } else {
      tangentU.crossVectors(normal, new THREE.Vector3(1, 0, 0)).normalize();
    }
    const tangentV = new THREE.Vector3().crossVectors(normal, tangentU).normalize();

    // Project each vertex onto the local 2D plane
    let minU = Infinity, maxU = -Infinity, minV = Infinity, maxV = -Infinity;
    const localCoords: [number, number][] = [];
    for (let v = 0; v < 9; v++) {
      const dx = pos.getX(base + v) - cx;
      const dy = pos.getY(base + v) - cy;
      const dz = pos.getZ(base + v) - cz;
      const u = dx * tangentU.x + dy * tangentU.y + dz * tangentU.z;
      const vv = dx * tangentV.x + dy * tangentV.y + dz * tangentV.z;
      localCoords.push([u, vv]);
      minU = Math.min(minU, u); maxU = Math.max(maxU, u);
      minV = Math.min(minV, vv); maxV = Math.max(maxV, vv);
    }

    // Normalize to 0.1–0.9 range so number stays centered
    const rangeU = maxU - minU || 1;
    const rangeV = maxV - minV || 1;
    for (let v = 0; v < 9; v++) {
      const nu = 0.1 + 0.8 * (localCoords[v][0] - minU) / rangeU;
      const nv = 0.1 + 0.8 * (localCoords[v][1] - minV) / rangeV;
      uv.setXY(base + v, nu, nv);
    }
  }
  uv.needsUpdate = true;
}

// =====================================================
// PHYSICS SHAPES (unchanged approach)
// =====================================================

function getIcosahedronData() {
  const t = (1 + Math.sqrt(5)) / 2;
  const vertices: [number, number, number][] = [
    [-1, t, 0], [1, t, 0], [-1, -t, 0], [1, -t, 0],
    [0, -1, t], [0, 1, t], [0, -1, -t], [0, 1, -t],
    [t, 0, -1], [t, 0, 1], [-t, 0, -1], [-t, 0, 1],
  ];
  const faces: number[][] = [
    [0, 11, 5], [0, 5, 1], [0, 1, 7], [0, 7, 10], [0, 10, 11],
    [1, 5, 9], [5, 11, 4], [11, 10, 2], [10, 7, 6], [7, 1, 8],
    [3, 9, 4], [3, 4, 2], [3, 2, 6], [3, 6, 8], [3, 8, 9],
    [4, 9, 5], [2, 4, 11], [6, 2, 10], [8, 6, 7], [9, 8, 1],
  ];
  return { vertices, faces };
}

function getOctahedronData() {
  const vertices: [number, number, number][] = [
    [1, 0, 0], [-1, 0, 0], [0, 1, 0], [0, -1, 0], [0, 0, 1], [0, 0, -1],
  ];
  const faces: number[][] = [
    [0, 2, 4], [0, 4, 3], [0, 3, 5], [0, 5, 2],
    [1, 4, 2], [1, 3, 4], [1, 5, 3], [1, 2, 5],
  ];
  return { vertices, faces };
}

function getTetrahedronData() {
  const vertices: [number, number, number][] = [
    [1, 1, 1], [1, -1, -1], [-1, 1, -1], [-1, -1, 1],
  ];
  const faces: number[][] = [
    [0, 1, 2], [0, 3, 1], [0, 2, 3], [1, 3, 2],
  ];
  return { vertices, faces };
}

function getDodecahedronData() {
  const t = (1 + Math.sqrt(5)) / 2;
  const r = 1 / t;
  const vertices: [number, number, number][] = [
    [-1, -1, -1], [-1, -1, 1], [-1, 1, -1], [-1, 1, 1],
    [1, -1, -1], [1, -1, 1], [1, 1, -1], [1, 1, 1],
    [0, -r, -t], [0, -r, t], [0, r, -t], [0, r, t],
    [-r, -t, 0], [-r, t, 0], [r, -t, 0], [r, t, 0],
    [-t, 0, -r], [-t, 0, r], [t, 0, -r], [t, 0, r],
  ];
  const faces: number[][] = [
    [3, 11, 7, 15, 13], [3, 13, 2, 16, 17], [3, 17, 1, 9, 11],
    [7, 11, 9, 5, 19], [7, 19, 18, 6, 15], [13, 15, 6, 10, 2],
    [2, 10, 8, 0, 16], [16, 0, 12, 1, 17], [1, 12, 14, 5, 9],
    [5, 14, 4, 18, 19], [18, 4, 8, 10, 6], [0, 8, 4, 14, 12],
  ];
  return { vertices, faces };
}

function createConvexPolyShape(
  vertices: [number, number, number][],
  faces: number[][],
  scale: number
): CANNON.ConvexPolyhedron {
  const verts = vertices.map(v => new CANNON.Vec3(v[0] * scale, v[1] * scale, v[2] * scale));
  return new CANNON.ConvexPolyhedron({ vertices: verts, faces });
}

function createDicePhysicsShape(sides: number, radius: number): CANNON.Shape {
  switch (sides) {
    case 4: {
      const { vertices, faces } = getTetrahedronData();
      return createConvexPolyShape(vertices, faces, radius);
    }
    case 6: {
      const hs = radius * 0.575;
      return new CANNON.Box(new CANNON.Vec3(hs, hs, hs));
    }
    case 8: {
      const { vertices, faces } = getOctahedronData();
      return createConvexPolyShape(vertices, faces, radius);
    }
    case 12: {
      const { vertices, faces } = getDodecahedronData();
      return createConvexPolyShape(vertices, faces, radius);
    }
    case 20:
    default: {
      const { vertices, faces } = getIcosahedronData();
      return createConvexPolyShape(vertices, faces, radius);
    }
  }
}

// =====================================================
// FACE DETECTION — normals from actual geometry
// =====================================================

interface DiceFaceDetector {
  normals: THREE.Vector3[];
  faceMap: number[];
}

function buildFaceDetector(geometry: THREE.BufferGeometry, sides: number): DiceFaceDetector {
  const faceMap = getFaceMap(sides);
  const pos = geometry.getAttribute('position');

  if (sides === 6) {
    // BoxGeometry: fixed axis-aligned normals for 6 groups
    return {
      normals: [
        new THREE.Vector3(1, 0, 0), new THREE.Vector3(-1, 0, 0),
        new THREE.Vector3(0, 1, 0), new THREE.Vector3(0, -1, 0),
        new THREE.Vector3(0, 0, 1), new THREE.Vector3(0, 0, -1),
      ],
      faceMap,
    };
  }

  const vertsPerGroup = sides === 12 ? 9 : 3;
  const groupCount = faceMap.length;
  const normals: THREE.Vector3[] = [];

  for (let g = 0; g < groupCount; g++) {
    const base = g * vertsPerGroup;
    const a = new THREE.Vector3(pos.getX(base), pos.getY(base), pos.getZ(base));
    const b = new THREE.Vector3(pos.getX(base + 1), pos.getY(base + 1), pos.getZ(base + 1));
    const c = new THREE.Vector3(pos.getX(base + 2), pos.getY(base + 2), pos.getZ(base + 2));
    normals.push(
      new THREE.Vector3().crossVectors(
        new THREE.Vector3().subVectors(b, a),
        new THREE.Vector3().subVectors(c, a)
      ).normalize()
    );
  }

  return { normals, faceMap };
}

function readDieFace(body: CANNON.Body, detector: DiceFaceDetector): number {
  const q = new THREE.Quaternion(body.quaternion.x, body.quaternion.y, body.quaternion.z, body.quaternion.w);
  const up = new THREE.Vector3(0, 1, 0);
  let bestDot = -Infinity;
  let bestIdx = 0;

  for (let i = 0; i < detector.normals.length; i++) {
    const worldNormal = detector.normals[i].clone().applyQuaternion(q);
    const dot = worldNormal.dot(up);
    if (dot > bestDot) {
      bestDot = dot;
      bestIdx = i;
    }
  }
  return detector.faceMap[bestIdx];
}

// =====================================================
// BOWL MESH (visual + physics)
// =====================================================

function createBowlGeometry(): THREE.LatheGeometry {
  const pts: THREE.Vector2[] = [];
  const segs = 24;
  for (let i = 0; i <= segs; i++) {
    const t = i / segs;
    if (t < 0.5) {
      // Flat bottom
      pts.push(new THREE.Vector2(t * 2.4, 0));
    } else {
      // Curved wall rising to rim
      const w = (t - 0.5) / 0.5;
      const x = 1.2 + w * 0.6;
      const y = Math.pow(w, 1.8) * 0.8;
      pts.push(new THREE.Vector2(x, y));
    }
  }
  return new THREE.LatheGeometry(pts, 32);
}

// Build bowl physics as compound body: flat floor disc + angled wall segments
function createBowlPhysicsBody(): CANNON.Body {
  const body = new CANNON.Body({ type: CANNON.Body.STATIC });

  // Floor: flat plane at y=0
  const floor = new CANNON.Plane();
  const floorQ = new CANNON.Quaternion();
  floorQ.setFromEuler(-Math.PI / 2, 0, 0);
  body.addShape(floor, new CANNON.Vec3(0, 0, 0), floorQ);

  // Angled wall segments — tilted inward to form bowl curve
  const wallCount = 24;
  const wallThickness = 0.06;
  const wallHeight = 1.0;
  const wallWidth = 0.6;
  const bowlRadius = 1.35;
  const tiltAngle = Math.PI / 3;

  const wallShape = new CANNON.Box(new CANNON.Vec3(wallWidth / 2, wallHeight / 2, wallThickness / 2));

  for (let i = 0; i < wallCount; i++) {
    const angle = (i / wallCount) * Math.PI * 2;
    const x = Math.cos(angle) * bowlRadius;
    const z = Math.sin(angle) * bowlRadius;
    const wallPos = new CANNON.Vec3(x, wallHeight * 0.15, z); // lowered to meet floor

    const wallQ = new CANNON.Quaternion();
    wallQ.setFromEuler(0, -angle + Math.PI / 2, 0);
    const tiltQ = new CANNON.Quaternion();
    tiltQ.setFromEuler(-tiltAngle, 0, 0);
    wallQ.mult(tiltQ, wallQ);

    body.addShape(wallShape, wallPos, wallQ);
  }

  // Ground-level containment ring — short vertical walls at base to catch escaping dice
  const ringCount = 24;
  const ringRadius = 1.1;
  const ringHeight = 0.3;
  const ringShape = new CANNON.Box(new CANNON.Vec3(0.35, ringHeight / 2, 0.04));

  for (let i = 0; i < ringCount; i++) {
    const angle = (i / ringCount) * Math.PI * 2;
    const x = Math.cos(angle) * ringRadius;
    const z = Math.sin(angle) * ringRadius;
    const ringQ = new CANNON.Quaternion();
    ringQ.setFromEuler(0, -angle + Math.PI / 2, 0);
    body.addShape(ringShape, new CANNON.Vec3(x, ringHeight / 2, z), ringQ);
  }

  return body;
}

// =====================================================
// MAIN COMPONENT
// =====================================================

export default function DiceOverlay({ dice, rollLabel, modifier, onComplete, visible }: DiceOverlayProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const sceneRef = useRef<{
    scene: THREE.Scene;
    camera: THREE.PerspectiveCamera;
    renderer: THREE.WebGLRenderer;
    world: CANNON.World;
    diceBodies: CANNON.Body[];
    diceMeshes: THREE.Mesh[];
    detectors: DiceFaceDetector[];
    animId: number;
  } | null>(null);
  const mouseRef = useRef<{ x: number; z: number }>({ x: 0, z: 0 });
  const hoverAnimRef = useRef<number>(0);
  const [phase, setPhase] = useState<'waiting' | 'rolling' | 'settled'>('waiting');
  const [results, setResults] = useState<{ value: number; sides: number; kept: boolean }[]>([]);
  const [total, setTotal] = useState<number>(0);
  const parsedRef = useRef<ParsedDice>(parseDiceExpression(dice));
  const onCompleteRef = useRef(onComplete);
  onCompleteRef.current = onComplete;

  useEffect(() => {
    if (visible) {
      setPhase('waiting');
      setResults([]);
      setTotal(0);
      parsedRef.current = parseDiceExpression(dice);
    }
  }, [visible, dice]);

  // ===== SCENE SETUP =====
  useEffect(() => {
    if (!containerRef.current || !visible) return;

    const container = containerRef.current;
    const width = container.clientWidth;
    const height = container.clientHeight;
    const parsed = parsedRef.current;
    const diceCount = parsed.count;

    // Scene
    const scene = new THREE.Scene();
    scene.background = new THREE.Color(0x0a0a10);

    // Camera — overhead looking into the bowl
    const camera = new THREE.PerspectiveCamera(38, width / height, 0.5, 50);
    camera.position.set(0, 5.5, 1.2);
    camera.lookAt(0, 0, 0);

    // Renderer
    const renderer = new THREE.WebGLRenderer({ antialias: true });
    renderer.setSize(width, height);
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    renderer.shadowMap.enabled = true;
    renderer.shadowMap.type = THREE.PCFSoftShadowMap;
    renderer.toneMapping = THREE.ACESFilmicToneMapping;
    renderer.toneMappingExposure = 1.0;
    container.appendChild(renderer.domElement);

    // --- Lighting ---
    scene.add(new THREE.AmbientLight(0x404060, 0.5));

    const spot = new THREE.SpotLight(0xffeedd, 80);
    spot.position.set(0, 8, 0.5);
    spot.target.position.set(0, 0, 0);
    spot.angle = Math.PI / 6;
    spot.penumbra = 0.5;
    spot.decay = 2;
    spot.castShadow = true;
    spot.shadow.mapSize.width = 2048;
    spot.shadow.mapSize.height = 2048;
    spot.shadow.camera.near = 2;
    spot.shadow.camera.far = 14;
    spot.shadow.bias = -0.0003;
    scene.add(spot);
    scene.add(spot.target);

    scene.add(new THREE.PointLight(0xd4a843, 5, 12, 2).translateX(-3).translateY(2).translateZ(1));

    // --- Bowl ---
    const bowlGeo = createBowlGeometry();
    const bowlMesh = new THREE.Mesh(bowlGeo, new THREE.MeshStandardMaterial({
      color: 0xffffff,
      roughness: 0.85,
      metalness: 0.05,
      side: THREE.DoubleSide,
    }));
    bowlMesh.receiveShadow = true;
    scene.add(bowlMesh);

    // --- Physics ---
    const world = new CANNON.World({ gravity: new CANNON.Vec3(0, -9.8, 0) });
    world.defaultContactMaterial.restitution = 0.2;
    world.defaultContactMaterial.friction = 0.4;

    // Bowl compound physics body (floor + angled wall segments)
    const bowlBody = createBowlPhysicsBody();
    world.addBody(bowlBody);

    // --- Create dice ---
    const dieRadius = diceCount <= 2 ? 0.2 : diceCount <= 4 ? 0.17 : diceCount <= 8 ? 0.14 : 0.11;
    const bgColor = DICE_COLORS[parsed.sides] ?? 0x222244;
    const faceMap = getFaceMap(parsed.sides);
    const sharedMaterials = createFaceMaterials(faceMap, bgColor);

    const diceBodies: CANNON.Body[] = [];
    const diceMeshes: THREE.Mesh[] = [];
    const detectors: DiceFaceDetector[] = [];

    for (let i = 0; i < diceCount; i++) {
      const geometry = createDiceGeometry(parsed.sides, dieRadius);
      const mesh = new THREE.Mesh(geometry, sharedMaterials);
      mesh.castShadow = true;

      // Spawn above bowl rim
      const angle = diceCount === 1 ? 0 : (i / diceCount) * Math.PI * 2;
      const spread = diceCount === 1 ? 0 : Math.min(diceCount * 0.12, 0.6);
      mesh.position.set(
        Math.cos(angle) * spread,
        1.2 + Math.random() * 0.3,
        Math.sin(angle) * spread
      );
      scene.add(mesh);
      diceMeshes.push(mesh);

      const shape = createDicePhysicsShape(parsed.sides, dieRadius);
      const body = new CANNON.Body({
        mass: 0.15,
        shape,
        position: new CANNON.Vec3(mesh.position.x, mesh.position.y, mesh.position.z),
        linearDamping: 0.25,
        angularDamping: 0.25,
      });
      body.quaternion.setFromEuler(
        Math.random() * Math.PI * 2,
        Math.random() * Math.PI * 2,
        Math.random() * Math.PI * 2
      );
      // Don't add to physics world yet — dice float at cursor during waiting phase
      // body.sleep();
      // world.addBody(body); -- deferred to startRoll
      diceBodies.push(body);
      detectors.push(buildFaceDetector(geometry, parsed.sides));
    }

    sceneRef.current = { scene, camera, renderer, world, diceBodies, diceMeshes, detectors, animId: 0 };

    // --- Mouse tracking: project screen coords to world XZ plane at hover height ---
    const hoverY = 2.0;
    const raycaster = new THREE.Raycaster();
    const mouseNDC = new THREE.Vector2();
    const hoverPlane = new THREE.Plane(new THREE.Vector3(0, 1, 0), -hoverY);

    const onMouseMove = (e: MouseEvent) => {
      const rect = container.getBoundingClientRect();
      mouseNDC.x = ((e.clientX - rect.left) / rect.width) * 2 - 1;
      mouseNDC.y = -((e.clientY - rect.top) / rect.height) * 2 + 1;
      raycaster.setFromCamera(mouseNDC, camera);
      const hitPoint = new THREE.Vector3();
      if (raycaster.ray.intersectPlane(hoverPlane, hitPoint)) {
        // Clamp to bowl area
        const maxR = 0.7;
        const r = Math.sqrt(hitPoint.x * hitPoint.x + hitPoint.z * hitPoint.z);
        if (r > maxR) {
          hitPoint.x *= maxR / r;
          hitPoint.z *= maxR / r;
        }
        mouseRef.current = { x: hitPoint.x, z: hitPoint.z };
      }
    };

    const onTouchMove = (e: TouchEvent) => {
      if (e.touches.length > 0) {
        const rect = container.getBoundingClientRect();
        const t = e.touches[0];
        mouseNDC.x = ((t.clientX - rect.left) / rect.width) * 2 - 1;
        mouseNDC.y = -((t.clientY - rect.top) / rect.height) * 2 + 1;
        raycaster.setFromCamera(mouseNDC, camera);
        const hitPoint = new THREE.Vector3();
        if (raycaster.ray.intersectPlane(hoverPlane, hitPoint)) {
          const maxR = 0.7;
          const r = Math.sqrt(hitPoint.x * hitPoint.x + hitPoint.z * hitPoint.z);
          if (r > maxR) { hitPoint.x *= maxR / r; hitPoint.z *= maxR / r; }
          mouseRef.current = { x: hitPoint.x, z: hitPoint.z };
        }
      }
    };

    container.addEventListener('mousemove', onMouseMove);
    container.addEventListener('touchmove', onTouchMove, { passive: true });

    // --- Hover animation: dice spin randomly and follow cursor ---
    const hoverAnimate = () => {
      const t = performance.now() * 0.001;
      for (let i = 0; i < diceMeshes.length; i++) {
        const mesh = diceMeshes[i];
        const offset = i * 1.7; // phase offset per die
        // Position: follow cursor with per-die offset
        const angle = diceCount === 1 ? 0 : (i / diceCount) * Math.PI * 2;
        const spread = diceCount === 1 ? 0 : 0.3;
        mesh.position.set(
          mouseRef.current.x + Math.cos(angle) * spread,
          hoverY + Math.sin(t * 2 + offset) * 0.05, // gentle bob
          mouseRef.current.z + Math.sin(angle) * spread
        );
        // Constant random-looking rotation
        mesh.rotation.x += 0.03 + Math.sin(t * 3.7 + offset) * 0.02;
        mesh.rotation.y += 0.04 + Math.cos(t * 2.3 + offset) * 0.02;
        mesh.rotation.z += 0.02 + Math.sin(t * 4.1 + offset) * 0.015;
      }
      renderer.render(scene, camera);
      hoverAnimRef.current = requestAnimationFrame(hoverAnimate);
    };
    hoverAnimRef.current = requestAnimationFrame(hoverAnimate);

    const onResize = () => {
      const w = container.clientWidth;
      const h = container.clientHeight;
      camera.aspect = w / h;
      camera.updateProjectionMatrix();
      renderer.setSize(w, h);
    };
    window.addEventListener('resize', onResize);

    return () => {
      window.removeEventListener('resize', onResize);
      container.removeEventListener('mousemove', onMouseMove);
      container.removeEventListener('touchmove', onTouchMove);
      cancelAnimationFrame(hoverAnimRef.current);
      if (sceneRef.current) cancelAnimationFrame(sceneRef.current.animId);
      renderer.dispose();
      diceMeshes.forEach(m => {
        m.geometry.dispose();
        const mats = Array.isArray(m.material) ? m.material : [m.material];
        mats.forEach(mat => { if ((mat as any).map) (mat as any).map.dispose(); mat.dispose(); });
      });
      bowlGeo.dispose();
      if (container.contains(renderer.domElement)) container.removeChild(renderer.domElement);
      sceneRef.current = null;
    };
  }, [visible, dice]);

  // ===== DROP DICE =====
  const startRoll = useCallback(() => {
    if (!sceneRef.current || phase !== 'waiting') return;
    setPhase('rolling');

    // Stop hover animation
    cancelAnimationFrame(hoverAnimRef.current);

    const { scene, camera, renderer, world, diceBodies, diceMeshes, detectors } = sceneRef.current;
    const parsed = parsedRef.current;
    const startTime = Date.now();
    const maxDuration = 5000;
    let settledFrames = 0;

    // More bounce for the drop
    world.defaultContactMaterial.restitution = 0.4;

    // Add dice to physics world at their current hover position + rotation, then drop
    for (let i = 0; i < diceBodies.length; i++) {
      const mesh = diceMeshes[i];
      const body = diceBodies[i];

      // Sync physics body to mesh's current hover position and rotation
      body.position.set(mesh.position.x, mesh.position.y, mesh.position.z);
      body.quaternion.set(mesh.quaternion.x, mesh.quaternion.y, mesh.quaternion.z, mesh.quaternion.w);

      // Add to physics world now
      world.addBody(body);

      // Drop with slight random scatter + keep spinning
      body.velocity.set(
        (Math.random() - 0.5) * 1.0,
        -1,
        (Math.random() - 0.5) * 1.0
      );
      body.angularVelocity.set(
        (Math.random() - 0.5) * 12,
        (Math.random() - 0.5) * 12,
        (Math.random() - 0.5) * 12
      );
    }

    const timeStep = 1 / 60;
    let lastTime = performance.now();

    const animate = () => {
      const now = performance.now();
      const dt = (now - lastTime) / 1000;
      lastTime = now;

      const steps = Math.min(Math.ceil(dt / timeStep), 3);
      for (let s = 0; s < steps; s++) world.step(timeStep);

      for (let i = 0; i < diceBodies.length; i++) {
        const body = diceBodies[i];
        const mesh = diceMeshes[i];
        mesh.position.set(body.position.x, body.position.y, body.position.z);
        mesh.quaternion.set(body.quaternion.x, body.quaternion.y, body.quaternion.z, body.quaternion.w);
      }

      renderer.render(scene, camera);

      const allSettled = diceBodies.every(b =>
        b.velocity.length() < 0.05 && b.angularVelocity.length() < 0.05
      );
      if (allSettled) settledFrames++;
      else settledFrames = 0;

      if (settledFrames >= 20 || Date.now() - startTime > maxDuration) {
        // Read results
        const diceResults: { value: number; sides: number; kept: boolean }[] = [];
        for (let i = 0; i < diceBodies.length; i++) {
          diceResults.push({ value: readDieFace(diceBodies[i], detectors[i]), sides: parsed.sides, kept: true });
        }

        // Keep highest / keep lowest
        if (parsed.keepHighest !== undefined || parsed.keepLowest !== undefined) {
          const keepCount = parsed.keepHighest ?? parsed.keepLowest ?? 1;
          const indices = diceResults.map((_, i) => i);
          indices.sort((a, b) => diceResults[b].value - diceResults[a].value);
          for (const r of diceResults) r.kept = false;
          const keep = parsed.keepHighest !== undefined
            ? indices.slice(0, keepCount)
            : indices.slice(indices.length - keepCount);
          for (const idx of keep) diceResults[idx].kept = true;
        }

        const keptSum = diceResults.filter(r => r.kept).reduce((sum, r) => sum + r.value, 0);
        const finalTotal = keptSum + modifier;

        setResults(diceResults);
        setTotal(finalTotal);
        setPhase('settled');

        // Visual highlight on settled dice
        for (let i = 0; i < diceMeshes.length; i++) {
          const mats = diceMeshes[i].material as THREE.MeshStandardMaterial[];
          if (!diceResults[i].kept) {
            mats.forEach(m => { m.opacity = 0.3; m.transparent = true; });
          }
        }
        renderer.render(scene, camera);

        setTimeout(() => {
          onCompleteRef.current(
            diceResults.map(r => ({ diceType: diceTypeFromSides(r.sides), value: r.value })),
            finalTotal
          );
        }, 1500);
        return;
      }

      sceneRef.current!.animId = requestAnimationFrame(animate);
    };
    sceneRef.current.animId = requestAnimationFrame(animate);
  }, [phase, modifier]);

  if (!visible) return null;

  const modStr = modifier >= 0 ? `+${modifier}` : `${modifier}`;
  const hasKeep = parsedRef.current.keepHighest !== undefined || parsedRef.current.keepLowest !== undefined;

  return (
    <div className="dice-overlay" onClick={phase === 'waiting' ? startRoll : undefined}>
      <div className="dice-overlay-backdrop" />
      <div className="dice-overlay-content">
        <div className="dice-3d-container" ref={containerRef} />
        <div className="dice-overlay-label">{rollLabel}</div>

        {phase === 'waiting' && (
          <div className="dice-overlay-prompt">
            <div className="dice-overlay-type">{dice.toUpperCase()}</div>
            {modifier !== 0 && <div className="dice-overlay-modifier">{modStr}</div>}
            <div className="dice-overlay-tap">Tap to Roll</div>
          </div>
        )}

        {phase === 'rolling' && (
          <div className="dice-overlay-rolling">Rolling...</div>
        )}

        {phase === 'settled' && results.length > 0 && (
          <div className="dice-overlay-result">
            <div className="dice-overlay-breakdown">
              {results.map((r, i) => (
                <span key={i} className={`dice-result-die ${!r.kept ? 'dice-result-dropped' : ''} ${r.value === r.sides ? 'dice-result-max' : ''} ${r.value === 1 ? 'dice-result-min' : ''}`}>
                  {r.value}
                </span>
              ))}
              {modifier !== 0 && <span className="dice-result-modifier">{modStr}</span>}
            </div>
            <div className="dice-overlay-number">
              {hasKeep && <span className="dice-result-keep-label">{parsedRef.current.keepHighest ? 'Keep Highest' : 'Keep Lowest'}{' = '}</span>}
              {total}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
