import React from "react";
import { spring, useCurrentFrame, useVideoConfig } from "remotion";
import {
  BrandKitConfig,
  CartoonActorSpec,
  CartoonSpecies,
  CartoonStoryProps,
  WordTimestamp,
} from "../types/schema";

interface Props {
  props: CartoonStoryProps;
  wordTimestamps: WordTimestamp[];
  headline: string;
  durationMs: number;
  isVertical: boolean;
  brandKit: BrandKitConfig;
}

function getActorStageCoords(
  position: CartoonActorSpec["position"],
  idx: number,
  total: number
): { x: number; y: number; defaultScale: number; zOrder: number } {
  switch (position) {
    case "left":
      return { x: 215, y: 690, defaultScale: 1.0, zOrder: 2 };
    case "center_left":
      return { x: 335, y: 675, defaultScale: 1.05, zOrder: 3 };
    case "center":
      return { x: 480, y: 685, defaultScale: 1.08, zOrder: 3 };
    case "center_right":
      return { x: 625, y: 675, defaultScale: 1.05, zOrder: 3 };
    case "right":
      return { x: 755, y: 690, defaultScale: 1.0, zOrder: 2 };
    case "foreground_left":
      return { x: 235, y: 845, defaultScale: 0.96, zOrder: 5 };
    case "foreground_right":
      return { x: 735, y: 845, defaultScale: 0.96, zOrder: 5 };
    default: {
      const span = 640;
      const step = total > 1 ? span / (total - 1) : 0;
      return {
        x: total > 1 ? 160 + idx * step : 480,
        y: 700,
        defaultScale: 1.0,
        zOrder: 3,
      };
    }
  }
}

export const CartoonStoryScene: React.FC<Props> = ({
  props,
  wordTimestamps,
  headline,
  durationMs,
  isVertical,
  brandKit,
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const timeSec = frame / fps;
  const currentMs = timeSec * 1000;
  const safeDurationMs = Math.max(3000, durationMs || 6800);
  const progress = Math.max(0, Math.min(1, currentMs / safeDurationMs));

  const activeWord = (wordTimestamps || []).find(
    (w) => currentMs >= w.start_ms - 25 && currentMs <= w.end_ms + 35
  );
  const isNarrating = Boolean(activeWord);
  const talkPulse = isNarrating ? 0.35 + 0.65 * Math.abs(Math.sin(timeSec * 15)) : 0;

  const env = props?.environment || "jungle_clearing";
  const fx = props?.scene_fx || "brawl_dust";
  const actors: CartoonActorSpec[] =
    Array.isArray(props?.actors) && props.actors.length > 0
      ? props.actors
      : [
          { species: "lion", action: "fight_left", position: "center_left" },
          { species: "lion_rival", action: "fight_right", position: "center_right", flip_x: true },
          { species: "cat", action: "record_phone", position: "foreground_left" },
          { species: "donkey", action: "laugh_point", position: "foreground_right", flip_x: true },
        ];

  const stageSpring = spring({
    frame,
    fps,
    config: { damping: 14, stiffness: 150 },
  });

  // Subtle cartoon impact camera shake during intense brawl
  const hasFighting = actors.some(
    (a) => a.action === "fight_left" || a.action === "fight_right"
  );
  const hitPulse = Math.pow(Math.max(0, Math.sin(timeSec * 7.5)), 6);
  const shakeX = hasFighting ? Math.sin(timeSec * 42) * 5 * hitPulse : 0;
  const shakeY = hasFighting ? Math.cos(timeSec * 36) * 4 * hitPulse : 0;

  // Sky palette per environment
  const skyGrad =
    env === "treetop_signal"
      ? ["#0F172A", "#1E1B4B", "#312E81"]
      : env === "sunset_stage"
      ? ["#7C2D12", "#EA580C", "#FBBF24"]
      : env === "forest_crowd"
      ? ["#064E3B", "#047857", "#34D399"]
      : ["#0284C7", "#38BDF8", "#BAE6FD"];

  // Render an articulated 2D cartoon animal actor in SVG space (centered at 0,0, feet around y=+115)
  const renderAnimalActor = (actor: CartoonActorSpec, idx: number) => {
    const coords = getActorStageCoords(actor.position, idx, actors.length);
    const scale = (actor.scale || coords.defaultScale) * (isVertical ? 1 : 0.92);
    const phase = idx * 1.3;

    // Action-driven whole-body kinematics
    let offsetX = 0;
    let offsetY = Math.sin(timeSec * 3.4 + phase) * 4;
    let bodyTilt = 0;

    if (actor.action === "fight_left") {
      // Lunges right into clash + leaps!
      offsetX = Math.sin(timeSec * 7.5) * 44;
      offsetY = -Math.abs(Math.sin(timeSec * 7.5)) * 32;
      bodyTilt = 12 + Math.sin(timeSec * 15) * 10;
    } else if (actor.action === "fight_right") {
      // Lunges left into clash + leaps!
      offsetX = -Math.sin(timeSec * 7.5) * 44;
      offsetY = -Math.abs(Math.cos(timeSec * 7.5)) * 30;
      bodyTilt = -12 - Math.sin(timeSec * 15) * 10;
    } else if (actor.action === "laugh_point" || actor.action === "celebrate") {
      offsetY = -Math.abs(Math.sin(timeSec * 8.5 + phase)) * 22;
      bodyTilt = Math.sin(timeSec * 8.5 + phase) * 7;
    } else if (actor.action === "watch_phone") {
      offsetY = -Math.abs(Math.sin(timeSec * 6.2 + phase)) * 12;
      bodyTilt = Math.sin(timeSec * 4 + phase) * 4;
    } else if (actor.action === "embarrassed") {
      offsetX = Math.sin(timeSec * 22 + phase) * 2.5; // nervous shiver!
      offsetY = Math.sin(timeSec * 2.5) * 3;
    }

    const blink = ((currentMs + idx * 700) % 2600) > 2440 ? 0.12 : 1;

    // Species color palettes
    const speciesPalette: Record<
      CartoonSpecies,
      { body: string; belly: string; dark: string; mane?: string }
    > = {
      lion: { body: "#F59E0B", belly: "#FDE68A", dark: "#78350F", mane: "#78350F" },
      lion_rival: { body: "#D97706", belly: "#FED7AA", dark: "#451A03", mane: "#7F1D1D" },
      cat: { body: "#FB923C", belly: "#FFEDD5", dark: "#9A3412" },
      donkey: { body: "#94A3B8", belly: "#E2E8F0", dark: "#334155" },
      monkey: { body: "#92400E", belly: "#FDE68A", dark: "#451A03" },
      elephant: { body: "#60A5FA", belly: "#DBEAFE", dark: "#1E3A8A" },
      fox: { body: "#EA580C", belly: "#FEF3C7", dark: "#7C2D12" },
    };
    const pal = speciesPalette[actor.species] || speciesPalette.lion;

    const isFighting =
      actor.action === "fight_left" || actor.action === "fight_right";
    const isLaughing =
      actor.action === "laugh_point" ||
      actor.action === "watch_phone" ||
      actor.action === "celebrate";
    const isHoldingPhone =
      actor.action === "record_phone" ||
      actor.action === "upload_viral" ||
      actor.action === "watch_phone";
    const isShocked = actor.action === "embarrassed";

    // Limb angles
    const leftLegDeg = isFighting
      ? Math.sin(timeSec * 14 + phase) * 34
      : isLaughing
      ? Math.sin(timeSec * 9 + phase) * 18
      : Math.sin(timeSec * 3 + phase) * 5;
    const rightLegDeg = -leftLegDeg;

    const rightArmDeg = isFighting
      ? -55 + Math.sin(timeSec * 18) * 58 // fast paw swipes!
      : isHoldingPhone
      ? -42 + Math.sin(timeSec * 4) * 4 // holding phone steady/tapping
      : actor.action === "laugh_point"
      ? -38 + Math.sin(timeSec * 10) * 18 // pointing & laughing!
      : actor.action === "celebrate"
      ? -115 + Math.sin(timeSec * 9) * 20
      : -18 + Math.sin(timeSec * 5) * 12;

    const leftArmDeg = isFighting
      ? -35 + Math.cos(timeSec * 18) * 55
      : isHoldingPhone
      ? -28 + Math.cos(timeSec * 6) * 8
      : actor.action === "celebrate"
      ? 115 - Math.sin(timeSec * 9) * 20
      : 18 + Math.sin(timeSec * 4 + phase) * 10;

    const tailDeg = Math.sin(timeSec * (isFighting ? 12 : 5.5) + phase) * 22;
    const flipScale = actor.flip_x ? -1 : 1;

    // Mouth openness
    const mouthOpen = isFighting
      ? 0.65 + 0.35 * Math.abs(Math.sin(timeSec * 12))
      : isLaughing
      ? 0.45 + 0.55 * Math.abs(Math.sin(timeSec * 11 + phase))
      : isShocked
      ? 0.75
      : talkPulse;

    return (
      <g
        key={`${actor.species}_${idx}`}
        transform={`translate(${coords.x + offsetX}, ${coords.y + offsetY}) scale(${
          scale * flipScale
        }, ${scale}) rotate(${bodyTilt * flipScale})`}
      >
        {/* Ground Shadow */}
        <ellipse
          cx="0"
          cy="122"
          rx="58"
          ry="13"
          fill="rgba(0,0,0,0.32)"
        />

        {/* Animated Swishing Tail */}
        <g transform={`translate(-36, 52) rotate(${tailDeg})`}>
          <path
            d="M 0 0 Q -48 -14 -52 -58"
            stroke={pal.body}
            strokeWidth="12"
            strokeLinecap="round"
            fill="none"
          />
          <circle cx="-52" cy="-60" r="10" fill={pal.dark} />
        </g>

        {/* Articulated Left & Right Legs */}
        <g transform={`translate(-22, 74) rotate(${leftLegDeg})`}>
          <rect x="-13" y="0" width="26" height="44" rx="12" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
          <ellipse cx="2" cy="44" rx="16" ry="9" fill={pal.belly} stroke={pal.dark} strokeWidth="2.5" />
        </g>
        <g transform={`translate(22, 74) rotate(${rightLegDeg})`}>
          <rect x="-13" y="0" width="26" height="44" rx="12" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
          <ellipse cx="2" cy="44" rx="16" ry="9" fill={pal.belly} stroke={pal.dark} strokeWidth="2.5" />
        </g>

        {/* Left Arm */}
        <g transform={`translate(-44, 12) rotate(${leftArmDeg})`}>
          <rect x="-46" y="-12" width="52" height="24" rx="12" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
          <circle cx="-48" cy="0" r="14" fill={pal.belly} stroke={pal.dark} strokeWidth="2.5" />
        </g>

        {/* Cartoon Torso & Belly */}
        <ellipse cx="0" cy="34" rx="52" ry="56" fill={pal.body} stroke={pal.dark} strokeWidth="3.5" />
        <ellipse cx="0" cy="40" rx="33" ry="38" fill={pal.belly} />

        {/* HEAD & SPECIES FEATURES */}
        <g transform={`translate(0, -52) rotate(${Math.sin(timeSec * 5 + phase) * 4})`}>
          {/* Species-specific Mane or Ears */}
          {(actor.species === "lion" || actor.species === "lion_rival") && (
            <g>
              {Array.from({ length: 12 }).map((_, mIdx) => {
                const ang = (mIdx / 12) * Math.PI * 2;
                return (
                  <circle
                    key={mIdx}
                    cx={Math.cos(ang) * 62}
                    cy={Math.sin(ang) * 60}
                    r="25"
                    fill={pal.mane}
                    stroke="#270E02"
                    strokeWidth="2.5"
                  />
                );
              })}
              <circle cx="0" cy="0" r="64" fill={pal.mane} />
              <circle cx="-44" cy="-46" r="16" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
              <circle cx="44" cy="-46" r="16" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
            </g>
          )}

          {actor.species === "cat" && (
            <g>
              {/* Pointed twitching cat ears */}
              <polygon
                points="-46,-24 -56,-74 -14,-44"
                fill={pal.body}
                stroke={pal.dark}
                strokeWidth="3"
              />
              <polygon points="-43,-30 -50,-62 -22,-42" fill="#FDA4AF" />
              <polygon
                points="46,-24 56,-74 14,-44"
                fill={pal.body}
                stroke={pal.dark}
                strokeWidth="3"
              />
              <polygon points="43,-30 50,-62 22,-42" fill="#FDA4AF" />
            </g>
          )}

          {actor.species === "donkey" && (
            <g>
              {/* Long floppy bouncing donkey ears! */}
              <g transform={`translate(-28, -42) rotate(${-18 + Math.sin(timeSec * 9 + phase) * 16})`}>
                <ellipse cx="0" cy="-38" rx="14" ry="42" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
                <ellipse cx="0" cy="-36" rx="7" ry="28" fill="#FDA4AF" />
              </g>
              <g transform={`translate(28, -42) rotate(${18 - Math.sin(timeSec * 9 + phase) * 16})`}>
                <ellipse cx="0" cy="-38" rx="14" ry="42" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
                <ellipse cx="0" cy="-36" rx="7" ry="28" fill="#FDA4AF" />
              </g>
              {/* Dark tuft */}
              <polygon points="-8,-48 0,-68 10,-48" fill="#1E293B" />
            </g>
          )}

          {actor.species === "monkey" && (
            <g>
              <circle cx="-54" cy="-4" r="18" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
              <circle cx="-54" cy="-4" r="10" fill={pal.belly} />
              <circle cx="54" cy="-4" r="18" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
              <circle cx="54" cy="-4" r="10" fill={pal.belly} />
            </g>
          )}

          {actor.species === "elephant" && (
            <g>
              {/* Big flapping elephant ears */}
              <ellipse
                cx="-62"
                cy="-2"
                rx="28"
                ry="38"
                fill={pal.body}
                stroke={pal.dark}
                strokeWidth="3"
              />
              <ellipse
                cx="62"
                cy="-2"
                rx="28"
                ry="38"
                fill={pal.body}
                stroke={pal.dark}
                strokeWidth="3"
              />
            </g>
          )}

          {actor.species === "fox" && (
            <g>
              <polygon points="-48,-22 -60,-76 -14,-44" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
              <polygon points="48,-22 60,-76 14,-44" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
            </g>
          )}

          {/* Main Cartoon Head */}
          <ellipse cx="0" cy="0" rx="50" ry="46" fill={pal.body} stroke={pal.dark} strokeWidth="3.5" />

          {/* Cat tabby stripes */}
          {actor.species === "cat" && (
            <g stroke={pal.dark} strokeWidth="3.5" strokeLinecap="round">
              <line x1="-8" y1="-38" x2="-4" y2="-26" />
              <line x1="0" y1="-40" x2="0" y2="-26" />
              <line x1="8" y1="-38" x2="4" y2="-26" />
            </g>
          )}

          {/* Embarrassed Band-Aid + Sliding Blue Sweat Drop + Cheek Blush! */}
          {isShocked && (
            <g>
              {/* Crossed cartoon band-aid on forehead */}
              <rect
                x="10"
                y="-38"
                width="28"
                height="10"
                rx="4"
                transform="rotate(18, 24, -33)"
                fill="#FDE68A"
                stroke="#92400E"
                strokeWidth="2"
              />
              {/* Red embarrassed blush */}
              <ellipse cx="-32" cy="10" rx="11" ry="6" fill="#FB7185" opacity="0.7" />
              <ellipse cx="32" cy="10" rx="11" ry="6" fill="#FB7185" opacity="0.7" />
              {/* Animated sliding blue sweat drop */}
              <path
                d={`M -42 ${-26 + ((timeSec * 28) % 24)} C -48 ${-14 + ((timeSec * 28) % 24)} -36 ${-14 + ((timeSec * 28) % 24)} -42 ${-26 + ((timeSec * 28) % 24)} Z`}
                fill="#38BDF8"
                stroke="#0284C7"
                strokeWidth="1.5"
              />
            </g>
          )}

          {/* Expressive Blinking Eyes */}
          {[-19, 19].map((ex, eIdx) => (
            <g key={eIdx} transform={`translate(${ex}, -10) scale(1, ${blink})`}>
              <ellipse
                cx="0"
                cy="0"
                rx={isShocked ? 14 : 12}
                ry={isShocked ? 15 : 13}
                fill="#FFFFFF"
                stroke={pal.dark}
                strokeWidth="2.5"
              />
              <circle
                cx={isFighting ? 3 : 2}
                cy={0}
                r={isShocked ? 4.5 : 6.5}
                fill={actor.species === "cat" ? "#15803D" : "#0F172A"}
              />
              <circle cx="0" cy="-3" r="2.2" fill="#FFFFFF" />
            </g>
          ))}

          {/* Dynamic Eyebrows (Angry V in fight, High Arched in laugh/shock) */}
          {isFighting ? (
            <g stroke="#270E02" strokeWidth="5" strokeLinecap="round">
              <line x1="-32" y1="-28" x2="-8" y2="-20" />
              <line x1="32" y1="-28" x2="8" y2="-20" />
            </g>
          ) : (
            <g stroke={pal.dark} strokeWidth="4.5" strokeLinecap="round" fill="none">
              <path d="M -30 -26 Q -19 -34 -8 -26" />
              <path d="M 8 -26 Q 19 -34 30 -26" />
            </g>
          )}

          {/* Snout / Trunk / Muzzle + Animated Mouth */}
          {actor.species === "elephant" ? (
            <path
              d={`M 0 2 Q 18 ${22 - Math.sin(timeSec * 6) * 14} 34 ${8 - Math.sin(timeSec * 6) * 18}`}
              stroke={pal.body}
              strokeWidth="14"
              strokeLinecap="round"
              fill="none"
            />
          ) : (
            <ellipse cx="0" cy="14" rx="24" ry="17" fill={pal.belly} />
          )}

          {/* Nose */}
          {actor.species !== "elephant" && (
            <ellipse cx="0" cy="5" rx="8" ry="5.5" fill="#1E293B" />
          )}

          {/* Cat Whiskers */}
          {actor.species === "cat" && (
            <g stroke={pal.dark} strokeWidth="2">
              <line x1="-20" y1="10" x2="-48" y2="6" />
              <line x1="-20" y1="15" x2="-48" y2="17" />
              <line x1="20" y1="10" x2="48" y2="6" />
              <line x1="20" y1="15" x2="48" y2="17" />
            </g>
          )}

          {/* Animated Speaking / Roaring / Laughing Mouth */}
          {mouthOpen > 0.15 ? (
            <g transform="translate(0, 18)">
              <ellipse
                cx="0"
                cy={mouthOpen * 4}
                rx={isShocked ? 10 : 16}
                ry={5 + mouthOpen * 10}
                fill="#450A0A"
                stroke={pal.dark}
                strokeWidth="2.5"
              />
              {/* Donkey goofy buck teeth OR Lion roaring fangs! */}
              {actor.species === "donkey" && (
                <rect x="-8" y={-3} width="16" height="7" rx="2" fill="#FFFFFF" />
              )}
              {(actor.species === "lion" || actor.species === "lion_rival") && (
                <g fill="#FFFFFF">
                  <polygon points="-11,-2 -8,6 -5,-2" />
                  <polygon points="11,-2 8,6 5,-2" />
                </g>
              )}
              <ellipse cx="0" cy={mouthOpen * 8 + 2} rx="9" ry="4" fill="#FB7185" />
            </g>
          ) : (
            <path
              d="M -14 16 Q 0 26 14 16"
              stroke={pal.dark}
              strokeWidth="3.5"
              strokeLinecap="round"
              fill="none"
            />
          )}

          {/* Floating Laugh Tear Emoji when laughing hard */}
          {actor.action === "laugh_point" && (
            <text
              x="38"
              y={-18 + Math.sin(timeSec * 8) * 6}
              fontSize="26"
              transform={`scale(${flipScale}, 1)`}
            >
              🤣
            </text>
          )}
        </g>

        {/* Right Arm + Smartphone Prop (if recording, uploading, or watching viral video!) */}
        <g transform={`translate(42, 10) rotate(${rightArmDeg})`}>
          <rect x="-6" y="-12" width="54" height="24" rx="12" fill={pal.body} stroke={pal.dark} strokeWidth="3" />
          <circle cx="50" cy="0" r="14" fill={pal.belly} stroke={pal.dark} strokeWidth="2.5" />

          {isHoldingPhone && (
            <g transform="translate(56, -24)">
              {/* Glowing Smartphone in Paw */}
              <rect
                x="-14"
                y="-24"
                width="28"
                height="48"
                rx="6"
                fill="#0F172A"
                stroke="#38BDF8"
                strokeWidth="2.5"
              />
              <rect x="-10" y="-18" width="20" height="36" rx="3" fill="#38BDF8" opacity="0.85" />
              {/* Blinking red REC dot when recording */}
              {actor.action === "record_phone" && (
                <circle
                  cx="0"
                  cy="-12"
                  r="4.5"
                  fill="#EF4444"
                  opacity={Math.sin(timeSec * 10) > 0 ? 1 : 0.25}
                />
              )}
            </g>
          )}
        </g>
      </g>
    );
  };

  // Sort actors back-to-front by zOrder so foreground Cat & Donkey sit cleanly in front of fighting Lions
  const sortedActors = [...actors]
    .map((a, idx) => ({
      actor: a,
      idx,
      z: getActorStageCoords(a.position, idx, actors.length).zOrder,
    }))
    .sort((a, b) => a.z - b.z);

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
          borderRadius: 44,
          overflow: "hidden",
          position: "relative",
          border: `4px solid ${brandKit.primary_color || "#F59E0B"}99`,
          boxShadow: "0 30px 90px rgba(0, 0, 0, 0.65)",
          transform: `scale(${0.94 + stageSpring * 0.06}) translate(${shakeX}px, ${shakeY}px)`,
          opacity: stageSpring,
        }}
      >
        <svg
          width="100%"
          height="100%"
          viewBox="0 0 960 1050"
          preserveAspectRatio="xMidYMid slice"
        >
          <defs>
            <linearGradient id="cartoonSky" x1="0%" y1="0%" x2="0%" y2="100%">
              <stop offset="0%" stopColor={skyGrad[0]} />
              <stop offset="55%" stopColor={skyGrad[1]} />
              <stop offset="100%" stopColor={skyGrad[2]} />
            </linearGradient>
            <linearGradient id="grassHill" x1="0%" y1="0%" x2="0%" y2="100%">
              <stop offset="0%" stopColor="#22C55E" />
              <stop offset="45%" stopColor="#16A34A" />
              <stop offset="100%" stopColor="#14532D" />
            </linearGradient>
          </defs>

          {/* 1. Animated Sky & Drifting Cartoon Clouds */}
          <rect x="0" y="0" width="960" height="1050" fill="url(#cartoonSky)" />
          {[0, 1, 2].map((cIdx) => {
            const cx = ((cIdx * 340 + timeSec * 28) % 1120) - 80;
            const cy = 115 + cIdx * 55;
            return (
              <g key={cIdx} transform={`translate(${cx}, ${cy})`} opacity="0.72">
                <ellipse cx="0" cy="0" rx="68" ry="26" fill="#FFFFFF" />
                <circle cx="-26" cy="-14" r="28" fill="#FFFFFF" />
                <circle cx="18" cy="-18" r="34" fill="#FFFFFF" />
              </g>
            );
          })}

          {/* 2. Swaying Jungle Canopy Trees & Hanging Vines */}
          {[-20, 880].map((tx, tIdx) => {
            const sway = Math.sin(timeSec * 1.9 + tIdx) * 4;
            return (
              <g key={tIdx} transform={`translate(${tx}, 520) rotate(${sway})`}>
                <rect x="18" y="-340" width="56" height="440" rx="18" fill="#78350F" />
                <circle cx="45" cy="-350" r="135" fill="#15803D" />
                <circle cx="10" cy="-290" r="95" fill="#16A34A" />
                <circle cx="95" cy="-295" r="105" fill="#22C55E" />
              </g>
            );
          })}

          {/* Hanging Jungle Vines */}
          {[180, 460, 760].map((vx, vIdx) => {
            const vSway = Math.sin(timeSec * 2.4 + vIdx) * 14;
            return (
              <path
                key={vIdx}
                d={`M ${vx} 0 Q ${vx + vSway} 120 ${vx + vSway * 1.4} 230`}
                stroke="#15803D"
                strokeWidth="8"
                strokeLinecap="round"
                fill="none"
              />
            );
          })}

          {/* 3. Rolling Jungle Clearing Ground & Dirt Path */}
          <ellipse cx="480" cy="760" rx="680" ry="240" fill="#16A34A" />
          <rect x="0" y="640" width="960" height="420" fill="url(#grassHill)" />
          <ellipse cx="480" cy="735" rx="370" ry="95" fill="#D97706" opacity="0.48" />

          {/* 4. Brawl Dust Cloud BEHIND / BETWEEN Fighting Lions */}
          {(fx === "brawl_dust" || hasFighting) && (
            <g transform="translate(480, 655)">
              {[0, 1, 2, 3, 4, 5].map((dIdx) => {
                const ang = (dIdx / 6) * Math.PI * 2 + timeSec * 4.5;
                const rad = 52 + Math.sin(timeSec * 9 + dIdx) * 22;
                return (
                  <circle
                    key={dIdx}
                    cx={Math.cos(ang) * rad}
                    cy={Math.sin(ang) * (rad * 0.55)}
                    r={38 + (dIdx % 2) * 14}
                    fill="#FEF3C7"
                    opacity="0.62"
                  />
                );
              })}
              {/* Popping Comic Impact Star */}
              <g transform={`scale(${0.85 + hitPulse * 0.45}) rotate(${Math.sin(timeSec * 8) * 12})`}>
                <polygon
                  points="0,-78 22,-26 78,-34 38,8 62,62 6,34 -46,66 -30,10 -76,-28 -20,-24"
                  fill="#EF4444"
                  stroke="#FEF08A"
                  strokeWidth="5"
                />
                <text
                  x="0"
                  y="10"
                  textAnchor="middle"
                  fontSize="30"
                  fontWeight="900"
                  fill="#FEF08A"
                >
                  💥 POW!
                </text>
              </g>
            </g>
          )}

          {/* 5. Viral Upload Radio Waves (Scene FX: viral_upload_waves) */}
          {fx === "viral_upload_waves" && (
            <g transform="translate(480, 470)">
              {[0, 1, 2].map((wIdx) => {
                const p = (timeSec * 0.9 + wIdx * 0.33) % 1;
                return (
                  <circle
                    key={wIdx}
                    cx="0"
                    cy="0"
                    r={40 + p * 340}
                    fill="none"
                    stroke="#38BDF8"
                    strokeWidth={8 * (1 - p)}
                    opacity={1 - p}
                  />
                );
              })}
              <text x="0" y={-90 - ((timeSec * 60) % 90)} textAnchor="middle" fontSize="54">
                📲🚀
              </text>
            </g>
          )}

          {/* 6. RENDER ALL ARTICULATED 2D ANIMAL ACTORS */}
          {sortedActors.map(({ actor, idx }) => renderAnimalActor(actor, idx))}

          {/* 7. Foreground Jungle Leaves / Peeking Bushes */}
          <g transform={`translate(0, ${Math.sin(timeSec * 2.2) * 4})`}>
            <circle cx="55" cy="995" r="95" fill="#14532D" />
            <circle cx="155" cy="1020" r="80" fill="#15803D" />
            <circle cx="905" cy="995" r="95" fill="#14532D" />
            <circle cx="805" cy="1020" r="80" fill="#15803D" />
          </g>

          {/* 8. Floating Viral Hearts & Share Stream (Scene FX: viral_hearts_stream) */}
          {fx === "viral_hearts_stream" && (
            <g>
              {["❤️", "😂", "🔥", "🔁", "🤣", "👑", "❤️", "😂"].map((emo, eIdx) => {
                const p = (timeSec * 0.55 + eIdx * 0.14) % 1;
                const ex = 120 + eIdx * 102 + Math.sin(timeSec * 4 + eIdx) * 24;
                const ey = 880 - p * 740;
                return (
                  <text
                    key={eIdx}
                    x={ex}
                    y={ey}
                    fontSize="44"
                    opacity={Math.sin(p * Math.PI)}
                  >
                    {emo}
                  </text>
                );
              })}
            </g>
          )}
        </svg>

        {/* OVERLAY A: Smartphone Camera Viewfinder (`phone_rec_overlay`) when Cat & Donkey Record! */}
        {fx === "phone_rec_overlay" && (
          <div
            style={{
              position: "absolute",
              inset: 28,
              border: "3px dashed rgba(255,255,255,0.55)",
              borderRadius: 28,
              pointerEvents: "none",
              display: "flex",
              flexDirection: "column",
              justifyContent: "space-between",
              padding: 24,
            }}
          >
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
              <div
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: 12,
                  backgroundColor: "rgba(15, 23, 42, 0.82)",
                  padding: "8px 20px",
                  borderRadius: 999,
                  border: "2px solid #EF4444",
                }}
              >
                <div
                  style={{
                    width: 16,
                    height: 16,
                    borderRadius: 99,
                    backgroundColor: "#EF4444",
                    opacity: Math.sin(timeSec * 8) > 0 ? 1 : 0.2,
                  }}
                />
                <span style={{ color: "#FFFFFF", fontSize: 22, fontWeight: 900, letterSpacing: "0.06em" }}>
                  REC • CAT & DONKEY CAM 4K
                </span>
              </div>

              <div
                style={{
                  backgroundColor: "rgba(15, 23, 42, 0.82)",
                  color: "#FBBF24",
                  padding: "8px 18px",
                  borderRadius: 999,
                  fontSize: 20,
                  fontWeight: 800,
                }}
              >
                🔍 2.5x LIVE ZOOM
              </div>
            </div>
          </div>
        )}

        {/* OVERLAY B: Viral Forest View Counter Banner (`viral_hearts_stream` / `shock_sweat`) */}
        {(fx === "viral_hearts_stream" || fx === "shock_sweat") && (
          <div
            style={{
              position: "absolute",
              top: 28,
              left: 36,
              right: 36,
              display: "flex",
              justifyContent: "space-between",
              alignItems: "center",
            }}
          >
            <div
              style={{
                backgroundColor: "rgba(220, 38, 38, 0.92)",
                color: "#FFFFFF",
                padding: "10px 24px",
                borderRadius: 999,
                fontSize: 24,
                fontWeight: 900,
                boxShadow: "0 10px 28px rgba(0,0,0,0.4)",
              }}
            >
              🔥 #1 TRENDING ON JUNGLE-GRAM
            </div>
            <div
              style={{
                backgroundColor: "rgba(15, 23, 42, 0.88)",
                color: "#34D399",
                padding: "10px 24px",
                borderRadius: 999,
                border: "2px solid #10B981",
                fontSize: 24,
                fontWeight: 900,
              }}
            >
              👁️ {Math.min(2500, Math.floor(180 + progress * 2320)).toLocaleString()}K VIEWS
            </div>
          </div>
        )}

        {/* Bottom-Top Story Action Callout Pill */}
        {(props?.comic_callout || props?.story_badge) && (
          <div
            style={{
              position: "absolute",
              bottom: 26,
              left: "50%",
              transform: `translateX(-50%) scale(${1 + Math.sin(timeSec * 5) * 0.03})`,
              backgroundColor: "#FEF08A",
              color: "#1E1B4B",
              padding: "12px 30px",
              borderRadius: 999,
              border: "4px solid #F59E0B",
              fontSize: 26,
              fontWeight: 900,
              whiteSpace: "nowrap",
              boxShadow: "0 14px 32px rgba(0,0,0,0.45)",
            }}
          >
            {props.comic_callout || props.story_badge}
          </div>
        )}
      </div>
    </div>
  );
};
