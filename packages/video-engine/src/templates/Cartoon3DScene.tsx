import React, { useEffect, useLayoutEffect, useRef } from "react";
import {
  continueRender,
  delayRender,
  spring,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import * as THREE from "three";
import {
  Actor3DSpec,
  BrandKitConfig,
  Cartoon3DProps,
  Character3DRole,
  WordTimestamp,
} from "../types/schema";

interface Props {
  props: Cartoon3DProps;
  wordTimestamps: WordTimestamp[];
  headline: string;
  durationMs: number;
  isVertical: boolean;
  brandKit: BrandKitConfig;
}

interface RiggedActor3D {
  root: THREE.Group;
  bodyGroup: THREE.Group;
  headGroup: THREE.Group;
  mouthMesh: THREE.Mesh;
  tongueMesh: THREE.Mesh;
  leftEyeGroup: THREE.Group;
  rightEyeGroup: THREE.Group;
  leftArmPivot: THREE.Group;
  rightArmPivot: THREE.Group;
  leftLegPivot: THREE.Group;
  rightLegPivot: THREE.Group;
  copterRotor?: THREE.Group;
  tailGroup?: THREE.Group;
  spec: Actor3DSpec;
  baseX: number;
  baseY: number;
  baseZ: number;
}

interface Scene3DBundle {
  renderer: THREE.WebGLRenderer;
  scene: THREE.Scene;
  camera: THREE.PerspectiveCamera;
  actors: RiggedActor3D[];
  doorLeafPivot?: THREE.Group;
  floatingGadgetGroup?: THREE.Group;
  cloudsGroup?: THREE.Group;
  portalLight?: THREE.PointLight;
}

function getSlotX(slot: Actor3DSpec["slot"], idx: number, total: number): number {
  switch (slot) {
    case "left":
      return -2.05;
    case "center_left":
      return -1.05;
    case "center":
      return 0;
    case "center_right":
      return 1.05;
    case "right":
      return 2.05;
    default:
      return total > 1 ? -1.4 + (idx / (total - 1)) * 2.8 : 0;
  }
}

function buildCharacter3DRig(spec: Actor3DSpec, forceCopter: boolean): Omit<RiggedActor3D, "spec" | "baseX" | "baseY" | "baseZ"> {
  const root = new THREE.Group();
  const bodyGroup = new THREE.Group();
  root.add(bodyGroup);

  const role: Character3DRole = spec.role || "robot_cat";
  const whiteMat = new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.25 });
  const darkMat = new THREE.MeshStandardMaterial({ color: 0x0f172a, roughness: 0.3 });
  const mouthMat = new THREE.MeshStandardMaterial({ color: 0x991b1b, roughness: 0.4 });
  const tongueMat = new THREE.MeshStandardMaterial({ color: 0xfb7185, roughness: 0.35 });
  const goldMat = new THREE.MeshStandardMaterial({
    color: 0xfbbf24,
    roughness: 0.2,
    metalness: 0.65,
  });

  // Palette & proportions per 3D character role
  let headColor = 0x0096ff; // Iconic Sky-Blue 3D Robot Cat!
  let torsoColor = 0x0096ff;
  let pantsColor = 0x0096ff;
  let limbColor = 0x0096ff;
  let handColor = 0xffffff;
  let shoeColor = 0xffffff;
  let charScale = 1.0;

  if (role === "kid_boy") {
    headColor = 0xffedd5;
    torsoColor = 0xfacc15; // Iconic yellow shirt
    pantsColor = 0x1e3a8a; // Navy shorts
    limbColor = 0xffedd5;
    handColor = 0xffedd5;
    shoeColor = 0x38bdf8;
    charScale = 0.98;
  } else if (role === "girl_friend") {
    headColor = 0xffedd5;
    torsoColor = 0xec4899; // Pink dress
    pantsColor = 0xfce7f3;
    limbColor = 0xffedd5;
    handColor = 0xffedd5;
    shoeColor = 0xef4444;
    charScale = 0.95;
  } else if (role === "bully_kid") {
    headColor = 0xfed7aa;
    torsoColor = 0xea580c; // Orange shirt
    pantsColor = 0x78350f;
    limbColor = 0xfed7aa;
    handColor = 0xfed7aa;
    shoeColor = 0x334155;
    charScale = 1.16;
  } else if (role === "lion_3d") {
    headColor = 0xf59e0b;
    torsoColor = 0xd97706;
    pantsColor = 0xb45309;
    limbColor = 0xf59e0b;
    handColor = 0xfde68a;
    shoeColor = 0x78350f;
    charScale = 1.08;
  } else if (role === "cat_3d") {
    headColor = 0xfb923c;
    torsoColor = 0xf97316;
    pantsColor = 0xea580c;
    limbColor = 0xfb923c;
    handColor = 0xffedd5;
    shoeColor = 0xffedd5;
    charScale = 0.9;
  } else if (role === "donkey_3d") {
    headColor = 0x94a3b8;
    torsoColor = 0x64748b;
    pantsColor = 0x475569;
    limbColor = 0x94a3b8;
    handColor = 0x1e293b;
    shoeColor = 0x1e293b;
    charScale = 1.04;
  }

  root.scale.setScalar(charScale);

  const headMat = new THREE.MeshStandardMaterial({ color: headColor, roughness: 0.28 });
  const torsoMat = new THREE.MeshStandardMaterial({ color: torsoColor, roughness: 0.34 });
  const pantsMat = new THREE.MeshStandardMaterial({ color: pantsColor, roughness: 0.4 });
  const limbMat = new THREE.MeshStandardMaterial({ color: limbColor, roughness: 0.32 });
  const handMat = new THREE.MeshStandardMaterial({ color: handColor, roughness: 0.26 });
  const shoeMat = new THREE.MeshStandardMaterial({ color: shoeColor, roughness: 0.3 });

  // 1. TORSO & BELLY / 4D POCKET
  const torsoMesh = new THREE.Mesh(new THREE.SphereGeometry(0.56, 32, 32), torsoMat);
  torsoMesh.position.set(0, 0.85, 0);
  torsoMesh.scale.set(1.0, 1.08, 0.92);
  torsoMesh.castShadow = true;
  torsoMesh.receiveShadow = true;
  bodyGroup.add(torsoMesh);

  // Lower shorts/hips for human kids
  if (role === "kid_boy" || role === "girl_friend" || role === "bully_kid") {
    const hipMesh = new THREE.Mesh(new THREE.CylinderGeometry(0.46, 0.48, 0.36, 24), pantsMat);
    hipMesh.position.set(0, 0.48, 0);
    hipMesh.castShadow = true;
    bodyGroup.add(hipMesh);
  }

  // Iconic Robot Cat Belly, 4D Pocket, Red Collar & 3D Golden Bell!
  if (role === "robot_cat") {
    const belly = new THREE.Mesh(new THREE.SphereGeometry(0.45, 28, 28), whiteMat);
    belly.position.set(0, 0.82, 0.22);
    belly.scale.set(0.95, 0.92, 0.65);
    bodyGroup.add(belly);

    // 4D Semicircular Pocket
    const pocket = new THREE.Mesh(
      new THREE.CylinderGeometry(0.28, 0.28, 0.08, 24, 1, false, 0, Math.PI),
      new THREE.MeshStandardMaterial({ color: 0xf8fafc, roughness: 0.2 })
    );
    pocket.rotation.x = Math.PI / 2;
    pocket.rotation.z = Math.PI / 2;
    pocket.position.set(0, 0.82, 0.51);
    bodyGroup.add(pocket);

    // Red Collar Torus
    const collar = new THREE.Mesh(
      new THREE.TorusGeometry(0.46, 0.065, 16, 36),
      new THREE.MeshStandardMaterial({ color: 0xdc2626, roughness: 0.22 })
    );
    collar.rotation.x = Math.PI / 2;
    collar.position.set(0, 1.32, 0.02);
    bodyGroup.add(collar);

    // Shiny 3D Golden Bell
    const bell = new THREE.Mesh(new THREE.SphereGeometry(0.125, 24, 24), goldMat);
    bell.position.set(0, 1.28, 0.5);
    bell.castShadow = true;
    bodyGroup.add(bell);
  }

  // Bully Kid zigzag stripe
  if (role === "bully_kid") {
    const band = new THREE.Mesh(
      new THREE.CylinderGeometry(0.55, 0.56, 0.16, 24),
      new THREE.MeshStandardMaterial({ color: 0x451a03, roughness: 0.5 })
    );
    band.position.set(0, 0.82, 0.02);
    bodyGroup.add(band);
  }

  // Tail for Robot Cat / Animals
  let tailGroup: THREE.Group | undefined;
  if (role === "robot_cat" || role === "lion_3d" || role === "cat_3d" || role === "donkey_3d") {
    tailGroup = new THREE.Group();
    tailGroup.position.set(0, 0.62, -0.48);
    const tailStem = new THREE.Mesh(
      new THREE.CylinderGeometry(0.04, 0.04, 0.24, 12),
      role === "robot_cat" ? whiteMat : limbMat
    );
    tailStem.rotation.x = -0.8;
    tailStem.position.set(0, 0.08, -0.1);
    tailGroup.add(tailStem);

    const tailTip = new THREE.Mesh(
      new THREE.SphereGeometry(0.1, 16, 16),
      new THREE.MeshStandardMaterial({
        color: role === "robot_cat" ? 0xef4444 : 0x451a03,
        roughness: 0.2,
      })
    );
    tailTip.position.set(0, 0.16, -0.2);
    tailGroup.add(tailTip);
    bodyGroup.add(tailGroup);
  }

  // 2. HEAD GROUP (Large Expressive 3D Cartoon Head!)
  const headGroup = new THREE.Group();
  headGroup.position.set(0, 1.92, 0);
  bodyGroup.add(headGroup);

  const headRadius = role === "robot_cat" ? 0.72 : 0.62;
  const headSphere = new THREE.Mesh(new THREE.SphereGeometry(headRadius, 36, 36), headMat);
  headSphere.castShadow = true;
  headSphere.receiveShadow = true;
  headGroup.add(headSphere);

  // Robot Cat White 3D Face Mask + Cherry Red 3D Nose + 6 3D Whiskers!
  if (role === "robot_cat") {
    const faceMask = new THREE.Mesh(new THREE.SphereGeometry(0.62, 32, 32), whiteMat);
    faceMask.position.set(0, -0.06, 0.21);
    faceMask.scale.set(0.96, 0.88, 0.78);
    headGroup.add(faceMask);

    const redNose = new THREE.Mesh(
      new THREE.SphereGeometry(0.115, 24, 24),
      new THREE.MeshStandardMaterial({ color: 0xef4444, roughness: 0.14 })
    );
    redNose.position.set(0, 0.08, 0.76);
    headGroup.add(redNose);

    // 6 Cylindrical 3D Whiskers
    [-1, 1].forEach((side) => {
      [-0.14, 0, 0.14].forEach((wy, wIdx) => {
        const whisker = new THREE.Mesh(
          new THREE.CylinderGeometry(0.012, 0.012, 0.42, 8),
          darkMat
        );
        whisker.rotation.z = Math.PI / 2 + side * (wIdx - 1) * 0.18;
        whisker.rotation.y = -side * 0.22;
        whisker.position.set(side * 0.46, -0.04 + wy * 0.65, 0.62);
        headGroup.add(whisker);
      });
    });
  } else {
    // Cute 3D Nose for Kids / Animals
    const nose = new THREE.Mesh(
      new THREE.SphereGeometry(0.08, 16, 16),
      role === "lion_3d" || role === "cat_3d" || role === "donkey_3d" ? darkMat : headMat
    );
    nose.position.set(0, -0.02, headRadius + 0.04);
    headGroup.add(nose);
  }

  // Hair / Mane / Ears for Kids & 3D Animals
  if (role === "kid_boy" || role === "bully_kid" || role === "girl_friend") {
    const hairMat = new THREE.MeshStandardMaterial({
      color: role === "girl_friend" ? 0x3b1806 : 0x1e1b4b,
      roughness: 0.45,
    });
    const hairCap = new THREE.Mesh(
      new THREE.SphereGeometry(headRadius * 1.04, 32, 24, 0, Math.PI * 2, 0, Math.PI * 0.56),
      hairMat
    );
    hairCap.rotation.x = -0.18;
    hairCap.position.set(0, 0.04, -0.02);
    hairCap.castShadow = true;
    headGroup.add(hairCap);

    // Pigtails for girl_friend
    if (role === "girl_friend") {
      [-0.64, 0.64].forEach((px) => {
        const tail = new THREE.Mesh(new THREE.SphereGeometry(0.2, 18, 18), hairMat);
        tail.position.set(px, -0.1, -0.1);
        tail.scale.set(0.8, 1.35, 0.8);
        headGroup.add(tail);
      });
    }

    // Iconic 3D Round Black Glasses for kid_boy!
    if (role === "kid_boy") {
      [-0.22, 0.22].forEach((gx) => {
        const rim = new THREE.Mesh(new THREE.TorusGeometry(0.18, 0.026, 14, 32), darkMat);
        rim.position.set(gx, 0.1, headRadius + 0.02);
        headGroup.add(rim);
      });
      const bridge = new THREE.Mesh(new THREE.CylinderGeometry(0.02, 0.02, 0.12, 8), darkMat);
      bridge.rotation.z = Math.PI / 2;
      bridge.position.set(0, 0.1, headRadius + 0.03);
      headGroup.add(bridge);
    }
  } else if (role === "lion_3d") {
    const maneMat = new THREE.MeshStandardMaterial({ color: 0x78350f, roughness: 0.55 });
    for (let i = 0; i < 12; i++) {
      const ang = (i / 12) * Math.PI * 2;
      const puff = new THREE.Mesh(new THREE.SphereGeometry(0.28, 16, 16), maneMat);
      puff.position.set(Math.cos(ang) * 0.62, Math.sin(ang) * 0.62, -0.08);
      headGroup.add(puff);
    }
  } else if (role === "cat_3d") {
    [-0.38, 0.38].forEach((ex) => {
      const ear = new THREE.Mesh(new THREE.ConeGeometry(0.2, 0.42, 16), headMat);
      ear.position.set(ex, 0.62, 0);
      ear.rotation.z = ex < 0 ? 0.35 : -0.35;
      headGroup.add(ear);
    });
  } else if (role === "donkey_3d") {
    [-0.28, 0.28].forEach((ex) => {
      const ear = new THREE.Mesh(new THREE.CapsuleGeometry(0.11, 0.48, 8, 16), headMat);
      ear.position.set(ex, 0.78, 0);
      ear.rotation.z = ex < 0 ? 0.25 : -0.25;
      headGroup.add(ear);
    });
  }

  // 3. EXPRESSIVE 3D EYES + PUPILS + CATCHLIGHTS
  const buildEye = (xOffset: number) => {
    const eyeGrp = new THREE.Group();
    const eyeZ = role === "robot_cat" ? 0.66 : headRadius - 0.03;
    const eyeY = role === "robot_cat" ? 0.24 : 0.1;
    eyeGrp.position.set(xOffset, eyeY, eyeZ);

    const sclera = new THREE.Mesh(new THREE.SphereGeometry(0.15, 24, 24), whiteMat);
    sclera.scale.set(0.88, 1.18, 0.48);
    eyeGrp.add(sclera);

    const pupil = new THREE.Mesh(new THREE.SphereGeometry(0.068, 18, 18), darkMat);
    pupil.position.set(xOffset < 0 ? 0.02 : -0.02, 0, 0.065);
    eyeGrp.add(pupil);

    const glint = new THREE.Mesh(new THREE.SphereGeometry(0.026, 12, 12), whiteMat);
    glint.position.set(0.02, 0.04, 0.12);
    eyeGrp.add(glint);

    headGroup.add(eyeGrp);
    return eyeGrp;
  };

  const eyeSpread = role === "robot_cat" ? 0.155 : 0.21;
  const leftEyeGroup = buildEye(-eyeSpread);
  const rightEyeGroup = buildEye(eyeSpread);

  // 4. 3D SYLLABLE-SYNCED SPEAKING MOUTH + TONGUE
  const mouthZ = role === "robot_cat" ? 0.7 : headRadius + 0.01;
  const mouthY = role === "robot_cat" ? -0.18 : -0.2;
  const mouthMesh = new THREE.Mesh(new THREE.SphereGeometry(0.22, 24, 24), mouthMat);
  mouthMesh.position.set(0, mouthY, mouthZ);
  mouthMesh.scale.set(1.15, 0.18, 0.35);
  headGroup.add(mouthMesh);

  const tongueMesh = new THREE.Mesh(new THREE.SphereGeometry(0.13, 18, 18), tongueMat);
  tongueMesh.position.set(0, mouthY - 0.05, mouthZ + 0.04);
  tongueMesh.scale.set(1.0, 0.25, 0.4);
  headGroup.add(tongueMesh);

  // 5. OPTIONAL 3D SPINNING BAMBOO-COPTER ON TOP OF HEAD!
  let copterRotor: THREE.Group | undefined;
  if (spec.has_copter || forceCopter) {
    const mast = new THREE.Mesh(new THREE.CylinderGeometry(0.03, 0.03, 0.28, 12), goldMat);
    mast.position.set(0, headRadius + 0.12, 0);
    headGroup.add(mast);

    const hub = new THREE.Mesh(new THREE.SphereGeometry(0.065, 16, 16), goldMat);
    hub.position.set(0, headRadius + 0.26, 0);
    headGroup.add(hub);

    copterRotor = new THREE.Group();
    copterRotor.position.set(0, headRadius + 0.27, 0);

    const blade = new THREE.Mesh(new THREE.BoxGeometry(0.95, 0.02, 0.1), goldMat);
    copterRotor.add(blade);

    const blurDisc = new THREE.Mesh(
      new THREE.CylinderGeometry(0.48, 0.48, 0.01, 28),
      new THREE.MeshBasicMaterial({
        color: 0xfef08a,
        transparent: true,
        opacity: 0.38,
      })
    );
    copterRotor.add(blurDisc);
    headGroup.add(copterRotor);
  }

  // 6. ARTICULATED 3D ARMS & HANDS
  const buildArm = (side: -1 | 1) => {
    const pivot = new THREE.Group();
    pivot.position.set(side * 0.54, 1.18, 0);

    const arm = new THREE.Mesh(new THREE.CapsuleGeometry(0.12, 0.36, 12, 18), limbMat);
    arm.position.set(side * 0.14, -0.22, 0);
    arm.rotation.z = side * 0.35;
    arm.castShadow = true;
    pivot.add(arm);

    const hand = new THREE.Mesh(new THREE.SphereGeometry(0.165, 20, 20), handMat);
    hand.position.set(side * 0.26, -0.46, 0.04);
    hand.castShadow = true;
    pivot.add(hand);

    bodyGroup.add(pivot);
    return pivot;
  };
  const leftArmPivot = buildArm(-1);
  const rightArmPivot = buildArm(1);

  // 7. ARTICULATED 3D LEGS & FEET
  const buildLeg = (side: -1 | 1) => {
    const pivot = new THREE.Group();
    pivot.position.set(side * 0.24, 0.44, 0);

    const leg = new THREE.Mesh(new THREE.CapsuleGeometry(0.135, 0.26, 12, 18), limbMat);
    leg.position.set(0, -0.2, 0);
    leg.castShadow = true;
    pivot.add(leg);

    const shoe = new THREE.Mesh(new THREE.SphereGeometry(0.19, 20, 20), shoeMat);
    shoe.position.set(0, -0.4, 0.08);
    shoe.scale.set(0.95, 0.62, 1.35);
    shoe.castShadow = true;
    shoe.receiveShadow = true;
    pivot.add(shoe);

    bodyGroup.add(pivot);
    return pivot;
  };
  const leftLegPivot = buildLeg(-1);
  const rightLegPivot = buildLeg(1);

  return {
    root,
    bodyGroup,
    headGroup,
    mouthMesh,
    tongueMesh,
    leftEyeGroup,
    rightEyeGroup,
    leftArmPivot,
    rightArmPivot,
    leftLegPivot,
    rightLegPivot,
    copterRotor,
    tailGroup,
  };
}

function populate3DEnvironment(
  scene: THREE.Scene,
  preset: Cartoon3DProps["world_preset"],
  gadgetProp: Cartoon3DProps["gadget_prop"]
): {
  doorLeafPivot?: THREE.Group;
  floatingGadgetGroup?: THREE.Group;
  cloudsGroup?: THREE.Group;
  portalLight?: THREE.PointLight;
} {
  let doorLeafPivot: THREE.Group | undefined;
  let floatingGadgetGroup: THREE.Group | undefined;
  let cloudsGroup: THREE.Group | undefined;
  let portalLight: THREE.PointLight | undefined;

  if (preset === "bedroom_3d" || preset === "pocket_magic_3d") {
    // Cozy 3D Doraemon/Nobita Bedroom: Warm Wood Floor + Mint/Cream Walls + Window + Study Desk!
    scene.background = new THREE.Color(preset === "pocket_magic_3d" ? 0x1e1b4b : 0xdbeafe);

    const floor = new THREE.Mesh(
      new THREE.PlaneGeometry(18, 16),
      new THREE.MeshStandardMaterial({
        color: preset === "pocket_magic_3d" ? 0x312e81 : 0xd97706,
        roughness: 0.55,
      })
    );
    floor.rotation.x = -Math.PI / 2;
    floor.receiveShadow = true;
    scene.add(floor);

    // Circular Cozy Blue Rug
    const rug = new THREE.Mesh(
      new THREE.CylinderGeometry(2.3, 2.3, 0.03, 40),
      new THREE.MeshStandardMaterial({ color: 0x38bdf8, roughness: 0.7 })
    );
    rug.position.set(0, 0.02, 0.2);
    rug.receiveShadow = true;
    scene.add(rug);

    // Back Wall
    const backWall = new THREE.Mesh(
      new THREE.BoxGeometry(16, 9, 0.3),
      new THREE.MeshStandardMaterial({
        color: preset === "pocket_magic_3d" ? 0x1e293b : 0xfef3c7,
        roughness: 0.75,
      })
    );
    backWall.position.set(0, 4.2, -3.6);
    backWall.receiveShadow = true;
    scene.add(backWall);

    // Sunlit 3D Window Frame on Back Wall
    const winGlass = new THREE.Mesh(
      new THREE.BoxGeometry(2.6, 2.1, 0.34),
      new THREE.MeshBasicMaterial({ color: 0x7dd3fc })
    );
    winGlass.position.set(-1.9, 3.1, -3.55);
    scene.add(winGlass);

    // 3D Wooden Study Desk & Books on Right Background
    const deskTop = new THREE.Mesh(
      new THREE.BoxGeometry(2.2, 0.14, 1.2),
      new THREE.MeshStandardMaterial({ color: 0x92400e, roughness: 0.45 })
    );
    deskTop.position.set(2.3, 1.35, -2.2);
    deskTop.castShadow = true;
    scene.add(deskTop);

    // Books on Desk
    [0xef4444, 0x22c55e, 0x3b82f6].forEach((col, bIdx) => {
      const book = new THREE.Mesh(
        new THREE.BoxGeometry(0.45, 0.1, 0.34),
        new THREE.MeshStandardMaterial({ color: col, roughness: 0.35 })
      );
      book.position.set(2.0, 1.48 + bIdx * 0.11, -2.15);
      book.rotation.y = bIdx * 0.15;
      scene.add(book);
    });
  } else if (preset === "sky_flight_3d") {
    // 3D Mid-Air Flight Over Miniature Town & Volumetric 3D Puffy Clouds!
    scene.background = new THREE.Color(0x0ea5e9);
    scene.fog = new THREE.Fog(0x7dd3fc, 7, 22);

    // Far-below miniature green town ground
    const farGround = new THREE.Mesh(
      new THREE.PlaneGeometry(40, 40),
      new THREE.MeshStandardMaterial({ color: 0x22c55e, roughness: 0.75 })
    );
    farGround.rotation.x = -Math.PI / 2;
    farGround.position.y = -3.4;
    scene.add(farGround);

    // Miniature 3D Town Houses below!
    for (let i = 0; i < 8; i++) {
      const hx = -6 + (i % 4) * 4;
      const hz = -2 - Math.floor(i / 4) * 4.5;
      const house = new THREE.Mesh(
        new THREE.BoxGeometry(1.1, 0.9, 1.1),
        new THREE.MeshStandardMaterial({ color: 0xfef9c3, roughness: 0.5 })
      );
      house.position.set(hx, -2.95, hz);
      scene.add(house);

      const roof = new THREE.Mesh(
        new THREE.ConeGeometry(0.92, 0.65, 4),
        new THREE.MeshStandardMaterial({ color: i % 2 === 0 ? 0xdc2626 : 0x2563eb, roughness: 0.4 })
      );
      roof.position.set(hx, -2.18, hz);
      roof.rotation.y = Math.PI / 4;
      scene.add(roof);
    }

    // Group of Puffy Multi-Sphere 3D Clouds rushing past!
    cloudsGroup = new THREE.Group();
    const cloudMat = new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.35 });
    for (let c = 0; c < 12; c++) {
      const cUnit = new THREE.Group();
      [
        [0, 0, 0, 0.55],
        [-0.45, -0.1, 0.05, 0.4],
        [0.45, -0.08, -0.05, 0.42],
      ].forEach(([cx, cy, cz, r]) => {
        const puff = new THREE.Mesh(new THREE.SphereGeometry(r, 18, 18), cloudMat);
        puff.position.set(cx, cy, cz);
        cUnit.add(puff);
      });
      cUnit.position.set(
        (c % 2 === 0 ? -1 : 1) * (1.8 + (c % 3) * 1.1),
        -0.6 + (c % 4) * 0.95,
        -10 + c * 1.6
      );
      cloudsGroup.add(cUnit);
    }
    scene.add(cloudsGroup);
  } else {
    // 3D Doraemon Neighborhood Park (`park_portal_3d`, `park_friends_3d`, `sunset_town_3d`)
    const isSunset = preset === "sunset_town_3d";
    scene.background = new THREE.Color(isSunset ? 0xf97316 : 0x38bdf8);
    scene.fog = new THREE.Fog(isSunset ? 0xfdba74 : 0xbae6fd, 9, 26);

    const grass = new THREE.Mesh(
      new THREE.PlaneGeometry(28, 28),
      new THREE.MeshStandardMaterial({
        color: isSunset ? 0x15803d : 0x22c55e,
        roughness: 0.68,
      })
    );
    grass.rotation.x = -Math.PI / 2;
    grass.receiveShadow = true;
    scene.add(grass);

    // Sandy Park Patch
    const sandPatch = new THREE.Mesh(
      new THREE.CylinderGeometry(3.4, 3.4, 0.03, 40),
      new THREE.MeshStandardMaterial({ color: 0xfde68a, roughness: 0.8 })
    );
    sandPatch.position.set(0, 0.015, 0.2);
    sandPatch.receiveShadow = true;
    scene.add(sandPatch);

    // Iconic 3 Stacked Grey 3D Concrete Playground Pipes in Background!
    const pipeMat = new THREE.MeshStandardMaterial({ color: 0x94a3b8, roughness: 0.55 });
    [
      [-2.3, 0.42, -2.5],
      [-1.4, 0.42, -2.5],
      [-1.85, 1.16, -2.5],
    ].forEach(([px, py, pz]) => {
      const pipe = new THREE.Mesh(
        new THREE.CylinderGeometry(0.42, 0.42, 1.65, 24, 1, true),
        pipeMat
      );
      pipe.rotation.z = Math.PI / 2;
      pipe.rotation.y = 0.28;
      pipe.position.set(px, py, pz);
      pipe.castShadow = true;
      scene.add(pipe);
    });

    // 3D Trees & Pastel Background Houses
    [-3.6, 3.6].forEach((tx) => {
      const trunk = new THREE.Mesh(
        new THREE.CylinderGeometry(0.18, 0.24, 1.6, 14),
        new THREE.MeshStandardMaterial({ color: 0x78350f, roughness: 0.6 })
      );
      trunk.position.set(tx, 0.8, -2.8);
      trunk.castShadow = true;
      scene.add(trunk);

      const crown = new THREE.Mesh(
        new THREE.SphereGeometry(0.95, 24, 24),
        new THREE.MeshStandardMaterial({ color: 0x16a34a, roughness: 0.45 })
      );
      crown.position.set(tx, 2.05, -2.8);
      crown.castShadow = true;
      scene.add(crown);
    });

    // Glowing Giant Sunset Sphere if sunset_town_3d
    if (isSunset) {
      const sun = new THREE.Mesh(
        new THREE.SphereGeometry(2.1, 32, 32),
        new THREE.MeshBasicMaterial({ color: 0xfef08a })
      );
      sun.position.set(0, 3.2, -9.5);
      scene.add(sun);
    }
  }

  // OPTIONAL 3D PINK "ANYWHERE PORTAL DOOR" (`anywhere_door` or `park_portal_3d`)!
  if (gadgetProp === "anywhere_door" || preset === "park_portal_3d") {
    const doorFrameGrp = new THREE.Group();
    doorFrameGrp.position.set(0, 0, -1.15);

    const frameMat = new THREE.MeshStandardMaterial({ color: 0xdb2777, roughness: 0.28 });
    const leafMat = new THREE.MeshStandardMaterial({ color: 0xf472b6, roughness: 0.25 });

    // Left, Right & Top Frame Posts
    const leftPost = new THREE.Mesh(new THREE.BoxGeometry(0.16, 2.9, 0.18), frameMat);
    leftPost.position.set(-0.78, 1.45, 0);
    leftPost.castShadow = true;
    doorFrameGrp.add(leftPost);

    const rightPost = new THREE.Mesh(new THREE.BoxGeometry(0.16, 2.9, 0.18), frameMat);
    rightPost.position.set(0.78, 1.45, 0);
    rightPost.castShadow = true;
    doorFrameGrp.add(rightPost);

    const topPost = new THREE.Mesh(new THREE.BoxGeometry(1.78, 0.18, 0.22), frameMat);
    topPost.position.set(0, 2.9, 0);
    doorFrameGrp.add(topPost);

    // Glowing Magical Portal Plane Inside the Doorway!
    const portalGlow = new THREE.Mesh(
      new THREE.PlaneGeometry(1.42, 2.75),
      new THREE.MeshBasicMaterial({ color: 0x67e8f9, side: THREE.DoubleSide })
    );
    portalGlow.position.set(0, 1.42, -0.02);
    doorFrameGrp.add(portalGlow);

    portalLight = new THREE.PointLight(0x38bdf8, 2.5, 7);
    portalLight.position.set(0, 1.5, 0.5);
    doorFrameGrp.add(portalLight);

    // Hinged 3D Pink Door Leaf that swings open in 3D!
    doorLeafPivot = new THREE.Group();
    doorLeafPivot.position.set(-0.7, 1.42, 0.03);
    const doorLeaf = new THREE.Mesh(new THREE.BoxGeometry(1.4, 2.74, 0.08), leafMat);
    doorLeaf.position.set(0.7, 0, 0);
    doorLeaf.castShadow = true;
    doorLeafPivot.add(doorLeaf);

    const knob = new THREE.Mesh(
      new THREE.SphereGeometry(0.075, 16, 16),
      new THREE.MeshStandardMaterial({ color: 0xfbbf24, metalness: 0.7, roughness: 0.2 })
    );
    knob.position.set(1.22, -0.05, 0.08);
    doorLeafPivot.add(knob);

    doorFrameGrp.add(doorLeafPivot);
    scene.add(doorFrameGrp);
  }

  // OPTIONAL 3D FLOATING MAGICAL GADGET ORB + ORBITING STARS (`time_gadget` / `pocket_magic_3d`)!
  if (gadgetProp === "time_gadget" || preset === "pocket_magic_3d") {
    floatingGadgetGroup = new THREE.Group();
    floatingGadgetGroup.position.set(0, 1.85, 0.75);

    const core = new THREE.Mesh(
      new THREE.IcosahedronGeometry(0.28, 1),
      new THREE.MeshStandardMaterial({
        color: 0xfef08a,
        emissive: 0xf59e0b,
        emissiveIntensity: 0.65,
        roughness: 0.15,
        metalness: 0.4,
      })
    );
    floatingGadgetGroup.add(core);

    const ring1 = new THREE.Mesh(
      new THREE.TorusGeometry(0.44, 0.03, 14, 40),
      new THREE.MeshStandardMaterial({ color: 0x38bdf8, metalness: 0.6, roughness: 0.2 })
    );
    floatingGadgetGroup.add(ring1);

    const gadgetLight = new THREE.PointLight(0xfbbf24, 2.4, 6.5);
    floatingGadgetGroup.add(gadgetLight);

    scene.add(floatingGadgetGroup);
  }

  return { doorLeafPivot, floatingGadgetGroup, cloudsGroup, portalLight };
}

export const Cartoon3DScene: React.FC<Props> = ({
  props,
  wordTimestamps,
  durationMs,
  isVertical,
  brandKit,
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const bundleRef = useRef<Scene3DBundle | null>(null);

  const stageW = isVertical ? 960 : 1480;
  const stageH = isVertical ? 1150 : 650;

  const preset = props?.world_preset || "bedroom_3d";
  const gadgetProp = props?.gadget_prop || "none";
  const actorsSpec: Actor3DSpec[] =
    Array.isArray(props?.actors) && props.actors.length > 0
      ? props.actors
      : [
          { role: "robot_cat", action: "talk_wave", slot: "center_left" },
          { role: "kid_boy", action: "panic_jump", slot: "center_right" },
        ];

  const actorsKey = JSON.stringify({ preset, gadgetProp, actorsSpec, stageW, stageH });

  // Build Three.js 3D WebGL Scene once per scene configuration and dispose cleanly on unmount
  useLayoutEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;

    const handle = delayRender("Initializing Three.js 3D Cartoon Scene");
    try {
      const renderer = new THREE.WebGLRenderer({
        canvas,
        antialias: true,
        alpha: false,
        preserveDrawingBuffer: true,
      });
      renderer.setSize(stageW, stageH, false);
      renderer.setPixelRatio(1);
      renderer.outputColorSpace = THREE.SRGBColorSpace;
      renderer.toneMapping = THREE.ACESFilmicToneMapping;
      renderer.toneMappingExposure = 1.08;
      renderer.shadowMap.enabled = true;
      renderer.shadowMap.type = THREE.PCFSoftShadowMap;

      const scene = new THREE.Scene();
      const camera = new THREE.PerspectiveCamera(
        isVertical ? 44 : 38,
        stageW / stageH,
        0.1,
        60
      );

      // Cinematic 3-Point 3D CGI Lighting
      const hemi = new THREE.HemisphereLight(0xffffff, 0x3b82f6, 1.05);
      scene.add(hemi);

      const keyLight = new THREE.DirectionalLight(0xfffbeb, 1.9);
      keyLight.position.set(4.2, 7.5, 5.4);
      keyLight.castShadow = true;
      keyLight.shadow.mapSize.set(1024, 1024);
      keyLight.shadow.camera.near = 1;
      keyLight.shadow.camera.far = 22;
      keyLight.shadow.camera.left = -5;
      keyLight.shadow.camera.right = 5;
      keyLight.shadow.camera.top = 5;
      keyLight.shadow.camera.bottom = -5;
      scene.add(keyLight);

      const rimLight = new THREE.DirectionalLight(0x93c5fd, 0.85);
      rimLight.position.set(-4.5, 4.0, -3.5);
      scene.add(rimLight);

      const envRefs = populate3DEnvironment(scene, preset, gadgetProp);

      const isFlyingScene = preset === "sky_flight_3d" || gadgetProp === "bamboo_copter";
      const builtActors: RiggedActor3D[] = actorsSpec.map((sp, idx) => {
        const rig = buildCharacter3DRig(sp, isFlyingScene);
        const bx = getSlotX(sp.slot, idx, actorsSpec.length);
        const by = preset === "sky_flight_3d" ? 0.55 : 0;
        const bz =
          preset === "park_portal_3d"
            ? 0.45
            : actorsSpec.length > 2 && idx % 2 === 1
            ? -0.35
            : 0.15;
        rig.root.position.set(bx, by, bz);
        // Subtle inward turn so characters face both each other and the 3D camera!
        rig.root.rotation.y = bx < -0.2 ? 0.28 : bx > 0.2 ? -0.28 : 0;
        scene.add(rig.root);
        return { ...rig, spec: sp, baseX: bx, baseY: by, baseZ: bz };
      });

      bundleRef.current = {
        renderer,
        scene,
        camera,
        actors: builtActors,
        ...envRefs,
      };
    } finally {
      continueRender(handle);
    }

    return () => {
      if (bundleRef.current) {
        bundleRef.current.renderer.dispose();
        bundleRef.current = null;
      }
    };
  }, [actorsKey, isVertical, preset, gadgetProp, stageW, stageH]);

  // Deterministically animate every 3D bone, 3D mouth viseme, 3D prop, and 3D camera at current `frame`!
  useLayoutEffect(() => {
    const b = bundleRef.current;
    if (!b) return;

    const timeSec = frame / fps;
    const currentMs = timeSec * 1000;
    const safeDur = Math.max(2500, durationMs || 6800);
    const progress = Math.max(0, Math.min(1, currentMs / safeDur));

    const activeWord = (wordTimestamps || []).find(
      (w) => currentMs >= w.start_ms - 25 && currentMs <= w.end_ms + 35
    );
    const isSpeaking = Boolean(activeWord);
    const mouthOpen = isSpeaking
      ? 0.3 + 0.7 * Math.abs(Math.sin(timeSec * 15.5))
      : 0.08;

    // 1. Animate 3D Perspective Camera (`orbit_smooth` / `dolly_in` / `sky_tracking` / `hero_low_angle`)
    const camMode = props?.camera_rig || (preset === "sky_flight_3d" ? "sky_tracking" : "orbit_smooth");
    const baseDist = isVertical ? 6.65 : 5.85;
    if (camMode === "dolly_in") {
      const z = baseDist + 0.85 - progress * 1.35;
      b.camera.position.set(Math.sin(timeSec * 0.7) * 0.45, 2.05 - progress * 0.2, z);
      b.camera.lookAt(0, 1.35, 0);
    } else if (camMode === "sky_tracking") {
      b.camera.position.set(
        Math.sin(timeSec * 1.1) * 1.35,
        1.75 + Math.cos(timeSec * 1.4) * 0.35,
        baseDist - 0.35
      );
      b.camera.lookAt(0, 1.45, 0);
    } else if (camMode === "hero_low_angle") {
      b.camera.position.set(Math.sin(timeSec * 0.9) * 1.1, 1.25, baseDist - 0.25);
      b.camera.lookAt(0, 1.55, 0);
    } else {
      // Smooth 3D cinema orbit proving genuine 3D parallax on every object & character!
      const orbitAngle = -0.34 + progress * 0.68;
      b.camera.position.set(
        Math.sin(orbitAngle) * baseDist * 0.52,
        2.05 + Math.sin(timeSec * 1.2) * 0.12,
        Math.cos(orbitAngle) * baseDist
      );
      b.camera.lookAt(0, 1.38, 0);
    }

    // 2. Animate 3D Environment Props (Swinging Pink Anywhere Door, Floating 3D Gadget, Scrolling 3D Clouds)
    if (b.doorLeafPivot) {
      const openProgress = Math.min(1, Math.max(0, (progress - 0.12) / 0.55));
      b.doorLeafPivot.rotation.y = -openProgress * 1.75;
    }
    if (b.floatingGadgetGroup) {
      b.floatingGadgetGroup.position.y = 1.85 + Math.sin(timeSec * 3.8) * 0.22;
      b.floatingGadgetGroup.rotation.y = timeSec * 2.2;
      b.floatingGadgetGroup.rotation.x = Math.sin(timeSec * 1.7) * 0.45;
    }
    if (b.cloudsGroup) {
      b.cloudsGroup.children.forEach((cloud, cIdx) => {
        const zSpan = 19;
        const rawZ = ((-10 + cIdx * 1.6 + timeSec * 4.8) % zSpan);
        cloud.position.z = rawZ > 6 ? rawZ - zSpan : rawZ;
      });
    }

    // 3. Animate Every Articulated 3D Character Rig
    b.actors.forEach((ac, idx) => {
      const phase = idx * 1.4;
      const act = ac.spec.action;

      // Natural blinking in 3D
      const blink = ((currentMs + idx * 680) % 2700) > 2530 ? 0.1 : 1.0;
      ac.leftEyeGroup.scale.y = blink;
      ac.rightEyeGroup.scale.y = blink;

      // 3D Syllable Lip-Sync Mouth!
      const charMouth =
        act === "panic_jump" || act === "celebrate_3d"
          ? Math.max(mouthOpen, 0.55 + 0.35 * Math.abs(Math.sin(timeSec * 10 + phase)))
          : mouthOpen;
      ac.mouthMesh.scale.set(1.15, 0.16 + charMouth * 0.85, 0.38);
      ac.tongueMesh.scale.set(1.0, 0.2 + charMouth * 0.55, 0.42);
      ac.tongueMesh.visible = charMouth > 0.22;

      // Spinning 3D Bamboo-Copter Rotor!
      if (ac.copterRotor) {
        ac.copterRotor.rotation.y = timeSec * 28;
      }
      if (ac.tailGroup) {
        ac.tailGroup.rotation.z = Math.sin(timeSec * 6.5 + phase) * 0.38;
      }

      // Reset base transforms before action pose
      ac.root.position.set(ac.baseX, ac.baseY, ac.baseZ);
      ac.bodyGroup.rotation.set(0, 0, 0);

      if (act === "fly_copter" || preset === "sky_flight_3d") {
        // Soaring 3D flight banking & hovering in mid-air!
        ac.root.position.y = ac.baseY + Math.sin(timeSec * 3.2 + phase) * 0.28;
        ac.root.position.x = ac.baseX + Math.cos(timeSec * 2.0 + phase) * 0.22;
        ac.bodyGroup.rotation.x = 0.26;
        ac.bodyGroup.rotation.z = Math.sin(timeSec * 2.4 + phase) * 0.16;
        ac.headGroup.rotation.set(-0.18, Math.sin(timeSec * 2.2 + phase) * 0.22, 0);
        ac.leftArmPivot.rotation.set(-0.6, 0, 0.75 + Math.sin(timeSec * 5 + phase) * 0.2);
        ac.rightArmPivot.rotation.set(-0.6, 0, -0.75 - Math.sin(timeSec * 5 + phase) * 0.2);
        ac.leftLegPivot.rotation.x = 0.25 + Math.sin(timeSec * 4 + phase) * 0.18;
        ac.rightLegPivot.rotation.x = 0.25 - Math.sin(timeSec * 4 + phase) * 0.18;
      } else if (act === "panic_jump") {
        // Nobita-style frantic jumping & waving arms in 3D!
        ac.root.position.y = ac.baseY + Math.abs(Math.sin(timeSec * 8.5 + phase)) * 0.42;
        ac.headGroup.rotation.set(0, Math.sin(timeSec * 9) * 0.28, Math.sin(timeSec * 7) * 0.12);
        ac.leftArmPivot.rotation.set(0, 0, 2.1 + Math.sin(timeSec * 14) * 0.45);
        ac.rightArmPivot.rotation.set(0, 0, -2.1 - Math.cos(timeSec * 14) * 0.45);
        ac.leftLegPivot.rotation.x = Math.sin(timeSec * 12) * 0.55;
        ac.rightLegPivot.rotation.x = -Math.sin(timeSec * 12) * 0.55;
      } else if (act === "pull_gadget") {
        // Robot Cat reaching into 4D pocket & presenting glowing 3D gadget!
        ac.root.position.y = ac.baseY + Math.abs(Math.sin(timeSec * 4)) * 0.1;
        ac.headGroup.rotation.set(0.05, Math.sin(timeSec * 3) * 0.22, 0.08);
        ac.rightArmPivot.rotation.set(-1.35 + Math.sin(timeSec * 5) * 0.2, 0, -0.35);
        ac.leftArmPivot.rotation.set(-0.4, 0, 0.45 + Math.sin(timeSec * 4) * 0.15);
        ac.leftLegPivot.rotation.x = Math.sin(timeSec * 4) * 0.15;
        ac.rightLegPivot.rotation.x = -Math.sin(timeSec * 4) * 0.15;
      } else if (act === "walk_happy") {
        // Walking cheerfully in 3D toward the Anywhere Door / Park!
        const walkCycle = timeSec * 7.5 + phase;
        ac.root.position.y = ac.baseY + Math.abs(Math.sin(walkCycle)) * 0.14;
        ac.root.position.z = ac.baseZ + Math.sin(timeSec * 1.5) * 0.35;
        ac.headGroup.rotation.set(0, Math.sin(timeSec * 3 + phase) * 0.2, Math.sin(walkCycle) * 0.06);
        ac.leftLegPivot.rotation.x = Math.sin(walkCycle) * 0.62;
        ac.rightLegPivot.rotation.x = -Math.sin(walkCycle) * 0.62;
        ac.leftArmPivot.rotation.x = -Math.sin(walkCycle) * 0.52;
        ac.rightArmPivot.rotation.x = Math.sin(walkCycle) * 0.52;
      } else if (act === "fight_3d") {
        // 3D Brawling Lunge & Punches!
        const dir = ac.baseX < 0 ? 1 : -1;
        ac.root.position.x = ac.baseX + dir * Math.abs(Math.sin(timeSec * 6.5)) * 0.55;
        ac.root.position.y = ac.baseY + Math.abs(Math.sin(timeSec * 6.5)) * 0.32;
        ac.leftArmPivot.rotation.x = -1.2 + Math.sin(timeSec * 16) * 0.9;
        ac.rightArmPivot.rotation.x = -1.2 + Math.cos(timeSec * 16) * 0.9;
        ac.leftLegPivot.rotation.x = Math.sin(timeSec * 12) * 0.5;
        ac.rightLegPivot.rotation.x = -Math.sin(timeSec * 12) * 0.5;
      } else if (act === "celebrate_3d") {
        ac.root.position.y = ac.baseY + Math.abs(Math.sin(timeSec * 6.5 + phase)) * 0.3;
        ac.headGroup.rotation.set(-0.08, Math.sin(timeSec * 3.5 + phase) * 0.24, 0);
        ac.leftArmPivot.rotation.set(0, 0, 2.35 + Math.sin(timeSec * 9 + phase) * 0.25);
        ac.rightArmPivot.rotation.set(0, 0, -2.35 - Math.sin(timeSec * 9 + phase) * 0.25);
        ac.leftLegPivot.rotation.x = Math.sin(timeSec * 6.5 + phase) * 0.28;
        ac.rightLegPivot.rotation.x = -Math.sin(timeSec * 6.5 + phase) * 0.28;
      } else {
        // `talk_wave` / `record_3d`
        ac.root.position.y = ac.baseY + Math.sin(timeSec * 3.5 + phase) * 0.06;
        ac.headGroup.rotation.set(
          isSpeaking ? Math.sin(timeSec * 8) * 0.08 : 0,
          Math.sin(timeSec * 2.4 + phase) * 0.22,
          Math.sin(timeSec * 3.2 + phase) * 0.07
        );
        ac.rightArmPivot.rotation.set(-0.85, 0, -1.55 + Math.sin(timeSec * 8.5) * 0.35);
        ac.leftArmPivot.rotation.set(0, 0, 0.32 + Math.sin(timeSec * 3.5) * 0.1);
        ac.leftLegPivot.rotation.x = 0;
        ac.rightLegPivot.rotation.x = 0;
      }
    });

    b.renderer.render(b.scene, b.camera);
  }, [frame, fps, durationMs, wordTimestamps, preset, props?.camera_rig, isVertical]);

  // Suppress unused Effect lint when running outside browser
  useEffect(() => {}, []);

  const entrance = spring({
    frame,
    fps,
    config: { damping: 14, stiffness: 150 },
  });

  return (
    <div
      style={{
        width: "100%",
        height: "100%",
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
        justifyContent: "flex-start",
        paddingTop: isVertical ? 250 : 165,
      }}
    >
      <div
        style={{
          width: stageW,
          height: stageH,
          borderRadius: 44,
          overflow: "hidden",
          position: "relative",
          border: `4px solid ${brandKit.primary_color || "#38BDF8"}AA`,
          boxShadow: "0 32px 90px rgba(0, 0, 0, 0.68)",
          transform: `scale(${0.94 + entrance * 0.06})`,
          opacity: entrance,
          backgroundColor: "#0F172A",
        }}
      >
        <canvas
          ref={canvasRef}
          width={stageW}
          height={stageH}
          style={{ width: "100%", height: "100%", display: "block" }}
        />

        {/* Top-Left 3D CGI Engine Badge */}
        <div
          style={{
            position: "absolute",
            top: 24,
            left: 28,
            backgroundColor: "rgba(15, 23, 42, 0.78)",
            border: "2px solid rgba(56, 189, 248, 0.65)",
            color: "#E0F2FE",
            padding: "8px 20px",
            borderRadius: 999,
            fontSize: 20,
            fontWeight: 900,
            letterSpacing: "0.05em",
          }}
        >
          🎬 REAL-TIME 3D CGI • WEBGL ENGINE
        </div>

        {/* Bottom 3D Story Callout Pill */}
        {props?.callout_3d && (
          <div
            style={{
              position: "absolute",
              bottom: 26,
              left: "50%",
              transform: "translateX(-50%)",
              backgroundColor: "rgba(254, 240, 138, 0.96)",
              color: "#1E1B4B",
              padding: "12px 30px",
              borderRadius: 999,
              border: "4px solid #F59E0B",
              fontSize: 26,
              fontWeight: 900,
              whiteSpace: "nowrap",
              boxShadow: "0 14px 34px rgba(0,0,0,0.45)",
            }}
          >
            {props.callout_3d}
          </div>
        )}
      </div>
    </div>
  );
};
