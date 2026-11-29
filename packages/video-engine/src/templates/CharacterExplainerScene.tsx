import React from "react";
import { interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";
import {
  BrandKitConfig,
  CharacterExplainerProps,
  ExplainerBoardStep,
  WordTimestamp,
} from "../types/schema";

interface Props {
  props: CharacterExplainerProps;
  wordTimestamps: WordTimestamp[];
  headline: string;
  durationMs: number;
  isVertical: boolean;
  brandKit: BrandKitConfig;
}

type Viseme = "REST" | "AA" | "OH" | "EE" | "MM";

function computeVisemeAtTime(
  currentMs: number,
  wordTimestamps: WordTimestamp[]
): { viseme: Viseme; mouthOpen: number; isSpeaking: boolean; emphasis: number } {
  const active = wordTimestamps.find(
    (w) => currentMs >= w.start_ms - 25 && currentMs <= w.end_ms + 35
  );
  if (!active) {
    return { viseme: "REST", mouthOpen: 0, isSpeaking: false, emphasis: 0 };
  }

  const wordDur = Math.max(90, active.end_ms - active.start_ms);
  const localT = Math.max(0, Math.min(1, (currentMs - active.start_ms) / wordDur));

  // Natural envelope: attack -> sustain -> brief consonant dip at end of word
  const envelope = Math.sin(localT * Math.PI);
  // Syllable pulse (~7.5 Hz) so multi-syllable Hindi/English words articulate clearly
  const syllableWave = 0.52 + 0.48 * Math.sin((currentMs / 1000) * Math.PI * 14.5);
  const rawOpen = Math.max(0.08, Math.min(1, envelope * (0.45 + 0.55 * syllableWave)));

  const chars = Array.from(active.word);
  const charIdx = Math.min(chars.length - 1, Math.floor(localT * chars.length));
  const ch = (chars[charIdx] || "").toLowerCase();

  // Brief lip-closure for bilabial consonants (म, प, ब, भ, m, p, b)
  if (/[मपबभmpb]/.test(ch) && syllableWave < 0.38) {
    return { viseme: "MM", mouthOpen: 0.05, isSpeaking: true, emphasis: envelope };
  }
  // Rounded vowels (ओ, औ, उ, ऊ, ो, ौ, ु, ू, o, u, w)
  if (/[ओऔउऊोौुूouw]/.test(ch)) {
    return {
      viseme: "OH",
      mouthOpen: Math.max(0.42, rawOpen * 0.88),
      isSpeaking: true,
      emphasis: envelope,
    };
  }
  // Wide grin vowels (इ, ई, ए, ऐ, ि, ी, े, ै, e, i, y)
  if (/[इईएऐिीेैeiy]/.test(ch)) {
    return {
      viseme: "EE",
      mouthOpen: Math.max(0.32, rawOpen * 0.72),
      isSpeaking: true,
      emphasis: envelope,
    };
  }

  // Open vowel default (आ, अ, ा, a, etc.)
  return {
    viseme: "AA",
    mouthOpen: Math.max(0.38, rawOpen),
    isSpeaking: true,
    emphasis: envelope,
  };
}

const DEFAULT_STEPS: ExplainerBoardStep[] = [
  {
    badge: "STEP 01",
    title: "कमाई बनाम बचत (Income vs Save)",
    detail: "सिर्फ सैलरी नहीं, हर महीने 20% स्मार्ट जगह लगाओ",
    icon: "💰",
    accent_hex: "#F59E0B",
  },
  {
    badge: "STEP 02",
    title: "कंपाउंडिंग का जादू (Compounding)",
    detail: "पैसा पैसे को कमाता है — समय के साथ रॉकेट ग्रोथ!",
    icon: "📈",
    accent_hex: "#10B981",
  },
  {
    badge: "STEP 03",
    title: "असली आज़ादी (Smart Freedom)",
    detail: "टेंशन फ्री लाइफ और शेरू भाई जैसा रॉयल स्वैग!",
    icon: "👑",
    accent_hex: "#6366F1",
  },
];

export const CharacterExplainerScene: React.FC<Props> = ({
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
  const safeDurationMs = Math.max(2500, durationMs || 7000);
  const sceneProgress = Math.max(0, Math.min(1, currentMs / safeDurationMs));

  const steps =
    Array.isArray(props?.steps) && props.steps.length > 0
      ? props.steps.slice(0, 3)
      : DEFAULT_STEPS;

  const activeStepIdx = Math.min(
    steps.length - 1,
    Math.floor(sceneProgress * steps.length)
  );

  // Real syllable-level lip sync from ElevenLabs / TTS word timestamps
  const { viseme, mouthOpen, isSpeaking, emphasis } = computeVisemeAtTime(
    currentMs,
    wordTimestamps || []
  );

  // Living 2D character physics (every frame moves smoothly)
  const breathCycle = Math.sin(timeSec * 2.8);
  const talkBob = isSpeaking ? Math.sin(timeSec * 11) * 4.5 * emphasis : 0;
  const bodyBounceY = breathCycle * 4 + talkBob;
  const headTiltDeg =
    Math.sin(timeSec * 2.1) * 2.6 +
    (isSpeaking ? Math.sin(timeSec * 7.4) * 3.2 * emphasis : 0);

  // Natural eye blink every ~2.6s (140ms blink duration)
  const blinkPhase = (currentMs % 2650) / 2650;
  const eyeOpenRatio =
    blinkPhase > 0.93
      ? Math.abs((blinkPhase - 0.965) / 0.035)
      : 1;

  // Pupils glance briefly toward the explainer board when step changes, then at viewer
  const stepLocalProgress = (sceneProgress * steps.length) % 1;
  const lookingAtBoard = stepLocalProgress < 0.28;
  const pupilOffsetX = lookingAtBoard ? (isVertical ? 3.5 : 6.5) : Math.sin(timeSec * 1.4) * 1.6;
  const pupilOffsetY = lookingAtBoard ? (isVertical ? -4.5 : -1.5) : Math.cos(timeSec * 1.8) * 1.2;

  // Eyebrow lift on speech emphasis
  const browLiftY = (isSpeaking ? -5.5 * emphasis : 0) + (lookingAtBoard ? -3 : 0);

  // Ear twitch every ~2.1s
  const earTwitchDeg = Math.pow(Math.max(0, Math.sin(timeSec * 3.1)), 8) * 9;

  // Tail wag behind torso
  const tailWagDeg = Math.sin(timeSec * 4.2) * 15;

  // Gold medallion pendulum swing
  const chainSwingDeg = Math.sin(timeSec * 3.4 + 0.6) * 7;

  // Sunglasses diagonal light sweep
  const glintOffset = ((timeSec * 90) % 220) - 60;

  // Right arm (pointer stick arm) rotates to point at active step 0, 1, or 2 + waves on speech
  const basePointerAnglesVertical = [-58, -42, -26];
  const basePointerAnglesHorizontal = [-34, -14, 8];
  const targetArmAngle = isVertical
    ? basePointerAnglesVertical[activeStepIdx] ?? -42
    : basePointerAnglesHorizontal[activeStepIdx] ?? -14;
  const pointerWave = isSpeaking ? Math.sin(timeSec * 9.5) * 5.5 * emphasis : Math.sin(timeSec * 2.4) * 2;
  const rightArmDeg = targetArmAngle + pointerWave;

  // Left arm (prop arm: steaming chai / pumping dumbbell / spinning rupee coin / boss crown wave)
  const propType = props?.prop_type || "chai";
  const leftArmDeg =
    propType === "dumbbell"
      ? -18 + Math.sin(timeSec * 5.2) * 26 // energetic bicep curl!
      : propType === "coin"
      ? -8 + Math.sin(timeSec * 4.0) * 10
      : -10 + Math.sin(timeSec * 2.6) * 5;

  const coinBounceY = propType === "coin" ? Math.abs(Math.sin(timeSec * 4.0)) * -26 : 0;
  const coinScaleX = propType === "coin" ? Math.cos(timeSec * 6.5) : 1;

  // Entrance springs
  const stageSpring = spring({
    frame,
    fps,
    config: { damping: 13, stiffness: 140 },
  });
  const bubbleSpring = spring({
    frame: Math.max(0, frame - 10),
    fps,
    config: { damping: 11, stiffness: 165 },
  });

  const boardTitle = props?.board_title || `📚 ${headline}`;
  const speechBubble = props?.speech_bubble || "छोटे ध्यान से समझो! 💡🔥";

  // Render mouth interior SVG based on current viseme
  const renderMouthViseme = () => {
    const jawDrop = mouthOpen * 12;
    if (!isSpeaking || viseme === "REST") {
      return (
        <g transform="translate(0, 0)">
          {/* Confident Sheru Bhai cartoon grin */}
          <path
            d="M -22 -2 Q 0 15 24 -4"
            stroke="#3B1806"
            strokeWidth="4.5"
            strokeLinecap="round"
            fill="none"
          />
          <path
            d="M 21 -3 Q 27 -7 29 -1"
            stroke="#3B1806"
            strokeWidth="3.5"
            strokeLinecap="round"
            fill="none"
          />
        </g>
      );
    }

    if (viseme === "MM") {
      return (
        <g>
          <path
            d="M -20 2 Q 0 5 20 2"
            stroke="#3B1806"
            strokeWidth="5"
            strokeLinecap="round"
            fill="none"
          />
        </g>
      );
    }

    if (viseme === "OH") {
      const rx = 13 + mouthOpen * 5;
      const ry = 12 + mouthOpen * 9;
      return (
        <g>
          <ellipse cx="0" cy={4 + jawDrop * 0.4} rx={rx} ry={ry} fill="#450A0A" stroke="#3B1806" strokeWidth="3.5" />
          <ellipse cx="0" cy={10 + jawDrop * 0.5} rx={rx * 0.62} ry={ry * 0.42} fill="#FB7185" />
          <path d={`M ${-rx * 0.65} ${-ry * 0.45 + 4} Q 0 ${-ry * 0.25 + 4} ${rx * 0.65} ${-ry * 0.45 + 4}`} stroke="#FFFFFF" strokeWidth="4" strokeLinecap="round" />
        </g>
      );
    }

    if (viseme === "EE") {
      const h = 10 + mouthOpen * 10;
      return (
        <g>
          <rect
            x="-24"
            y="-1"
            width="48"
            height={h}
            rx="9"
            fill="#450A0A"
            stroke="#3B1806"
            strokeWidth="3.2"
          />
          {/* Upper teeth row */}
          <rect x="-20" y="0" width="40" height="5.5" rx="2.5" fill="#FFFFFF" />
          {/* Pink tongue */}
          <ellipse cx="0" cy={h - 3} rx="14" ry="4.5" fill="#FB7185" />
        </g>
      );
    }

    // Viseme "AA" — expressive wide speaking cartoon lion mouth with fangs & tongue
    const openH = 14 + jawDrop * 1.15;
    return (
      <g>
        <path
          d={`M -25 0 Q 0 -4 25 0 Q 22 ${openH} 0 ${openH + 4} Q -22 ${openH} -25 0 Z`}
          fill="#450A0A"
          stroke="#3B1806"
          strokeWidth="3.5"
        />
        {/* Upper white teeth + cute cartoon lion fangs */}
        <path
          d="M -19 1 L 19 1 L 16 6 L -16 6 Z"
          fill="#FFFFFF"
        />
        <polygon points="-16,2 -12,10 -9,2" fill="#FFFFFF" />
        <polygon points="16,2 12,10 9,2" fill="#FFFFFF" />
        {/* Animated pink tongue */}
        <ellipse cx="0" cy={openH - 2} rx="13" ry="6.5" fill="#FB7185" />
      </g>
    );
  };

  // Render Sheru Bhai full articulated 2D SVG rig
  const renderSheruRig = () => {
    const jawDropPx = isSpeaking ? mouthOpen * 7 : 0;

    return (
      <svg
        width={isVertical ? 490 : 540}
        height={isVertical ? 560 : 600}
        viewBox="0 0 460 520"
        style={{ overflow: "visible" }}
      >
        <defs>
          <radialGradient id="maneGrad" cx="50%" cy="42%" r="55%">
            <stop offset="0%" stopColor="#B45309" />
            <stop offset="65%" stopColor="#78350F" />
            <stop offset="100%" stopColor="#451A03" />
          </radialGradient>
          <linearGradient id="faceGrad" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stopColor="#FBBF24" />
            <stop offset="100%" stopColor="#D97706" />
          </linearGradient>
          <linearGradient id="hoodieGrad" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="#EA580C" />
            <stop offset="55%" stopColor="#DC2626" />
            <stop offset="100%" stopColor="#991B1B" />
          </linearGradient>
          <linearGradient id="shadeLens" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="#0F172A" stopOpacity="0.46" />
            <stop offset="100%" stopColor="#78350F" stopOpacity="0.34" />
          </linearGradient>
          <clipPath id="leftLensClip">
            <rect x="172" y="154" width="50" height="34" rx="11" />
          </clipPath>
          <clipPath id="rightLensClip">
            <rect x="238" y="154" width="50" height="34" rx="11" />
          </clipPath>
        </defs>

        {/* Dynamic floor shadow scaling with body bounce */}
        <ellipse
          cx="230"
          cy="495"
          rx={108 - bodyBounceY * 1.4}
          ry={16}
          fill="rgba(0, 0, 0, 0.42)"
        />

        {/* Whole character breathing/bouncing group */}
        <g transform={`translate(0, ${bodyBounceY})`}>
          {/* 1. SWAYING LION TAIL */}
          <g transform={`translate(148, 415) rotate(${tailWagDeg})`}>
            <path
              d="M 0 0 Q -68 -18 -72 -82 Q -74 -115 -48 -124"
              stroke="#D97706"
              strokeWidth="15"
              strokeLinecap="round"
              fill="none"
            />
            {/* Dark tail tuft */}
            <path
              d="M -48 -124 C -68 -140 -36 -158 -28 -134 C -22 -118 -38 -114 -48 -124 Z"
              fill="#451A03"
            />
          </g>

          {/* 2. RIGHT ARM (EXPLAINER POINTER STICK ARM — points up at active board step!) */}
          <g transform={`translate(302, 318) rotate(${rightArmDeg})`}>
            {/* Hoodie sleeve */}
            <rect
              x="-12"
              y="-22"
              width="98"
              height="42"
              rx="20"
              fill="url(#hoodieGrad)"
              stroke="#7F1D1D"
              strokeWidth="3"
            />
            {/* White cuff */}
            <rect x="76" y="-20" width="14" height="38" rx="6" fill="#FEF3C7" />
            {/* Golden lion paw */}
            <circle cx="102" cy="-1" r="20" fill="url(#faceGrad)" stroke="#92400E" strokeWidth="3" />
            {/* Glowing explainer pointer stick aimed at the board */}
            <line
              x1="112"
              y1="-6"
              x2="215"
              y2="-58"
              stroke="#FBBF24"
              strokeWidth="7"
              strokeLinecap="round"
            />
            <circle cx="218" cy="-60" r="9" fill="#FEF08A" stroke="#F59E0B" strokeWidth="3" />
            {/* Pulsing laser/pointer halo */}
            <circle
              cx="218"
              cy="-60"
              r={13 + Math.sin(timeSec * 8) * 4}
              fill="none"
              stroke="#FDE047"
              strokeWidth="2.5"
              opacity="0.75"
            />
          </g>

          {/* 3. BREATHING STREETWEAR HOODIE TORSO */}
          <g
            transform={`translate(230, 390) scale(1, ${1 + breathCycle * 0.018}) translate(-230, -390)`}
          >
            {/* Cartoon legs / joggers */}
            <rect x="182" y="438" width="36" height="52" rx="14" fill="#1E293B" stroke="#0F172A" strokeWidth="3" />
            <rect x="242" y="438" width="36" height="52" rx="14" fill="#1E293B" stroke="#0F172A" strokeWidth="3" />
            {/* Cool red-white sneakers */}
            <path d="M 172 482 Q 200 474 222 486 L 222 497 L 170 497 Z" fill="#F8FAFC" stroke="#DC2626" strokeWidth="3" />
            <path d="M 238 486 Q 260 474 288 482 L 290 497 L 238 497 Z" fill="#F8FAFC" stroke="#DC2626" strokeWidth="3" />

            {/* Main Hoodie Body */}
            <path
              d="M 142 308 Q 148 272 230 272 Q 312 272 318 308 L 328 442 Q 230 456 132 442 Z"
              fill="url(#hoodieGrad)"
              stroke="#7F1D1D"
              strokeWidth="3.5"
            />
            {/* Hoodie kangaroo pocket */}
            <path
              d="M 172 388 L 288 388 L 298 432 Q 230 440 162 432 Z"
              fill="#B91C1C"
              stroke="#7F1D1D"
              strokeWidth="2.5"
            />
            {/* Hoodie collar & drawstrings */}
            <path d="M 196 286 L 192 342" stroke="#FEF3C7" strokeWidth="4" strokeLinecap="round" />
            <path d="M 264 286 L 268 342" stroke="#FEF3C7" strokeWidth="4" strokeLinecap="round" />

            {/* Swinging Gold Chain + Medallion */}
            <g transform={`translate(230, 292) rotate(${chainSwingDeg})`}>
              <path
                d="M -42 0 Q 0 64 42 0"
                fill="none"
                stroke="#FBBF24"
                strokeWidth="7"
                strokeDasharray="8 3"
                strokeLinecap="round"
              />
              <circle cx="0" cy="40" r="15" fill="#F59E0B" stroke="#FEF08A" strokeWidth="3" />
              <text
                x="0"
                y="45"
                textAnchor="middle"
                fontSize="15"
                fontWeight="900"
                fill="#451A03"
              >
                ₹
              </text>
            </g>
          </g>

          {/* 4. LEFT ARM (ANIMATED PROP ARM: Steaming Chai / Dumbbell / Spinning Coin / Boss Gesture) */}
          <g transform={`translate(154, 322) rotate(${leftArmDeg})`}>
            <rect
              x="-82"
              y="-20"
              width="92"
              height="42"
              rx="20"
              fill="url(#hoodieGrad)"
              stroke="#7F1D1D"
              strokeWidth="3"
            />
            <rect x="-88" y="-18" width="14" height="38" rx="6" fill="#FEF3C7" />
            <circle cx="-98" cy="1" r="20" fill="url(#faceGrad)" stroke="#92400E" strokeWidth="3" />

            {/* Prop 1: Steaming Cutting Chai Glass */}
            {propType === "chai" && (
              <g transform="translate(-116, -28)">
                <polygon
                  points="0,0 32,0 27,44 5,44"
                  fill="#FDE68A"
                  fillOpacity="0.88"
                  stroke="#FFFFFF"
                  strokeWidth="2.5"
                />
                <polygon points="3,12 29,12 26,42 6,42" fill="#B45309" />
                {/* 3 Continuous Rising Animated Steam Wisps! */}
                {[0, 1, 2].map((sIdx) => {
                  const p = ((timeSec * 0.85 + sIdx * 0.33) % 1);
                  const steamY = -6 - p * 44;
                  const steamX = 8 + sIdx * 8 + Math.sin(timeSec * 5 + sIdx * 2) * 5;
                  return (
                    <path
                      key={sIdx}
                      d={`M ${steamX} ${steamY + 12} Q ${steamX - 5} ${steamY + 6} ${steamX + 2} ${steamY}`}
                      stroke="#FFFFFF"
                      strokeWidth="3"
                      strokeLinecap="round"
                      fill="none"
                      opacity={(1 - p) * 0.85}
                    />
                  );
                })}
              </g>
            )}

            {/* Prop 2: Golden Dumbbell Bicep Curl */}
            {propType === "dumbbell" && (
              <g transform="translate(-102, 0)">
                <rect x="-36" y="-5" width="72" height="10" rx="4" fill="#E2E8F0" stroke="#475569" strokeWidth="2" />
                <rect x="-46" y="-24" width="16" height="48" rx="6" fill="#FBBF24" stroke="#92400E" strokeWidth="2.5" />
                <rect x="30" y="-24" width="16" height="48" rx="6" fill="#FBBF24" stroke="#92400E" strokeWidth="2.5" />
              </g>
            )}

            {/* Prop 3: Tossing & Spinning Gold Rupee Coin */}
            {propType === "coin" && (
              <g transform={`translate(-104, ${-32 + coinBounceY}) scale(${coinScaleX}, 1)`}>
                <circle cx="0" cy="0" r="22" fill="#FBBF24" stroke="#FEF08A" strokeWidth="3.5" />
                <text x="0" y="8" textAnchor="middle" fontSize="24" fontWeight="900" fill="#78350F">
                  ₹
                </text>
              </g>
            )}

            {/* Prop 4: Royal Star / Thumbs-up Badge */}
            {propType === "crown" && (
              <g transform={`translate(-105, -24) scale(${1 + Math.sin(timeSec * 5) * 0.08})`}>
                <circle cx="0" cy="0" r="22" fill="#F59E0B" stroke="#FEF08A" strokeWidth="3" />
                <text x="0" y="8" textAnchor="middle" fontSize="22">
                  🔥
                </text>
              </g>
            )}
          </g>

          {/* 5. ARTICULATED LION HEAD, MANE, BLINKING EYES, SUNGLASSES & LIP-SYNC MOUTH */}
          <g transform={`translate(230, 185) rotate(${headTiltDeg}) translate(-230, -185)`}>
            {/* Scalloped Layered Lion Mane */}
            <g>
              {Array.from({ length: 14 }).map((_, idx) => {
                const angle = (idx / 14) * Math.PI * 2;
                const cx = 230 + Math.cos(angle) * 96;
                const cy = 180 + Math.sin(angle) * 94;
                return (
                  <circle
                    key={idx}
                    cx={cx}
                    cy={cy}
                    r="36"
                    fill="url(#maneGrad)"
                    stroke="#451A03"
                    strokeWidth="2.5"
                  />
                );
              })}
              <circle cx="230" cy="182" r="98" fill="url(#maneGrad)" />
            </g>

            {/* Optional Royal Tilted Crown when propType === "crown" */}
            {propType === "crown" && (
              <g transform={`translate(230, 62) rotate(${6 + Math.sin(timeSec * 3) * 2.5})`}>
                <polygon
                  points="-42,22 -34,-16 -12,6 0,-24 12,6 34,-16 42,22"
                  fill="#FBBF24"
                  stroke="#FEF08A"
                  strokeWidth="3"
                />
                <circle cx="0" cy="-24" r="5" fill="#EF4444" />
                <circle cx="-34" cy="-16" r="4.5" fill="#10B981" />
                <circle cx="34" cy="-16" r="4.5" fill="#3B82F6" />
              </g>
            )}

            {/* Twitching Cartoon Lion Ears */}
            <g transform={`translate(158, 110) rotate(${-earTwitchDeg})`}>
              <circle cx="0" cy="0" r="24" fill="#D97706" stroke="#78350F" strokeWidth="3.5" />
              <circle cx="0" cy="0" r="13" fill="#FDE68A" />
            </g>
            <g transform={`translate(302, 110) rotate(${earTwitchDeg})`}>
              <circle cx="0" cy="0" r="24" fill="#D97706" stroke="#78350F" strokeWidth="3.5" />
              <circle cx="0" cy="0" r="13" fill="#FDE68A" />
            </g>

            {/* Main Golden Lion Face */}
            <ellipse
              cx="230"
              cy="185"
              rx="74"
              ry="70"
              fill="url(#faceGrad)"
              stroke="#92400E"
              strokeWidth="3.5"
            />

            {/* Forehead & Cheek Highlights */}
            <ellipse cx="182" cy="198" rx="14" ry="8" fill="#FB923C" opacity="0.45" />
            <ellipse cx="278" cy="198" rx="14" ry="8" fill="#FB923C" opacity="0.45" />

            {/* BLINKING CARTOON EYES + GLANCING PUPILS */}
            {[197, 263].map((eyeX, idx) => (
              <g
                key={idx}
                transform={`translate(${eyeX}, 168) scale(1, ${Math.max(0.08, eyeOpenRatio)})`}
              >
                <ellipse
                  cx="0"
                  cy="0"
                  rx="17"
                  ry="18"
                  fill="#FFFFFF"
                  stroke="#451A03"
                  strokeWidth="3"
                />
                <circle cx={pupilOffsetX} cy={pupilOffsetY} r="9.5" fill="#78350F" />
                <circle cx={pupilOffsetX} cy={pupilOffsetY} r="5.5" fill="#0F172A" />
                <circle cx={pupilOffsetX - 3} cy={pupilOffsetY - 3.5} r="3" fill="#FFFFFF" />
              </g>
            ))}

            {/* COOL TRANSLUCENT AVIATOR SUNGLASSES (eyes & blinks clearly visible + animated lens shine!) */}
            <g>
              {/* Gold bridge & temples */}
              <line x1="158" y1="164" x2="172" y2="164" stroke="#FBBF24" strokeWidth="3.5" />
              <path d="M 222 162 Q 230 156 238 162" stroke="#FBBF24" strokeWidth="4" fill="none" />
              <line x1="288" y1="164" x2="302" y2="164" stroke="#FBBF24" strokeWidth="3.5" />
              {/* Left & Right Aviator Lenses */}
              <rect
                x="172"
                y="154"
                width="50"
                height="34"
                rx="11"
                fill="url(#shadeLens)"
                stroke="#FBBF24"
                strokeWidth="3.2"
              />
              <rect
                x="238"
                y="154"
                width="50"
                height="34"
                rx="11"
                fill="url(#shadeLens)"
                stroke="#FBBF24"
                strokeWidth="3.2"
              />
              {/* Animated White Glint sweeping across lenses */}
              <g clipPath="url(#leftLensClip)">
                <rect
                  x={172 + glintOffset}
                  y="148"
                  width="12"
                  height="48"
                  transform={`rotate(24, ${172 + glintOffset}, 168)`}
                  fill="rgba(255,255,255,0.38)"
                />
              </g>
              <g clipPath="url(#rightLensClip)">
                <rect
                  x={238 + glintOffset}
                  y="148"
                  width="12"
                  height="48"
                  transform={`rotate(24, ${238 + glintOffset}, 168)`}
                  fill="rgba(255,255,255,0.38)"
                />
              </g>
            </g>

            {/* EXPRESSIVE ANIMATED EYEBROWS */}
            <path
              d={`M 174 ${144 + browLiftY} Q 197 ${134 + browLiftY} 218 ${143 + browLiftY}`}
              stroke="#451A03"
              strokeWidth="6.5"
              strokeLinecap="round"
              fill="none"
            />
            <path
              d={`M 242 ${143 + browLiftY} Q 263 ${134 + browLiftY} 286 ${144 + browLiftY}`}
              stroke="#451A03"
              strokeWidth="6.5"
              strokeLinecap="round"
              fill="none"
            />

            {/* LOWER JAW, MUZZLE, NOSE, WHISKERS & SYLLABLE LIP-SYNC MOUTH */}
            <g transform={`translate(230, ${212 + jawDropPx * 0.35})`}>
              {/* Chin / Lower Jaw Pad */}
              <ellipse
                cx="0"
                cy={16 + jawDropPx * 0.65}
                rx="34"
                ry={20 + jawDropPx * 0.35}
                fill="#FDE68A"
                stroke="#92400E"
                strokeWidth="2.5"
              />

              {/* Speaking Mouth Viseme */}
              <g transform="translate(0, 10)">{renderMouthViseme()}</g>

              {/* Cute Puffy Cream Muzzle Pads + Lion Nose */}
              <circle cx="-18" cy="-4" r="18" fill="#FEF3C7" />
              <circle cx="18" cy="-4" r="18" fill="#FEF3C7" />
              <polygon
                points="-14,-16 14,-16 0,-1"
                fill="#451A03"
                stroke="#270E02"
                strokeWidth="2"
              />

              {/* Animated Twitching Whiskers */}
              <g transform={`rotate(${mouthOpen * 5})`}>
                <line x1="-28" y1="-6" x2="-66" y2="-14" stroke="#451A03" strokeWidth="2.6" strokeLinecap="round" />
                <line x1="-28" y1="1" x2="-68" y2="3" stroke="#451A03" strokeWidth="2.6" strokeLinecap="round" />
              </g>
              <g transform={`rotate(${-mouthOpen * 5})`}>
                <line x1="28" y1="-6" x2="66" y2="-14" stroke="#451A03" strokeWidth="2.6" strokeLinecap="round" />
                <line x1="28" y1="1" x2="68" y2="3" stroke="#451A03" strokeWidth="2.6" strokeLinecap="round" />
              </g>
            </g>
          </g>
        </g>
      </svg>
    );
  };

  // Render the Synchronized 3-Step Visual Explainer Board
  const renderExplainerBoard = () => {
    return (
      <div
        style={{
          width: isVertical ? 940 : 940,
          borderRadius: 34,
          background:
            "linear-gradient(165deg, rgba(15, 23, 42, 0.95) 0%, rgba(30, 27, 75, 0.92) 100%)",
          border: `3.5px solid ${brandKit.primary_color || "#6366F1"}99`,
          boxShadow: "0 24px 70px rgba(0, 0, 0, 0.55)",
          padding: isVertical ? "22px 28px 26px" : "24px 30px 28px",
          position: "relative",
          overflow: "hidden",
          transform: `scale(${0.92 + stageSpring * 0.08})`,
          opacity: stageSpring,
        }}
      >
        {/* Swaying Indian Street / Classroom Bunting Pennants across top of board */}
        <svg
          width="100%"
          height="22"
          viewBox="0 0 900 24"
          style={{ position: "absolute", top: 0, left: 0 }}
        >
          {Array.from({ length: 18 }).map((_, i) => {
            const x = i * 50 + 8;
            const sway = Math.sin(timeSec * 3.5 + i * 0.6) * 3;
            const colors = ["#F59E0B", "#EF4444", "#10B981", "#6366F1"];
            return (
              <polygon
                key={i}
                points={`${x},0 ${x + 34},0 ${x + 17 + sway},19`}
                fill={colors[i % colors.length]}
                opacity="0.88"
              />
            );
          })}
        </svg>

        {/* Board Header Bar */}
        <div
          style={{
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            marginTop: 8,
            marginBottom: 16,
          }}
        >
          <div
            style={{
              display: "flex",
              alignItems: "center",
              gap: 12,
              padding: "7px 18px",
              borderRadius: 999,
              backgroundColor: "rgba(245, 158, 11, 0.18)",
              border: "1.5px solid rgba(251, 191, 36, 0.55)",
              color: "#FDE68A",
              fontSize: 22,
              fontWeight: 800,
            }}
          >
            <span>{boardTitle}</span>
          </div>

          <div
            style={{
              fontSize: 19,
              fontWeight: 800,
              color: "#93C5FD",
              padding: "6px 16px",
              borderRadius: 999,
              backgroundColor: "rgba(59, 130, 246, 0.16)",
              border: "1px solid rgba(96, 165, 250, 0.4)",
            }}
          >
            LIVE POINT {activeStepIdx + 1} / {steps.length}
          </div>
        </div>

        {/* 3 Animated Explainer Cards */}
        <div style={{ display: "flex", flexDirection: "column", gap: 14 }}>
          {steps.map((st, idx) => {
            const triggerFrame = Math.floor((idx / steps.length) * (safeDurationMs / 1000) * fps * 0.65);
            const cardSpring = spring({
              frame: Math.max(0, frame - triggerFrame),
              fps,
              config: { damping: 13, stiffness: 155 },
            });
            const isActive = idx === activeStepIdx;
            const isCompleted = idx < activeStepIdx;
            const accent = st.accent_hex || (idx === 0 ? "#F59E0B" : idx === 1 ? "#10B981" : "#6366F1");

            // Active step progress bar fill (0 -> 100%)
            const stepFill = isCompleted
              ? 100
              : isActive
              ? Math.min(100, Math.round(stepLocalProgress * 115))
              : 12;

            return (
              <div
                key={idx}
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: 18,
                  padding: isVertical ? "14px 20px" : "16px 22px",
                  borderRadius: 22,
                  backgroundColor: isActive
                    ? "rgba(30, 41, 59, 0.96)"
                    : "rgba(15, 23, 42, 0.72)",
                  border: isActive
                    ? `3px solid ${accent}`
                    : "2px solid rgba(148, 163, 184, 0.22)",
                  boxShadow: isActive ? `0 12px 34px ${accent}38` : "none",
                  transform: `translateX(${(1 - cardSpring) * 45}px) scale(${
                    isActive ? 1.02 + Math.sin(timeSec * 5) * 0.008 : 0.985
                  })`,
                  opacity: Math.max(0.35, cardSpring),
                }}
              >
                {/* Animated Bouncing Icon Orb */}
                <div
                  style={{
                    width: 66,
                    height: 66,
                    borderRadius: 20,
                    backgroundColor: `${accent}26`,
                    border: `2px solid ${accent}`,
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "center",
                    fontSize: 34,
                    flexShrink: 0,
                    transform: isActive
                      ? `rotate(${Math.sin(timeSec * 6) * 8}deg) scale(${
                          1.08 + Math.sin(timeSec * 8) * 0.06
                        })`
                      : "none",
                  }}
                >
                  {st.icon || "⚡"}
                </div>

                {/* Title, Detail & Animated Progress Bar */}
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div
                    style={{
                      display: "flex",
                      alignItems: "center",
                      gap: 10,
                      marginBottom: 4,
                    }}
                  >
                    <span
                      style={{
                        fontSize: 16,
                        fontWeight: 900,
                        padding: "2px 10px",
                        borderRadius: 999,
                        backgroundColor: accent,
                        color: "#090D16",
                        letterSpacing: "0.04em",
                      }}
                    >
                      {st.badge || `STEP 0${idx + 1}`}
                    </span>
                    <span
                      style={{
                        fontSize: isVertical ? 26 : 25,
                        fontWeight: 900,
                        color: "#FFFFFF",
                        whiteSpace: "nowrap",
                        overflow: "hidden",
                        textOverflow: "ellipsis",
                      }}
                    >
                      {st.title}
                    </span>
                  </div>

                  <div
                    style={{
                      fontSize: isVertical ? 21 : 20,
                      fontWeight: 600,
                      color: isActive ? "#FDE68A" : "#CBD5E1",
                      lineHeight: 1.28,
                      marginBottom: 8,
                    }}
                  >
                    {st.detail}
                  </div>

                  {/* Live Animated Meter Bar */}
                  <div
                    style={{
                      width: "100%",
                      height: 7,
                      borderRadius: 999,
                      backgroundColor: "rgba(255,255,255,0.1)",
                      overflow: "hidden",
                    }}
                  >
                    <div
                      style={{
                        width: `${stepFill}%`,
                        height: "100%",
                        borderRadius: 999,
                        backgroundColor: accent,
                      }}
                    />
                  </div>
                </div>

                {/* Right Status Indicator */}
                <div
                  style={{
                    fontSize: 28,
                    fontWeight: 900,
                    color: isCompleted ? "#10B981" : isActive ? "#FBBF24" : "#475569",
                  }}
                >
                  {isCompleted ? "✅" : isActive ? "👈" : "•"}
                </div>
              </div>
            );
          })}
        </div>
      </div>
    );
  };

  if (!isVertical) {
    // 16:9 Horizontal Layout: Sheru Bhai Left + Explainer Board Right
    return (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          paddingTop: 150,
          paddingBottom: 140,
          paddingLeft: 64,
          paddingRight: 64,
        }}
      >
        <div style={{ position: "relative", display: "flex", alignItems: "center" }}>
          {renderSheruRig()}
          <div
            style={{
              position: "absolute",
              top: 24,
              right: -60,
              backgroundColor: "#FEF08A",
              color: "#1E1B4B",
              padding: "12px 22px",
              borderRadius: 24,
              border: "3px solid #F59E0B",
              fontSize: 22,
              fontWeight: 900,
              boxShadow: "0 14px 30px rgba(0,0,0,0.4)",
              transform: `scale(${bubbleSpring}) translateY(${Math.sin(timeSec * 4) * 4}px)`,
            }}
          >
            {speechBubble}
          </div>
        </div>
        {renderExplainerBoard()}
      </div>
    );
  }

  // 9:16 Vertical Reels Layout (1080x1920): Explainer Board on Top + Big Talking Sheru Bhai Stage Below
  return (
    <div
      style={{
        width: "100%",
        height: "100%",
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
        justifyContent: "flex-start",
        paddingTop: 235,
        paddingLeft: 56,
        paddingRight: 56,
        position: "relative",
      }}
    >
      {/* Floating Ambient Cartoon Sparkles */}
      {[0, 1, 2, 3, 4].map((i) => {
        const x = 90 + i * 215 + Math.sin(timeSec * 2 + i) * 24;
        const y = 830 + ((i * 95) % 420) + Math.cos(timeSec * 2.5 + i) * 18;
        return (
          <div
            key={i}
            style={{
              position: "absolute",
              left: x,
              top: y,
              fontSize: 24,
              opacity: 0.35 + 0.35 * Math.sin(timeSec * 4 + i),
              pointerEvents: "none",
            }}
          >
            ✨
          </div>
        );
      })}

      {/* Upper Stage: Interactive 3-Step Explainer Board */}
      {renderExplainerBoard()}

      {/* Lower Stage: Articulated Talking 2D Sheru Bhai + Comic Speech Bubble */}
      <div
        style={{
          width: "100%",
          display: "flex",
          alignItems: "center",
          justifyContent: "flex-start",
          marginTop: 6,
          position: "relative",
        }}
      >
        <div style={{ marginLeft: -10 }}>{renderSheruRig()}</div>

        {/* Comic Speech Bubble & Live Soundwave Card on Right */}
        <div
          style={{
            flex: 1,
            display: "flex",
            flexDirection: "column",
            gap: 18,
            marginLeft: 6,
            marginBottom: 70,
          }}
        >
          {/* Speech Bubble */}
          <div
            style={{
              position: "relative",
              backgroundColor: "#FEF08A",
              color: "#1E1B4B",
              padding: "20px 24px",
              borderRadius: 28,
              border: "4px solid #F59E0B",
              fontSize: 27,
              fontWeight: 900,
              lineHeight: 1.28,
              boxShadow: "0 18px 40px rgba(0,0,0,0.45)",
              transform: `scale(${bubbleSpring}) translateY(${
                Math.sin(timeSec * 3.8) * 5
              }px)`,
            }}
          >
            {speechBubble}
            {/* Speech pointer triangle aimed at Sheru Bhai's mouth */}
            <div
              style={{
                position: "absolute",
                left: -18,
                top: "44%",
                width: 0,
                height: 0,
                borderTop: "14px solid transparent",
                borderBottom: "14px solid transparent",
                borderRight: "18px solid #F59E0B",
              }}
            />
          </div>

          {/* Live Voice Equalizer + Active Concept Highlight Pill */}
          <div
            style={{
              padding: "16px 22px",
              borderRadius: 24,
              backgroundColor: "rgba(15, 23, 42, 0.88)",
              border: "2px solid rgba(251, 191, 36, 0.45)",
              display: "flex",
              alignItems: "center",
              gap: 14,
            }}
          >
            <span style={{ fontSize: 30 }}>🎙️</span>
            <div style={{ flex: 1 }}>
              <div
                style={{
                  fontSize: 17,
                  fontWeight: 800,
                  color: "#FBBF24",
                  marginBottom: 6,
                  letterSpacing: "0.04em",
                }}
              >
                {isSpeaking ? "शेरू भाई बोल रहे हैं • LIVE" : "शेरू भाई की टिप ✨"}
              </div>
              {/* Animated 12-Bar Cartoon Voice Equalizer */}
              <div
                style={{
                  display: "flex",
                  alignItems: "flex-end",
                  gap: 6,
                  height: 28,
                }}
              >
                {Array.from({ length: 12 }).map((_, bIdx) => {
                  const barH = isSpeaking
                    ? 6 +
                      Math.abs(
                        Math.sin(timeSec * 14 + bIdx * 0.7) * 22 * Math.max(0.35, mouthOpen)
                      )
                    : 5 + Math.abs(Math.sin(timeSec * 3 + bIdx)) * 4;
                  return (
                    <div
                      key={bIdx}
                      style={{
                        width: 8,
                        height: barH,
                        borderRadius: 99,
                        backgroundColor: bIdx % 2 === 0 ? "#F59E0B" : "#10B981",
                      }}
                    />
                  );
                })}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
