import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const ENGINE_ROOT = path.resolve(__dirname, "..");
const PUBLIC_AUDIO_DIR = path.join(ENGINE_ROOT, "public", "audio");

fs.mkdirSync(PUBLIC_AUDIO_DIR, { recursive: true });

const FALLBACK_SAMPLE_BY_VOICE = {
  "en-US-ChristopherNeural": "solar_01.mp3",
  "en-US-AnaNeural": "sc_03.mp3",
  "en-US-AriaNeural": "sc_01.mp3",
  "en-IN-NeerjaNeural": "sc_02.mp3",
};

function generateWordTimestamps(text, durationMs) {
  const words = String(text || "").trim().split(/\s+/).filter(Boolean);
  if (words.length === 0) return [];
  const activeDuration = Math.max(900, durationMs - 320);
  const totalChars = words.reduce((acc, w) => acc + w.length + 1, 0);
  let cursor = 110;
  return words.map((word) => {
    const share = (word.length + 1) / totalChars;
    const wordDur = Math.max(160, Math.round(share * activeDuration));
    const item = { word, start_ms: cursor, end_ms: cursor + wordDur };
    cursor += wordDur;
    return item;
  });
}

function buildWordsFromElevenLabsAlignment(alignment, fallbackText, fallbackDurationMs) {
  const chars = alignment?.characters;
  const starts = alignment?.character_start_times_seconds;
  const ends = alignment?.character_end_times_seconds;
  if (
    !Array.isArray(chars) ||
    !Array.isArray(starts) ||
    !Array.isArray(ends) ||
    chars.length === 0
  ) {
    return {
      words: generateWordTimestamps(fallbackText, fallbackDurationMs),
      durationMs: fallbackDurationMs,
    };
  }

  const words = [];
  let curWord = "";
  let wordStartSec = null;
  let wordEndSec = 0;

  for (let i = 0; i < chars.length; i++) {
    const ch = String(chars[i] ?? "");
    const st = Number(starts[i] ?? 0);
    const en = Number(ends[i] ?? st + 0.05);

    if (/\s/.test(ch)) {
      if (curWord) {
        words.push({
          word: curWord,
          start_ms: Math.max(0, Math.round((wordStartSec ?? 0) * 1000)),
          end_ms: Math.max(80, Math.round(wordEndSec * 1000)),
        });
        curWord = "";
        wordStartSec = null;
      }
    } else {
      if (wordStartSec === null) wordStartSec = st;
      curWord += ch;
      wordEndSec = Math.max(wordEndSec, en);
    }
  }
  if (curWord) {
    words.push({
      word: curWord,
      start_ms: Math.max(0, Math.round((wordStartSec ?? 0) * 1000)),
      end_ms: Math.max(80, Math.round(wordEndSec * 1000)),
    });
  }

  const lastEndMs = words.length > 0 ? words[words.length - 1].end_ms : fallbackDurationMs;
  const totalDurationMs = Math.max(2600, lastEndMs + 420);
  return {
    words: words.length > 0 ? words : generateWordTimestamps(fallbackText, totalDurationMs),
    durationMs: totalDurationMs,
  };
}

function withTimeout(promise, ms, label) {
  let timer;
  const timeoutPromise = new Promise((_, reject) => {
    timer = setTimeout(() => reject(new Error(`${label} timed out after ${ms}ms`)), ms);
  });
  return Promise.race([promise, timeoutPromise]).finally(() => clearTimeout(timer));
}

async function tryElevenLabsSynthesis({
  elevenlabsApiKey,
  voiceId,
  narrationText,
  voiceSpeed,
  mp3FullPath,
}) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 18000);
  try {
    const hasHindiScript = /[\u0900-\u097F]/.test(narrationText);
    const speed = Math.min(1.2, Math.max(0.7, Number(voiceSpeed) || 1.0));
    const url = `https://api.elevenlabs.io/v1/text-to-speech/${encodeURIComponent(
      voiceId
    )}/with-timestamps?output_format=mp3_44100_128`;

    const reqPayload = hasHindiScript
      ? {
          text: narrationText,
          model_id: "eleven_multilingual_v2",
          voice_settings: {
            stability: 0.42,
            similarity_boost: 0.82,
            style: 0.45,
            use_speaker_boost: true,
            speed,
          },
        }
      : {
          text: narrationText,
          model_id: "eleven_flash_v2_5",
          voice_settings: {
            stability: 0.52,
            similarity_boost: 0.78,
            speed,
          },
        };

    const res = await fetch(url, {
      method: "POST",
      headers: {
        "xi-api-key": elevenlabsApiKey,
        "Content-Type": "application/json",
      },
      body: JSON.stringify(reqPayload),
      signal: controller.signal,
    });

    if (!res.ok) {
      const errTxt = await res.text().catch(() => "");
      throw new Error(`ElevenLabs HTTP ${res.status}: ${errTxt.slice(0, 140)}`);
    }

    const json = await res.json();
    if (!json?.audio_base64) {
      throw new Error("ElevenLabs response missing audio_base64");
    }

    const audioBytes = Buffer.from(json.audio_base64, "base64");
    if (audioBytes.length < 500) {
      throw new Error("ElevenLabs returned empty audio buffer");
    }

    const fd = fs.openSync(mp3FullPath, "w");
    try {
      fs.writeSync(fd, audioBytes);
      fs.fsyncSync(fd);
    } finally {
      fs.closeSync(fd);
    }
    // 128kbps = 16,000 bytes/sec fallback estimate if alignment is absent
    const estimatedMs = Math.max(2600, Math.round((audioBytes.length / 16000) * 1000));
    const aligned = buildWordsFromElevenLabsAlignment(
      json.alignment || json.normalized_alignment,
      narrationText,
      estimatedMs
    );
    return {
      durationMs: aligned.durationMs,
      wordTimestamps: aligned.words,
      provider: "elevenlabs",
    };
  } finally {
    clearTimeout(timer);
  }
}

async function synthesizeOneScene({
  renderId,
  index,
  scene,
  voiceEngine,
  voiceId,
  edgeVoiceId,
  elevenlabsApiKey,
  voiceSpeed,
}) {
  const cleanId = String(renderId || "job").replace(/^rnd_/, "");
  const mp3FileName = `rnd_${cleanId}_${String(index + 1).padStart(2, "0")}.mp3`;
  const mp3FullPath = path.join(PUBLIC_AUDIO_DIR, mp3FileName);
  if (fs.existsSync(mp3FullPath)) {
    fs.unlinkSync(mp3FullPath);
  }

  // 1. Primary: ElevenLabs Pro Neural TTS if selected & API key present
  if (voiceEngine === "elevenlabs" && elevenlabsApiKey && voiceId) {
    try {
      const el = await tryElevenLabsSynthesis({
        elevenlabsApiKey,
        voiceId,
        narrationText: scene.narration_text,
        voiceSpeed,
        mp3FullPath,
      });
      return {
        ...scene,
        voiceover_url: `audio/${mp3FileName}`,
        duration_ms: el.durationMs,
        word_timestamps: el.wordTimestamps,
        tts_provider_used: "elevenlabs",
        used_fallback_audio: false,
      };
    } catch (elErr) {
      console.warn(
        `[ElevenLabs -> Edge Neural Fallback] Scene ${index + 1}: ${elErr?.message || elErr}`
      );
    }
  }

  // 2. Secondary / Free Default: Microsoft Edge Neural TTS (auto-select Hindi voice for Devanagari text!)
  const hasHindiText = /[\u0900-\u097F]/.test(String(scene.narration_text || ""));
  const effectiveEdgeVoice =
    hasHindiText && !String(edgeVoiceId || "").startsWith("hi-")
      ? "hi-IN-MadhurNeural"
      : edgeVoiceId;

  try {
    const { MsEdgeTTS, OUTPUT_FORMAT } = await import("msedge-tts");
    const tts = new MsEdgeTTS();
    await withTimeout(
      tts.setMetadata(effectiveEdgeVoice, OUTPUT_FORMAT.AUDIO_24KHZ_48KBITRATE_MONO_MP3),
      6000,
      "MsEdgeTTS.setMetadata"
    );

    const tempSubdir = path.join(PUBLIC_AUDIO_DIR, `tmp_${renderId}_${index}`);
    fs.mkdirSync(tempSubdir, { recursive: true });
    try {
      const ratePct = Math.round(((Number(voiceSpeed) || 1) - 1) * 100);
      const rateStr = ratePct >= 0 ? `+${ratePct}%` : `${ratePct}%`;
      const { audioFilePath } = await withTimeout(
        tts.toFile(tempSubdir, scene.narration_text, { rate: rateStr }),
        10000,
        "MsEdgeTTS.toFile"
      );
      if (audioFilePath && fs.existsSync(audioFilePath)) {
        fs.copyFileSync(audioFilePath, mp3FullPath);
      }
    } finally {
      try {
        tts.close?.();
      } catch {
        // ignore close error
      }
      fs.rmSync(tempSubdir, { recursive: true, force: true });
    }

    if (fs.existsSync(mp3FullPath)) {
      const stat = fs.statSync(mp3FullPath);
      if (stat.size > 500) {
        const audioMs = Math.max(2800, Math.round((stat.size / 6000) * 1000));
        const finalDurationMs = audioMs + 400;
        return {
          ...scene,
          voiceover_url: `audio/${mp3FileName}`,
          duration_ms: finalDurationMs,
          word_timestamps: generateWordTimestamps(scene.narration_text, audioMs),
          tts_provider_used: "edge_tts",
          used_fallback_audio: false,
        };
      }
    }
  } catch (err) {
    console.warn(`[TTS Fallback] Scene ${index + 1}: ${err?.message || err}`);
  }

  // 3. Offline / rate-limit resilient fallback using local pre-synthesized neural sample
  const fallbackFile = FALLBACK_SAMPLE_BY_VOICE[edgeVoiceId] || "solar_01.mp3";
  const fallbackSrc = path.join(PUBLIC_AUDIO_DIR, fallbackFile);
  const keepDurationMs = Math.max(3000, Number(scene.duration_ms) || 5000);

  if (fs.existsSync(fallbackSrc)) {
    fs.copyFileSync(fallbackSrc, mp3FullPath);
    return {
      ...scene,
      voiceover_url: `audio/${mp3FileName}`,
      duration_ms: keepDurationMs,
      word_timestamps: generateWordTimestamps(scene.narration_text, keepDurationMs),
      tts_provider_used: "cached_neural",
      used_fallback_audio: true,
    };
  }

  return {
    ...scene,
    voiceover_url: undefined,
    duration_ms: keepDurationMs,
    word_timestamps: generateWordTimestamps(scene.narration_text, keepDurationMs),
    tts_provider_used: "silent_fallback",
    used_fallback_audio: true,
  };
}

async function main() {
  const args = process.argv.slice(2);
  const inArg = args.find((a) => a.startsWith("--input="));
  const outArg = args.find((a) => a.startsWith("--output="));
  if (!inArg || !outArg) {
    throw new Error("Usage: node synthesize-scenes.mjs --input=<in.json> --output=<out.json>");
  }

  const inputPath = inArg.slice("--input=".length);
  const outputPath = outArg.slice("--output=".length);
  const payload = JSON.parse(fs.readFileSync(inputPath, "utf8"));
  const {
    renderId,
    voiceEngine,
    voiceId,
    edgeVoiceId,
    elevenlabsApiKey,
    voiceSpeed,
    scenes,
  } = payload;

  const enriched = [];
  for (let i = 0; i < scenes.length; i++) {
    const result = await synthesizeOneScene({
      renderId,
      index: i,
      scene: scenes[i],
      voiceEngine: voiceEngine || "edge_tts",
      voiceId: voiceId || edgeVoiceId || "en-US-ChristopherNeural",
      edgeVoiceId: edgeVoiceId || "en-US-ChristopherNeural",
      elevenlabsApiKey: elevenlabsApiKey || "",
      voiceSpeed: voiceSpeed || 1.0,
    });
    enriched.push(result);
    process.stdout.write(
      `TTS_PROGRESS:${JSON.stringify({
        sceneIndex: i + 1,
        totalScenes: scenes.length,
        durationMs: result.duration_ms,
        provider: result.tts_provider_used || "edge_tts",
        usedFallback: Boolean(result.used_fallback_audio),
      })}\n`
    );
  }

  fs.writeFileSync(outputPath, JSON.stringify({ scenes: enriched }, null, 2), "utf8");
  process.exit(0);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
