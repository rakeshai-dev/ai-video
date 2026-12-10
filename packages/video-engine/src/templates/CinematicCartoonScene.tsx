import React from "react";
import { spring, useCurrentFrame, useVideoConfig } from "remotion";
import {
  BrandKitConfig,
  CinematicCartoonProps,
  WordTimestamp,
} from "../types/schema";

interface Props {
  props: CinematicCartoonProps;
  wordTimestamps: WordTimestamp[];
  headline: string;
  durationMs: number;
  isVertical: boolean;
  brandKit: BrandKitConfig;
}

// Helper: 2-bone limb joint calculator (returns knee/elbow and foot/hand coordinates)
function solveTwoBone(
  hipX: number,
  hipY: number,
  len1: number,
  len2: number,
  upperDeg: number,
  bendDeg: number
) {
  const a1 = (upperDeg * Math.PI) / 180;
  const a2 = ((upperDeg + bendDeg) * Math.PI) / 180;
  const midX = hipX + Math.sin(a1) * len1;
  const midY = hipY + Math.cos(a1) * len1;
  const endX = midX + Math.sin(a2) * len2;
  const endY = midY + Math.cos(a2) * len2;
  return { midX, midY, endX, endY };
}

export const CinematicCartoonScene: React.FC<Props> = ({
  props,
  wordTimestamps,
  durationMs,
  isVertical,
  brandKit,
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const t = frame / fps;
  const currentMs = t * 1000;
  const safeDur = Math.max(3000, durationMs || 9000);
  const progress = Math.max(0, Math.min(1, currentMs / safeDur));

  const shot = props?.shot_type || "boy_running_rain";
  const weather =
    props?.weather ||
    (shot === "sunrise_reunion" || shot === "mother_elephant_charge"
      ? "golden_dawn"
      : shot === "lantern_standoff"
      ? "misty_night"
      : "monsoon_storm");

  const activeWord = (wordTimestamps || []).find(
    (w) => currentMs >= w.start_ms - 25 && currentMs <= w.end_ms + 35
  );
  const isSpeaking = Boolean(activeWord);

  // Parallax scrolling speed (fast tracking during running/charging shots!)
  const scrollSpeed =
    shot === "boy_running_rain"
      ? 260
      : shot === "mother_elephant_charge"
      ? 180
      : shot === "sunrise_reunion"
      ? 24
      : 40;

  const farScroll = (t * scrollSpeed * 0.16) % 960;
  const midScroll = (t * scrollSpeed * 0.48) % 960;
  const groundScroll = (t * scrollSpeed * 1.15) % 240;

  // Periodic monsoon lightning flash
  const lightningPhase = (t * 0.55) % 1;
  const lightningAlpha =
    weather === "monsoon_storm" && lightningPhase > 0.91 && lightningPhase < 0.96
      ? Math.sin(((lightningPhase - 0.91) / 0.05) * Math.PI) * 0.48
      : 0;

  // Sky palette per atmospheric mood
  const skyColors =
    weather === "golden_dawn"
      ? ["#1E1B4B", "#C2410C", "#FBBF24"]
      : weather === "misty_night"
      ? ["#020617", "#0F172A", "#1E293B"]
      : ["#090D16", "#1E293B", "#334155"];

  // -------------------------------------------------------------------------
  // 1. REAL 2-BONE IK ARTICULATED HUMAN BOY (AARAV) — RUNNING / WALKING / PULLING
  // -------------------------------------------------------------------------
  const renderAarav = (
    x: number,
    y: number,
    mode: "run" | "walk" | "pull_rope" | "wave_lantern" | "hug_happy",
    scale = 1.0,
    facingRight = true
  ) => {
    const flip = facingRight ? 1 : -1;
    const strideFreq = mode === "run" ? 8.2 : mode === "walk" ? 4.8 : 2.5;
    const phase = t * strideFreq;

    // Biomechanical torso lean & vertical bounce (peaks twice per full stride!)
    const torsoLean =
      mode === "run"
        ? 19 + Math.sin(phase * 2) * 3
        : mode === "pull_rope"
        ? -24 + Math.sin(t * 4.5) * 6
        : mode === "walk"
        ? 6
        : 2;

    const bobY =
      mode === "run"
        ? -Math.abs(Math.sin(phase)) * 18
        : mode === "walk"
        ? -Math.abs(Math.sin(phase)) * 7
        : Math.sin(t * 3) * 2.5;

    // 2-bone leg angles (Hip swing + sharp Knee bend on recovery!)
    const calcLeg = (ph: number) => {
      if (mode === "run") {
        const hip = Math.sin(ph) * 46;
        // Knee bends sharply when leg swings back/lifts, extends on forward strike
        const knee = -16 - Math.max(0, -Math.cos(ph)) * 82 - Math.max(0, Math.sin(ph)) * 22;
        return { hip, knee };
      }
      if (mode === "walk") {
        const hip = Math.sin(ph) * 26;
        const knee = -8 - Math.max(0, -Math.cos(ph)) * 42;
        return { hip, knee };
      }
      if (mode === "pull_rope") {
        return { hip: ph === phase ? 34 : -24, knee: ph === phase ? -44 : -28 };
      }
      return { hip: ph === phase ? 12 : -10, knee: -8 };
    };

    const legFar = calcLeg(phase + Math.PI);
    const legNear = calcLeg(phase);

    const hipX = 0;
    const hipY = 0;
    const lFar = solveTwoBone(hipX, hipY, 44, 42, legFar.hip, legFar.knee);
    const lNear = solveTwoBone(hipX, hipY, 44, 42, legNear.hip, legNear.knee);

    // 2-bone arm angles (opposite to legs + bent elbows!)
    const shoulderX = Math.sin((torsoLean * Math.PI) / 180) * 58;
    const shoulderY = -Math.cos((torsoLean * Math.PI) / 180) * 58;

    let armFarUpper = -Math.sin(phase) * 38;
    let armFarBend = 72;
    let armNearUpper = Math.sin(phase) * 42;
    let armNearBend = 78;

    if (mode === "run") {
      // Front near arm holds the glowing brass lantern forward!
      armNearUpper = 38 + Math.sin(phase) * 14;
      armNearBend = 48;
      armFarUpper = -Math.sin(phase) * 48;
      armFarBend = 85;
    } else if (mode === "pull_rope") {
      const heave = Math.sin(t * 4.5) * 10;
      armNearUpper = 62 + heave;
      armNearBend = 26;
      armFarUpper = 54 + heave;
      armFarBend = 32;
    } else if (mode === "wave_lantern") {
      armNearUpper = 72 + Math.sin(t * 5.2) * 34;
      armNearBend = 28;
      armFarUpper = -22;
      armFarBend = 35;
    } else if (mode === "hug_happy") {
      armNearUpper = 52 + Math.sin(t * 3) * 8;
      armNearBend = 40;
      armFarUpper = -16;
      armFarBend = 20;
    }

    const aFar = solveTwoBone(shoulderX, shoulderY, 34, 32, armFarUpper, armFarBend);
    const aNear = solveTwoBone(shoulderX, shoulderY, 34, 32, armNearUpper, armNearBend);

    const headX = Math.sin((torsoLean * Math.PI) / 180) * 82;
    const headY = -Math.cos((torsoLean * Math.PI) / 180) * 82;
    const blink = (currentMs % 2800) > 2650 ? 0.12 : 1;

    // Flowing red village scarf (`gamcha`) trailing dynamically in the wind!
    const scarfWind = mode === "run" ? 1.0 : 0.45;
    const sc1x = shoulderX - 38 * scarfWind;
    const sc1y = shoulderY + 10 + Math.sin(t * 14) * 10 * scarfWind;
    const sc2x = shoulderX - 88 * scarfWind;
    const sc2y = shoulderY + 4 + Math.cos(t * 14) * 16 * scarfWind;

    // Ground footstep splash when running!
    const splashNear = mode === "run" && lNear.endY > 74;
    const splashFar = mode === "run" && lFar.endY > 74;

    return (
      <g transform={`translate(${x}, ${y + bobY}) scale(${scale * flip}, ${scale})`}>
        {/* Soft dynamic ground shadow */}
        <ellipse cx="0" cy={88 - bobY} rx={44 - bobY * 0.4} ry="10" fill="rgba(0,0,0,0.45)" />

        {/* Animated Water/Mud Footstep Splashes! */}
        {(splashNear || splashFar) && (
          <g transform={`translate(${splashNear ? lNear.endX : lFar.endX}, ${84 - bobY})`}>
            {[-18, -8, 6, 16].map((sx, si) => (
              <circle
                key={si}
                cx={sx}
                cy={-Math.abs(Math.sin(t * 20 + si)) * 18}
                r={3.5 + (si % 2) * 2}
                fill="#BAE6FD"
                opacity="0.78"
              />
            ))}
          </g>
        )}

        {/* Flowing Village Scarf Behind Torso */}
        <path
          d={`M ${shoulderX - 6} ${shoulderY + 2} Q ${sc1x} ${sc1y} ${sc2x} ${sc2y}`}
          stroke="#DC2626"
          strokeWidth="13"
          strokeLinecap="round"
          fill="none"
        />
        <path
          d={`M ${shoulderX - 6} ${shoulderY + 6} Q ${sc1x + 4} ${sc1y + 8} ${sc2x + 8} ${sc2y + 10}`}
          stroke="#F59E0B"
          strokeWidth="4"
          strokeLinecap="round"
          fill="none"
        />

        {/* FAR ARM (2-Bone: Upper Arm -> Elbow -> Forearm) */}
        <g strokeLinecap="round" strokeLinejoin="round">
          <line x1={shoulderX} y1={shoulderY} x2={aFar.midX} y2={aFar.midY} stroke="#B45309" strokeWidth="14" />
          <line x1={aFar.midX} y1={aFar.midY} x2={aFar.endX} y2={aFar.endY} stroke="#C2855A" strokeWidth="12" />
          <circle cx={aFar.endX} cy={aFar.endY} r="7.5" fill="#C2855A" />
        </g>

        {/* FAR LEG (2-Bone: Thigh -> Knee -> Shin -> Foot) */}
        <g strokeLinecap="round" strokeLinejoin="round">
          <line x1={hipX} y1={hipY} x2={lFar.midX} y2={lFar.midY} stroke="#1E293B" strokeWidth="18" />
          <line x1={lFar.midX} y1={lFar.midY} x2={lFar.endX} y2={lFar.endY} stroke="#B87A50" strokeWidth="14" />
          <ellipse cx={lFar.endX + 6} cy={lFar.endY + 3} rx="13" ry="6" fill="#451A03" />
        </g>

        {/* TORSO (Shaded Indian Village Kurta / Tunic) */}
        <g transform={`rotate(${torsoLean})`}>
          <path
            d="M -20 -64 L 22 -64 L 26 8 L -24 8 Z"
            fill="url(#kurtaGrad)"
            stroke="#7C2D12"
            strokeWidth="2.5"
          />
          {/* Kurta collar */}
          <path d="M -8 -62 L 6 -44 L 14 -62" stroke="#FEF3C7" strokeWidth="3" fill="none" />
        </g>

        {/* NEAR LEG (2-Bone: Thigh -> Knee -> Shin -> Foot) */}
        <g strokeLinecap="round" strokeLinejoin="round">
          <line x1={hipX} y1={hipY} x2={lNear.midX} y2={lNear.midY} stroke="#334155" strokeWidth="19" />
          <line x1={lNear.midX} y1={lNear.midY} x2={lNear.endX} y2={lNear.endY} stroke="#D99B6C" strokeWidth="14.5" />
          <ellipse cx={lNear.endX + 7} cy={lNear.endY + 3} rx="14" ry="6.5" fill="#78350F" />
        </g>

        {/* EXPRESSIVE ILLUSTRATED HEAD + WIND-SWEPT HAIR */}
        <g transform={`translate(${headX}, ${headY}) rotate(${torsoLean * 0.35})`}>
          {/* Warm skin head */}
          <ellipse cx="0" cy="-16" rx="26" ry="28" fill="url(#skinGrad)" stroke="#7C2D12" strokeWidth="2.2" />
          {/* Wind-swept dark hair */}
          <path
            d={`M -26 -20 C -28 -48 16 -54 25 -28 C 12 -32 -4 -30 -16 -24 C -26 -16 -34 ${-8 + Math.sin(t * 12) * 5} -38 ${-12 + Math.sin(t * 12) * 5} Z`}
            fill="#0F172A"
          />
          {/* Expressive Blinking Eye (3/4 profile) */}
          <g transform={`translate(11, -18) scale(1, ${blink})`}>
            <ellipse cx="0" cy="0" rx="5.5" ry="6.5" fill="#FFFFFF" />
            <circle cx="1.8" cy="0" r="3.4" fill="#0F172A" />
            <circle cx="0.5" cy="-2" r="1.4" fill="#FFFFFF" />
          </g>
          {/* Determined Eyebrow */}
          <line
            x1="4"
            y1={mode === "hug_happy" ? -28 : -26}
            x2="18"
            y2={mode === "hug_happy" ? -29 : -24}
            stroke="#0F172A"
            strokeWidth="3.2"
            strokeLinecap="round"
          />
          {/* Mouth */}
          {mode === "hug_happy" ? (
            <path d="M 8 -4 Q 15 2 21 -5" stroke="#7C2D12" strokeWidth="2.8" fill="none" strokeLinecap="round" />
          ) : (
            <ellipse cx="14" cy="-3" rx="4.5" ry={isSpeaking ? 5 : 2.5} fill="#7F1D1D" />
          )}
        </g>

        {/* NEAR ARM (2-Bone) + GLOWING BRASS LANTERN (if running or waving lantern!) */}
        <g strokeLinecap="round" strokeLinejoin="round">
          <line x1={shoulderX} y1={shoulderY} x2={aNear.midX} y2={aNear.midY} stroke="#EA580C" strokeWidth="15" />
          <line x1={aNear.midX} y1={aNear.midY} x2={aNear.endX} y2={aNear.endY} stroke="#D99B6C" strokeWidth="12.5" />
          <circle cx={aNear.endX} cy={aNear.endY} r="8" fill="#D99B6C" />

          {(mode === "run" || mode === "wave_lantern") && (
            <g
              transform={`translate(${aNear.endX}, ${aNear.endY + 4}) rotate(${
                Math.sin(t * 7) * 14 - torsoLean * 0.6
              })`}
            >
              {/* Volumetric Warm Lantern Glow Cone */}
              <circle cx="0" cy="24" r={105 + Math.sin(t * 14) * 10} fill="url(#lanternGlow)" />
              {/* Brass Handle & Lantern Body */}
              <path d="M -8 0 Q 0 -10 8 0" stroke="#FBBF24" strokeWidth="3" fill="none" />
              <rect x="-11" y="4" width="22" height="28" rx="5" fill="#FEF08A" stroke="#B45309" strokeWidth="3" />
              <ellipse cx="0" cy="18" rx="5" ry="8" fill="#FFFFFF" />
              <rect x="-14" y="2" width="28" height="6" rx="2" fill="#92400E" />
              <rect x="-14" y="30" width="28" height="6" rx="2" fill="#92400E" />
            </g>
          )}
        </g>
      </g>
    );
  };

  // -------------------------------------------------------------------------
  // 2. REAL 4-LEG QUADRUPED ARTICULATED ELEPHANT (BABY & GIANT MOTHER!)
  // -------------------------------------------------------------------------
  const renderElephant = (
    x: number,
    y: number,
    mode: "trapped" | "walk" | "charge" | "hug_boy",
    scale = 0.78,
    facingRight = true,
    isMother = false
  ) => {
    const flip = facingRight ? 1 : -1;
    const freq = mode === "charge" ? 7.0 : mode === "walk" ? 4.2 : 2.8;
    const ph = t * freq;

    const bob =
      mode === "charge"
        ? -Math.abs(Math.sin(ph)) * 14
        : mode === "walk"
        ? -Math.abs(Math.sin(ph)) * 6
        : Math.sin(t * 3.5) * 4;

    const legSwing = (offset: number) =>
      mode === "charge"
        ? Math.sin(ph + offset) * 32
        : mode === "walk"
        ? Math.sin(ph + offset) * 20
        : mode === "trapped"
        ? Math.sin(t * 5 + offset) * 12
        : 0;

    const earFlap = Math.sin(t * (mode === "charge" ? 9 : 4.2)) * 12;
    const trunkCurl =
      mode === "charge"
        ? -45 + Math.sin(t * 7) * 15 // high trumpeting trunk!
        : mode === "hug_boy"
        ? -12 + Math.sin(t * 3) * 10
        : mode === "trapped"
        ? -30 + Math.sin(t * 5) * 18
        : 10 + Math.sin(t * 3) * 12;

    const bodyGradId = isMother ? "motherEleGrad" : "babyEleGrad";
    const blink = ((currentMs + (isMother ? 900 : 200)) % 2900) > 2740 ? 0.12 : 1;

    return (
      <g transform={`translate(${x}, ${y + bob}) scale(${scale * flip}, ${scale})`}>
        {/* Shadow */}
        <ellipse cx="0" cy={96 - bob} rx="84" ry="16" fill="rgba(0,0,0,0.42)" />

        {/* Swishing Tail */}
        <path
          d={`M -78 10 Q -105 32 ${-98 + Math.sin(t * 6) * 12} 58`}
          stroke="#475569"
          strokeWidth="7"
          strokeLinecap="round"
          fill="none"
        />

        {/* FAR LEGS (Back-Far & Front-Far) */}
        {[
          { lx: -46, ang: legSwing(Math.PI) },
          { lx: 38, ang: legSwing(Math.PI * 1.5) },
        ].map((lg, i) => (
          <g key={i} transform={`translate(${lg.lx}, 34) rotate(${lg.ang})`}>
            <rect x="-15" y="0" width="30" height="58" rx="12" fill="#334155" stroke="#1E293B" strokeWidth="2.5" />
            <ellipse cx="4" cy="58" rx="17" ry="8" fill="#1E293B" />
          </g>
        ))}

        {/* ROUNDED SHADED ELEPHANT BODY */}
        <ellipse cx="-6" cy="14" rx="76" ry="52" fill={`url(#${bodyGradId})`} stroke="#1E293B" strokeWidth="3" />

        {/* NEAR LEGS (Back-Near & Front-Near) */}
        {[
          { lx: -34, ang: legSwing(0) },
          { lx: 46, ang: legSwing(Math.PI * 0.5) },
        ].map((lg, i) => (
          <g key={i} transform={`translate(${lg.lx}, 38) rotate(${lg.ang})`}>
            <rect x="-16" y="0" width="32" height="58" rx="13" fill={`url(#${bodyGradId})`} stroke="#1E293B" strokeWidth="2.8" />
            {/* Cute elephant toenails */}
            <circle cx="8" cy="56" r="4" fill="#CBD5E1" />
            <circle cx="15" cy="54" r="3.5" fill="#CBD5E1" />
          </g>
        ))}

        {/* HEAD, FLAPPING EAR, IVORY TUSK & EXPRESSIVE CURVING TRUNK */}
        <g transform={`translate(66, -18) rotate(${Math.sin(t * 3.5) * 4})`}>
          {/* Elephant Head */}
          <ellipse cx="0" cy="0" rx="44" ry="40" fill={`url(#${bodyGradId})`} stroke="#1E293B" strokeWidth="3" />

          {/* Big Flapping Shaded Ear */}
          <g transform={`translate(-22, -4) rotate(${earFlap})`}>
            <ellipse cx="-16" cy="8" rx="28" ry="38" fill="#475569" stroke="#1E293B" strokeWidth="2.8" />
            <ellipse cx="-14" cy="10" rx="16" ry="24" fill="#FDA4AF" opacity="0.45" />
          </g>

          {/* Curved Ivory Tusks (Large on Mother Elephant, tiny cute nub on Baby) */}
          <path
            d={isMother ? "M 28 14 Q 64 26 78 -4 Q 56 12 28 6 Z" : "M 26 14 Q 40 20 46 8 Q 36 12 26 8 Z"}
            fill="#FEF9C3"
            stroke="#CA8A04"
            strokeWidth="2"
          />

          {/* Articulated Sweeping Trunk */}
          <path
            d={`M 36 2 Q 72 ${18 + trunkCurl * 0.5} ${88 + Math.cos(t * 4) * 8} ${
              28 + trunkCurl
            }`}
            stroke={`url(#${bodyGradId})`}
            strokeWidth={isMother ? "22" : "18"}
            strokeLinecap="round"
            fill="none"
          />

          {/* Expressive Blinking Eye */}
          <g transform={`translate(14, -10) scale(1, ${blink})`}>
            <ellipse cx="0" cy="0" rx="7.5" ry="8.5" fill="#FFFFFF" stroke="#0F172A" strokeWidth="2" />
            <circle cx="2" cy="0" r="4.5" fill="#0F172A" />
            <circle cx="0.5" cy="-2.5" r="1.8" fill="#FFFFFF" />
          </g>
        </g>
      </g>
    );
  };

  const entrance = spring({ frame, fps, config: { damping: 14, stiffness: 140 } });
  const stageW = isVertical ? 960 : 1480;
  const stageH = isVertical ? 1150 : 650;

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
          borderRadius: 42,
          overflow: "hidden",
          position: "relative",
          border: `3.5px solid ${brandKit.primary_color || "#F59E0B"}88`,
          boxShadow: "0 32px 95px rgba(0, 0, 0, 0.72)",
          transform: `scale(${0.95 + entrance * 0.05})`,
          opacity: entrance,
        }}
      >
        <svg
          width="100%"
          height="100%"
          viewBox="0 0 960 1050"
          preserveAspectRatio="xMidYMid slice"
        >
          <defs>
            <linearGradient id="cinSky" x1="0%" y1="0%" x2="0%" y2="100%">
              <stop offset="0%" stopColor={skyColors[0]} />
              <stop offset="55%" stopColor={skyColors[1]} />
              <stop offset="100%" stopColor={skyColors[2]} />
            </linearGradient>
            <linearGradient id="kurtaGrad" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stopColor="#FB923C" />
              <stop offset="100%" stopColor="#C2410C" />
            </linearGradient>
            <radialGradient id="skinGrad" cx="35%" cy="30%" r="70%">
              <stop offset="0%" stopColor="#FDBA74" />
              <stop offset="100%" stopColor="#B45309" />
            </radialGradient>
            <radialGradient id="lanternGlow" cx="50%" cy="50%" r="50%">
              <stop offset="0%" stopColor="#FEF08A" stopOpacity="0.88" />
              <stop offset="45%" stopColor="#F59E0B" stopOpacity="0.35" />
              <stop offset="100%" stopColor="#F59E0B" stopOpacity="0" />
            </radialGradient>
            <linearGradient id="babyEleGrad" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stopColor="#94A3B8" />
              <stop offset="100%" stopColor="#475569" />
            </linearGradient>
            <linearGradient id="motherEleGrad" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" stopColor="#64748B" />
              <stop offset="100%" stopColor="#1E293B" />
            </linearGradient>
            <radialGradient id="dawnSun" cx="50%" cy="50%" r="50%">
              <stop offset="0%" stopColor="#FEF9C3" stopOpacity="1" />
              <stop offset="40%" stopColor="#F59E0B" stopOpacity="0.55" />
              <stop offset="100%" stopColor="#EA580C" stopOpacity="0" />
            </radialGradient>
          </defs>

          {/* 1. ATMOSPHERIC SKY */}
          <rect x="0" y="0" width="960" height="1050" fill="url(#cinSky)" />

          {/* Golden Sunrise Sunbeams on Dawn Shots */}
          {weather === "golden_dawn" && (
            <g>
              <circle cx="480" cy="480" r="340" fill="url(#dawnSun)" />
              <circle cx="480" cy="480" r="95" fill="#FEF08A" />
            </g>
          )}

          {/* 2. PARALLAX FAR HILLS (Layer 1 — Slow Scroll) */}
          {[0, 960].map((baseX, i) => (
            <g key={i} transform={`translate(${baseX - farScroll}, 0)`}>
              <path
                d="M 0 650 Q 160 440 340 580 Q 560 400 780 560 Q 880 480 960 650 L 960 1050 L 0 1050 Z"
                fill={weather === "golden_dawn" ? "#431407" : "#0F172A"}
                opacity="0.72"
              />
            </g>
          ))}

          {/* 3. PARALLAX MID TREES & GLOWING INDIAN VILLAGE HUTS (Layer 2 — Medium Scroll) */}
          {[0, 960].map((baseX, i) => (
            <g key={i} transform={`translate(${baseX - midScroll}, 0)`}>
              {/* Village Huts with Warm Glowing Windows */}
              {[140, 620].map((hx, hi) => (
                <g key={hi} transform={`translate(${hx}, 575)`}>
                  <rect x="0" y="35" width="120" height="75" fill="#1E293B" />
                  <polygon points="-18,38 60,-18 138,38" fill="#0F172A" />
                  <rect x="42" y="55" width="32" height="28" rx="4" fill="#FBBF24" opacity="0.88" />
                </g>
              ))}
              {/* Swaying Banyan / Monsoon Trees */}
              {[360, 840].map((tx, ti) => (
                <g key={ti} transform={`translate(${tx}, 680) rotate(${Math.sin(t * 2.2 + ti) * 3})`}>
                  <rect x="-16" y="-210" width="32" height="220" fill="#1E1B4B" />
                  <circle cx="0" cy="-220" r="92" fill={weather === "golden_dawn" ? "#14532D" : "#064E3B"} />
                  <circle cx="-55" cy="-180" r="62" fill={weather === "golden_dawn" ? "#15803D" : "#065F46"} />
                  <circle cx="58" cy="-185" r="68" fill={weather === "golden_dawn" ? "#166534" : "#047857"} />
                </g>
              ))}
            </g>
          ))}

          {/* 4. GROUND / MUDDY RIVERBANK ROAD (Layer 3 — Fast Parallax Scroll) */}
          <rect
            x="0"
            y="675"
            width="960"
            height="380"
            fill={weather === "golden_dawn" ? "#166534" : "#1E293B"}
          />
          <rect
            x="0"
            y="720"
            width="960"
            height="145"
            fill={weather === "golden_dawn" ? "#78350F" : "#27272A"}
          />
          {/* Scrolling Road Texture / Puddles / Grass Tufts */}
          {Array.from({ length: 6 }).map((_, gIdx) => {
            const gx = gIdx * 240 - groundScroll;
            return (
              <g key={gIdx} transform={`translate(${gx}, 770)`}>
                <ellipse cx="60" cy="22" rx="46" ry="9" fill="#38BDF8" opacity="0.24" />
                <path d="M 160 10 L 166 -12 L 172 10 L 180 -8 L 186 10" stroke="#15803D" strokeWidth="5" fill="none" />
              </g>
            );
          })}

          {/* 5. SHOT-SPECIFIC CINEMATIC ACTION CHOREOGRAPHY */}
          {shot === "storm_ditch_trapped" && (
            <g>
              {/* Flooded muddy river ditch trapping the frightened baby elephant */}
              <ellipse cx="480" cy="815" rx="220" ry="62" fill="#0F172A" />
              <ellipse cx="480" cy="825" rx="185" ry="42" fill="#0369A1" opacity="0.72" />
              {renderElephant(465, 735, "trapped", 0.92, true, false)}
              {/* Floating frightened cry waves */}
              <text x="580" y={635 + Math.sin(t * 6) * 8} fontSize="42">
                💧🐘
              </text>
            </g>
          )}

          {shot === "boy_running_rain" && (
            <g>
              {/* Side-tracking full-speed running shot with lantern & splashes! */}
              {renderAarav(440 + Math.sin(t * 1.4) * 35, 705, "run", 1.35, true)}
            </g>
          )}

          {shot === "river_rope_rescue" && (
            <g>
              {/* Flooded river on right, Aarav bracing & pulling taut rescue rope on left! */}
              <rect x="520" y="750" width="460" height="190" fill="#0369A1" opacity="0.75" />
              {/* Taut Rescue Rope connecting Aarav's hands to Baby Elephant */}
              <line
                x1={295 + Math.sin(t * 4.5) * 10}
                y1="675"
                x2={645 - progress * 85}
                y2={745 - progress * 35}
                stroke="#FDE68A"
                strokeWidth="8"
                strokeDasharray="14 4"
              />
              {renderAarav(255, 700, "pull_rope", 1.28, true)}
              {renderElephant(675 - progress * 90, 740 - progress * 42, "walk", 0.88, false, false)}
            </g>
          )}

          {shot === "lantern_standoff" && (
            <g>
              {/* Glowing yellow wolf eyes emerging from dark forest mist on the right! */}
              {[
                [735, 675],
                [825, 710],
                [775, 755],
              ].map(([wx, wy], wi) => (
                <g key={wi} transform={`translate(${wx - Math.sin(t * 2 + wi) * 14}, ${wy})`}>
                  <ellipse cx="-12" cy="0" rx="8" ry="4.5" fill="#FACC15" />
                  <ellipse cx="12" cy="0" rx="8" ry="4.5" fill="#FACC15" />
                </g>
              ))}
              {/* Baby Elephant safely tucked behind brave Aarav */}
              {renderElephant(220, 725, "trapped", 0.85, true, false)}
              {renderAarav(435, 705, "wave_lantern", 1.32, true)}
            </g>
          )}

          {shot === "mother_elephant_charge" && (
            <g>
              {/* Giant Mother Elephant charging powerfully across golden dawn mist! */}
              {renderElephant(260 + progress * 240, 685, "charge", 1.48, true, true)}
              {renderElephant(690, 745, "walk", 0.76, false, false)}
              {renderAarav(795, 710, "hug_happy", 1.15, false)}
            </g>
          )}

          {shot === "sunrise_reunion" && (
            <g>
              {/* Warm Golden Sunrise Reunion: Mother Elephant + Baby Elephant hugging Aarav! */}
              {renderElephant(240, 680, "walk", 1.38, true, true)}
              {renderElephant(515, 738, "hug_boy", 0.86, true, false)}
              {renderAarav(665, 712, "hug_happy", 1.22, false)}
              {/* Floating warm golden hearts */}
              {[0, 1, 2].map((hIdx) => {
                const p = (t * 0.55 + hIdx * 0.33) % 1;
                return (
                  <text
                    key={hIdx}
                    x={565 + hIdx * 42}
                    y={660 - p * 180}
                    fontSize="36"
                    opacity={Math.sin(p * Math.PI)}
                  >
                    💛
                  </text>
                );
              })}
            </g>
          )}

          {/* 6. SLANTED ANIMATED MONSOON RAIN & LIGHTNING FLASH */}
          {weather === "monsoon_storm" && (
            <g stroke="#BAE6FD" strokeWidth="2.4" opacity="0.52">
              {Array.from({ length: 36 }).map((_, rIdx) => {
                const rx = ((rIdx * 79 + t * 180) % 1060) - 50;
                const ry = ((rIdx * 131 + t * 920) % 1120) - 60;
                return <line key={rIdx} x1={rx} y1={ry} x2={rx - 14} y2={ry + 44} />;
              })}
            </g>
          )}
          {lightningAlpha > 0 && (
            <rect x="0" y="0" width="960" height="1050" fill="#E0F2FE" opacity={lightningAlpha} />
          )}

          {/* 7. CINEMATIC LETTERBOX VIGNETTE */}
          <rect x="0" y="0" width="960" height="44" fill="rgba(0,0,0,0.55)" />
          <rect x="0" y="1006" width="960" height="44" fill="rgba(0,0,0,0.55)" />
        </svg>

        {/* Bottom Story Beat Caption Pill */}
        {props?.story_caption && (
          <div
            style={{
              position: "absolute",
              bottom: 52,
              left: "50%",
              transform: "translateX(-50%)",
              backgroundColor: "rgba(15, 23, 42, 0.88)",
              color: "#FEF08A",
              padding: "11px 28px",
              borderRadius: 999,
              border: "2.5px solid rgba(251, 191, 36, 0.7)",
              fontSize: 24,
              fontWeight: 900,
              whiteSpace: "nowrap",
              boxShadow: "0 12px 32px rgba(0,0,0,0.55)",
            }}
          >
            {props.story_caption}
          </div>
        )}
      </div>
    </div>
  );
};
