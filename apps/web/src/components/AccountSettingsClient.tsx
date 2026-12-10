"use client";

import React, { useRef, useState } from "react";
import { useRouter } from "next/navigation";
import type {
  DefaultExportPreset,
  MemberAccountSettingsBundle,
  WebhookEventType,
} from "@/lib/account-settings";

interface AccountSettingsClientProps {
  initialSettings: MemberAccountSettingsBundle;
}

const TIMEZONE_OPTIONS = [
  { value: "Asia/Kolkata", label: "Asia/Kolkata (IST UTC+05:30)" },
  { value: "UTC", label: "UTC (Coordinated Universal Time)" },
  { value: "America/New_York", label: "America/New_York (EST/EDT)" },
  { value: "America/Los_Angeles", label: "America/Los_Angeles (PST/PDT)" },
  { value: "Europe/London", label: "Europe/London (GMT/BST)" },
  { value: "Asia/Singapore", label: "Asia/Singapore (SGT UTC+08:00)" },
];

const NICHE_OPTIONS = [
  "STEM & Science",
  "Kids Early Learning",
  "Finance & Markets",
  "History & Culture",
  "Tech & Software",
];

const WEBHOOK_EVENT_OPTIONS: WebhookEventType[] = [
  "render.success",
  "render.failed",
  "instagram.publish.success",
  "instagram.publish.failed",
];

function evaluateClientPasswordRules(pw: string) {
  const rules = {
    minLength: pw.length >= 12,
    hasUppercase: /[A-Z]/.test(pw),
    hasNumber: /[0-9]/.test(pw),
    hasSymbol: /[^A-Za-z0-9]/.test(pw),
  };
  const score = Object.values(rules).filter(Boolean).length;
  return { rules, score };
}

function formatShortDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toISOString().replace("T", " ").slice(0, 16) + " UTC";
}

export default function AccountSettingsClient({
  initialSettings,
}: AccountSettingsClientProps) {
  const router = useRouter();
  const avatarInputRef = useRef<HTMLInputElement | null>(null);

  const [bundle, setBundle] = useState<MemberAccountSettingsBundle>(initialSettings);

  // Profile form state
  const [fullName, setFullName] = useState(initialSettings.profile.fullName);
  const [workspaceSlug, setWorkspaceSlug] = useState(initialSettings.profile.workspaceSlug);
  const [timezone, setTimezone] = useState(initialSettings.profile.timezone);
  const [niche, setNiche] = useState(initialSettings.profile.niche);
  const [defaultExportPreset, setDefaultExportPreset] = useState<DefaultExportPreset>(
    initialSettings.profile.defaultExportPreset
  );
  const [avatarDataUrl, setAvatarDataUrl] = useState<string | null>(
    initialSettings.profile.avatarDataUrl
  );

  // Webhooks & Notification state
  const [emailRenderComplete, setEmailRenderComplete] = useState(
    initialSettings.webhooks.emailRenderComplete
  );
  const [emailIgPublished, setEmailIgPublished] = useState(
    initialSettings.webhooks.emailIgPublished
  );
  const [emailDailyDigest, setEmailDailyDigest] = useState(
    initialSettings.webhooks.emailDailyDigest
  );
  const [emailLowCredits, setEmailLowCredits] = useState(
    initialSettings.webhooks.emailLowCredits
  );
  const [discordWebhookUrl, setDiscordWebhookUrl] = useState(
    initialSettings.webhooks.discordWebhookUrl
  );
  const [slackWebhookUrl, setSlackWebhookUrl] = useState(
    initialSettings.webhooks.slackWebhookUrl
  );
  const [subscribedEvents, setSubscribedEvents] = useState<WebhookEventType[]>(
    initialSettings.webhooks.subscribedEvents
  );

  // Security & 2FA state
  const [showTotpSetup, setShowTotpSetup] = useState(false);
  const [totpSetupData, setTotpSetupData] = useState<{
    secretBase32: string;
    otpauthUri: string;
    currentDevCode: string;
  } | null>(null);
  const [totpCodeInput, setTotpCodeInput] = useState("");
  const [busyTotp, setBusyTotp] = useState(false);

  // Password rotation state
  const [showPasswordForm, setShowPasswordForm] = useState(false);
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [busyPassword, setBusyPassword] = useState(false);

  // Sessions state
  const [busySessionId, setBusySessionId] = useState<string | null>(null);

  // API Key & BYOK state
  const [revealApiKey, setRevealApiKey] = useState(false);
  const [copiedSlug, setCopiedSlug] = useState(false);
  const [copiedApiKey, setCopiedApiKey] = useState(false);
  const [showApiDocs, setShowApiDocs] = useState(false);
  const [showByokDrawer, setShowByokDrawer] = useState(false);
  const [byokGeminiInput, setByokGeminiInput] = useState("");
  const [byokElevenInput, setByokElevenInput] = useState("");
  const [busyRegenerateKey, setBusyRegenerateKey] = useState(false);

  // Webhook ping state
  const [pingingChannel, setPingingChannel] = useState<"discord" | "slack" | null>(null);
  const [lastSignaturePreview, setLastSignaturePreview] = useState<string | null>(null);

  // Save & Delete state
  const [savingSettings, setSavingSettings] = useState(false);
  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
  const [deleteConfirmText, setDeleteConfirmText] = useState("");
  const [deletingWorkspace, setDeletingWorkspace] = useState(false);

  const [banner, setBanner] = useState<{
    tone: "success" | "error" | "info";
    message: string;
  } | null>(null);

  const pwEval = evaluateClientPasswordRules(newPassword);

  const initials = (fullName || "A")
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() || "")
    .join("");

  const jumpToSection = (id: string) => {
    document.getElementById(id)?.scrollIntoView({ behavior: "smooth", block: "start" });
  };

  const handleSaveSettings = async (customOverrides?: Record<string, unknown>) => {
    setSavingSettings(true);
    setBanner(null);
    try {
      const payload: Record<string, unknown> = {
        fullName,
        workspaceSlug,
        timezone,
        niche,
        defaultExportPreset,
        avatarDataUrl,
        emailRenderComplete,
        emailIgPublished,
        emailDailyDigest,
        emailLowCredits,
        discordWebhookUrl,
        slackWebhookUrl,
        subscribedEvents,
        ...customOverrides,
      };

      if (byokGeminiInput.trim()) {
        payload.byokGeminiKey = byokGeminiInput.trim();
      }
      if (byokElevenInput.trim()) {
        payload.byokElevenlabsKey = byokElevenInput.trim();
      }

      const res = await fetch("/api/v1/account/settings", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.error || "Failed to save settings.");
      }

      setBundle(data.settings);
      setWorkspaceSlug(data.settings.profile.workspaceSlug);
      setByokGeminiInput("");
      setByokElevenInput("");
      setBanner({
        tone: "success",
        message: "Account profile, notification triggers, and vault preferences saved.",
      });
      router.refresh();
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "Failed to save settings.",
      });
    } finally {
      setSavingSettings(false);
    }
  };

  const handleClearByok = async (provider: "gemini" | "elevenlabs") => {
    await handleSaveSettings(
      provider === "gemini" ? { byokGeminiKey: null } : { byokElevenlabsKey: null }
    );
  };

  const handleAvatarUpload = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    if (file.size > 256 * 1024) {
      setBanner({
        tone: "error",
        message: "Avatar image must be 256 KB or smaller.",
      });
      return;
    }
    const reader = new FileReader();
    reader.onload = () => {
      if (typeof reader.result === "string") {
        setAvatarDataUrl(reader.result);
      }
    };
    reader.readAsDataURL(file);
  };

  const handleCopySlug = async () => {
    await navigator.clipboard?.writeText(`https://animora.studio/${workspaceSlug}`);
    setCopiedSlug(true);
    setTimeout(() => setCopiedSlug(false), 1800);
  };

  const handleCopyApiKey = async () => {
    await navigator.clipboard?.writeText(bundle.developer.apiKeyPlaintext);
    setCopiedApiKey(true);
    setTimeout(() => setCopiedApiKey(false), 1800);
  };

  const handleStartTotpSetup = async () => {
    setBusyTotp(true);
    setBanner(null);
    try {
      const res = await fetch("/api/v1/account/totp", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ action: "setup" }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Failed to start 2FA setup.");
      setTotpSetupData({
        secretBase32: data.secretBase32,
        otpauthUri: data.otpauthUri,
        currentDevCode: data.currentDevCode,
      });
      setTotpCodeInput("");
      setShowTotpSetup(true);
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "Failed to start 2FA setup.",
      });
    } finally {
      setBusyTotp(false);
    }
  };

  const handleVerifyTotp = async () => {
    setBusyTotp(true);
    setBanner(null);
    try {
      const res = await fetch("/api/v1/account/totp", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ action: "enable", code: totpCodeInput }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Invalid 6-digit TOTP code.");

      setBundle((prev) => ({
        ...prev,
        security: {
          ...prev.security,
          totpEnabled: true,
          totpPairedAt: data.totpPairedAt,
        },
      }));
      setShowTotpSetup(false);
      setTotpSetupData(null);
      setTotpCodeInput("");
      setBanner({
        tone: "success",
        message: "RFC-6238 TOTP Two-Factor Authentication is now ACTIVE & ENFORCED.",
      });
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "Failed to verify TOTP code.",
      });
    } finally {
      setBusyTotp(false);
    }
  };

  const handleDisableTotp = async () => {
    setBusyTotp(true);
    setBanner(null);
    try {
      const res = await fetch("/api/v1/account/totp", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ action: "disable" }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Failed to disable 2FA.");

      setBundle((prev) => ({
        ...prev,
        security: {
          ...prev.security,
          totpEnabled: false,
          totpPairedAt: null,
        },
      }));
      setShowTotpSetup(false);
      setBanner({
        tone: "info",
        message: "TOTP Two-Factor Authentication disabled for this workspace.",
      });
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "Failed to disable 2FA.",
      });
    } finally {
      setBusyTotp(false);
    }
  };

  const handleRotatePassword = async (e: React.FormEvent) => {
    e.preventDefault();
    if (newPassword !== confirmPassword) {
      setBanner({ tone: "error", message: "New password and confirmation do not match." });
      return;
    }
    setBusyPassword(true);
    setBanner(null);
    try {
      const res = await fetch("/api/v1/account/password", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ currentPassword, newPassword }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Failed to rotate password.");

      setBundle((prev) => ({
        ...prev,
        security: {
          ...prev.security,
          passwordUpdatedAt: data.passwordUpdatedAt,
        },
      }));
      setCurrentPassword("");
      setNewPassword("");
      setConfirmPassword("");
      setShowPasswordForm(false);
      setBanner({
        tone: "success",
        message: "Master password rotated with fresh cryptographic salt.",
      });
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "Password rotation failed.",
      });
    } finally {
      setBusyPassword(false);
    }
  };

  const handleSpawnTestSession = async () => {
    setBusySessionId("spawning");
    setBanner(null);
    try {
      const res = await fetch("/api/v1/account/sessions", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          deviceLabel: "iPhone 16 Pro · Safari Mobile 18.2",
          ipAddress: "103.21.144.9",
        }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Failed to register test device.");
      setBundle((prev) => ({
        ...prev,
        security: { ...prev.security, sessions: data.sessions },
      }));
      setBanner({
        tone: "info",
        message: "Secondary mobile session added — click Revoke to test instant perimeter revocation.",
      });
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "Failed to create session.",
      });
    } finally {
      setBusySessionId(null);
    }
  };

  const handleRevokeSession = async (sessionId: string) => {
    setBusySessionId(sessionId);
    setBanner(null);
    try {
      const res = await fetch(`/api/v1/account/sessions/${encodeURIComponent(sessionId)}`, {
        method: "DELETE",
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Failed to revoke session.");
      setBundle((prev) => ({
        ...prev,
        security: { ...prev.security, sessions: data.sessions },
      }));
      setBanner({
        tone: "success",
        message: `Revoked device session ${sessionId}.`,
      });
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "Failed to revoke session.",
      });
    } finally {
      setBusySessionId(null);
    }
  };

  const handleRevokeAllOtherSessions = async () => {
    setBusySessionId("all");
    setBanner(null);
    try {
      const res = await fetch("/api/v1/account/sessions", { method: "DELETE" });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Failed to revoke other sessions.");
      setBundle((prev) => ({
        ...prev,
        security: { ...prev.security, sessions: data.sessions },
      }));
      setBanner({
        tone: "success",
        message: `Revoked ${data.revokedCount} secondary device session${data.revokedCount === 1 ? "" : "s"}. Current session kept active.`,
      });
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "Failed to revoke sessions.",
      });
    } finally {
      setBusySessionId(null);
    }
  };

  const toggleWebhookEvent = (ev: WebhookEventType) => {
    setSubscribedEvents((prev) =>
      prev.includes(ev) ? prev.filter((item) => item !== ev) : [...prev, ev]
    );
  };

  const handleWebhookPing = async (channel: "discord" | "slack") => {
    setPingingChannel(channel);
    setBanner(null);
    const urlToTest =
      channel === "discord"
        ? discordWebhookUrl.trim() || "https://discord.com/api/webhooks/128400/sandbox-reels-deploy"
        : slackWebhookUrl.trim() || "https://hooks.slack.com/services/T0400/B01/sandbox-studio";

    if (channel === "discord" && !discordWebhookUrl.trim()) {
      setDiscordWebhookUrl(urlToTest);
    }
    if (channel === "slack" && !slackWebhookUrl.trim()) {
      setSlackWebhookUrl(urlToTest);
    }

    try {
      const res = await fetch("/api/v1/account/webhooks/test", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ channel, url: urlToTest }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Webhook test ping failed.");

      setLastSignaturePreview(data.signatureHeader);
      setBundle((prev) => ({
        ...prev,
        webhooks: {
          ...prev.webhooks,
          discordWebhookUrl: channel === "discord" ? urlToTest : prev.webhooks.discordWebhookUrl,
          discordLastStatus:
            channel === "discord" ? data.statusLabel : prev.webhooks.discordLastStatus,
          slackWebhookUrl: channel === "slack" ? urlToTest : prev.webhooks.slackWebhookUrl,
          slackLastStatus:
            channel === "slack" ? data.statusLabel : prev.webhooks.slackLastStatus,
        },
      }));
      setBanner({
        tone: "success",
        message: `${channel.toUpperCase()} webhook ping verified (${data.statusLabel}) with HMAC ${data.signatureHeader.slice(0, 22)}...`,
      });
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "Webhook test ping failed.",
      });
    } finally {
      setPingingChannel(null);
    }
  };

  const handleRegenerateApiKey = async () => {
    setBusyRegenerateKey(true);
    setBanner(null);
    try {
      const res = await fetch("/api/v1/account/api-key/regenerate", {
        method: "POST",
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Failed to regenerate API key.");

      setBundle((prev) => ({
        ...prev,
        developer: {
          ...prev.developer,
          apiKeyPlaintext: data.apiKeyPlaintext,
          apiKeyMasked: data.apiKeyMasked,
          apiKeyCreatedAt: data.apiKeyCreatedAt,
        },
      }));
      setRevealApiKey(true);
      setBanner({
        tone: "success",
        message: "Rotated Live Production API Key — previous key immediately invalidated.",
      });
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "API key rotation failed.",
      });
    } finally {
      setBusyRegenerateKey(false);
    }
  };

  const handleDeleteWorkspace = async () => {
    setDeletingWorkspace(true);
    setBanner(null);
    try {
      const res = await fetch("/api/v1/account/workspace", {
        method: "DELETE",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ confirmText: deleteConfirmText }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Workspace deletion failed.");

      router.push("/signup");
      router.refresh();
    } catch (err) {
      setBanner({
        tone: "error",
        message: err instanceof Error ? err.message : "Workspace deletion failed.",
      });
      setDeletingWorkspace(false);
    }
  };

  const otherSessionsCount = bundle.security.sessions.filter((s) => !s.isCurrent).length;

  return (
    <div className="space-y-6 pb-14">
      {/* Top Security Enclave Strip & Save All CTA */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b border-[#27272A]">
        <div className="flex items-center gap-2.5 flex-wrap">
          <span className="px-2.5 py-1 rounded-md bg-[#FF4F28]/15 border border-[#FF4F28]/30 text-[#FF4F28] text-[10px] font-mono font-bold uppercase tracking-widest">
            Creator Engine Vault
          </span>
          <span className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-[#121216] border border-[#27272A] text-[11px] font-mono text-[#10B981]">
            <span className="w-2 h-2 rounded-full bg-[#10B981] animate-pulse" />
            Isolated Partition: <strong className="text-white">{bundle.profile.userId}</strong>
          </span>
        </div>

        <button
          type="button"
          data-testid="save-all-settings-btn"
          onClick={() => handleSaveSettings()}
          disabled={savingSettings}
          className="inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-xl bg-[#FF4F28] hover:bg-[#FF6845] disabled:opacity-60 text-[#09090B] font-display font-bold text-xs uppercase tracking-wider shadow-lg shadow-[#FF4F28]/25 transition-all"
        >
          <span className="material-symbols-outlined text-base">save</span>
          {savingSettings ? "Saving Vault..." : "Save All Changes"}
        </button>
      </div>

      {/* Mobile Quick-Jump Pills (Stitch 12B) */}
      <div className="flex lg:hidden items-center gap-2 overflow-x-auto pb-1">
        {[
          { id: "section-profile", label: "Profile & Identity" },
          { id: "section-security", label: "Security & 2FA" },
          { id: "section-webhooks", label: "Notification Hooks" },
          { id: "section-apikeys", label: "API Keys & Vault" },
        ].map((pill, idx) => (
          <button
            key={pill.id}
            type="button"
            onClick={() => jumpToSection(pill.id)}
            className={`px-3.5 py-2 rounded-lg text-xs font-display font-semibold whitespace-nowrap transition-colors ${
              idx === 0
                ? "bg-[#FF4F28] text-[#09090B]"
                : "bg-[#121216] border border-[#27272A] text-[#A1A1AA] hover:text-white"
            }`}
          >
            {pill.label}
          </button>
        ))}
      </div>

      {/* Status Toast Banner */}
      {banner && (
        <div
          role="status"
          className={`rounded-xl px-4 py-3 border flex items-center justify-between gap-3 text-xs font-mono ${
            banner.tone === "success"
              ? "bg-[#10B981]/10 border-[#10B981]/40 text-[#10B981]"
              : banner.tone === "error"
                ? "bg-red-500/10 border-red-500/40 text-red-400"
                : "bg-[#F59E0B]/10 border-[#F59E0B]/40 text-[#F59E0B]"
          }`}
        >
          <div className="flex items-center gap-2 min-w-0">
            <span className="material-symbols-outlined text-base shrink-0">
              {banner.tone === "success"
                ? "verified"
                : banner.tone === "error"
                  ? "error"
                  : "info"}
            </span>
            <span className="break-words">{banner.message}</span>
          </div>
          <button
            type="button"
            onClick={() => setBanner(null)}
            className="text-[11px] opacity-80 hover:opacity-100 shrink-0"
          >
            Dismiss
          </button>
        </div>
      )}

      {/* 2x2 MODULAR CARDS GRID (Stitch 12A) */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 items-start">
        {/* ==================== CARD 1: CREATOR PROFILE & WORKSPACE IDENTITY ==================== */}
        <section
          id="section-profile"
          className="rounded-2xl bg-[#121216] border border-[#27272A] p-6 shadow-xl space-y-5 relative overflow-hidden"
        >
          <div className="flex items-center justify-between pb-3 border-b border-[#27272A] gap-2">
            <div className="flex items-center gap-2.5">
              <div className="w-8 h-8 rounded-lg bg-[#FF4F28]/15 border border-[#FF4F28]/30 flex items-center justify-center text-[#FF4F28]">
                <span className="material-symbols-outlined text-lg">badge</span>
              </div>
              <div>
                <h2 className="text-sm font-display font-bold text-white">
                  Creator Profile & Workspace Identity
                </h2>
                <p className="text-[11px] text-[#A1A1AA]">
                  Public identity for Reels watermarks and rendering defaults
                </p>
              </div>
            </div>
            <span className="px-2 py-0.5 rounded text-[10px] font-mono text-[#10B981] bg-[#10B981]/15 border border-[#10B981]/30">
              Active
            </span>
          </div>

          {/* Avatar Bar */}
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-3.5 rounded-xl bg-[#18181D] border border-[#27272A]">
            <div className="flex items-center gap-3.5">
              <div className="w-14 h-14 rounded-full overflow-hidden ring-2 ring-[#FF4F28]/50 bg-[#0C0C0F] flex items-center justify-center shrink-0">
                {avatarDataUrl ? (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img
                    src={avatarDataUrl}
                    alt={`${fullName} avatar`}
                    className="w-full h-full object-cover"
                  />
                ) : (
                  <span className="font-display font-bold text-lg text-[#FF4F28]">
                    {initials || "AS"}
                  </span>
                )}
              </div>
              <div>
                <div className="flex items-center gap-2 flex-wrap">
                  <span className="text-xs font-semibold text-white">{fullName}</span>
                  <span className="text-[10px] font-mono px-1.5 py-0.5 rounded bg-[#FF4F28]/15 text-[#FF4F28] border border-[#FF4F28]/25 font-semibold uppercase">
                    {bundle.profile.planTier.replace("_", " ")}
                  </span>
                </div>
                <p className="text-[11px] text-[#A1A1AA]">
                  400×400 PNG, JPG or WebP (max 256 KB)
                </p>
              </div>
            </div>

            <div className="flex items-center gap-2">
              <input
                ref={avatarInputRef}
                type="file"
                accept="image/png,image/jpeg,image/webp"
                onChange={handleAvatarUpload}
                className="hidden"
              />
              <button
                type="button"
                onClick={() => avatarInputRef.current?.click()}
                className="px-3 py-1.5 rounded-lg bg-[#27272A] hover:bg-[#FF4F28] hover:text-[#09090B] text-white text-xs font-mono font-medium transition-colors flex items-center gap-1"
              >
                <span className="material-symbols-outlined text-sm">upload</span>
                Change Avatar
              </button>
              {avatarDataUrl && (
                <button
                  type="button"
                  onClick={() => setAvatarDataUrl(null)}
                  className="px-2.5 py-1.5 rounded-lg bg-[#121216] hover:bg-red-500/20 text-[#A1A1AA] hover:text-red-400 text-xs font-mono transition-colors"
                >
                  Remove
                </button>
              )}
            </div>
          </div>

          {/* Profile Form Grid */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div className="space-y-1.5">
              <label
                htmlFor="settings-full-name"
                className="text-[11px] font-mono font-semibold text-[#A1A1AA] uppercase tracking-wider block"
              >
                Full Name
              </label>
              <input
                id="settings-full-name"
                type="text"
                value={fullName}
                onChange={(e) => setFullName(e.target.value)}
                className="w-full bg-[#18181D] border border-[#27272A] text-white text-xs rounded-xl px-3 py-2.5 focus:outline-none focus:border-[#FF4F28]"
              />
            </div>

            <div className="space-y-1.5">
              <div className="flex items-center justify-between">
                <label
                  htmlFor="settings-email"
                  className="text-[11px] font-mono font-semibold text-[#A1A1AA] uppercase tracking-wider"
                >
                  Workspace Email
                </label>
                <span className="text-[10px] font-mono text-[#10B981] flex items-center gap-0.5">
                  <span className="material-symbols-outlined text-xs">verified</span>
                  {bundle.profile.emailVerified ? "Verified" : "Pending OTP"}
                </span>
              </div>
              <input
                id="settings-email"
                type="email"
                value={bundle.profile.email}
                readOnly
                className="w-full bg-[#0C0C0F] border border-[#27272A] text-[#A1A1AA] text-xs font-mono rounded-xl px-3 py-2.5 cursor-not-allowed"
              />
            </div>

            <div className="space-y-1.5 md:col-span-2">
              <label
                htmlFor="settings-workspace-slug"
                className="text-[11px] font-mono font-semibold text-[#A1A1AA] uppercase tracking-wider block"
              >
                Workspace Slug / Public URL
              </label>
              <div className="flex items-center gap-2">
                <div className="flex items-center flex-1 bg-[#18181D] border border-[#27272A] rounded-xl px-3 py-2 focus-within:border-[#FF4F28] min-w-0">
                  <span className="text-[11px] font-mono text-[#71717A] shrink-0">
                    animora.studio/
                  </span>
                  <input
                    id="settings-workspace-slug"
                    type="text"
                    value={workspaceSlug}
                    onChange={(e) => setWorkspaceSlug(e.target.value)}
                    className="w-full bg-transparent text-white text-xs font-mono focus:outline-none min-w-0"
                  />
                </div>
                <button
                  type="button"
                  onClick={handleCopySlug}
                  className="px-3 py-2 rounded-xl bg-[#18181D] hover:bg-[#27272A] border border-[#27272A] text-white text-xs font-mono flex items-center gap-1 shrink-0"
                >
                  <span className="material-symbols-outlined text-sm">
                    {copiedSlug ? "check" : "content_copy"}
                  </span>
                  <span>{copiedSlug ? "Copied" : "Copy"}</span>
                </button>
              </div>
            </div>

            <div className="space-y-1.5">
              <label
                htmlFor="settings-timezone"
                className="text-[11px] font-mono font-semibold text-[#A1A1AA] uppercase tracking-wider block"
              >
                Timezone
              </label>
              <select
                id="settings-timezone"
                value={timezone}
                onChange={(e) => setTimezone(e.target.value)}
                className="w-full bg-[#18181D] border border-[#27272A] text-white text-xs font-mono rounded-xl px-3 py-2.5 focus:outline-none focus:border-[#FF4F28]"
              >
                {TIMEZONE_OPTIONS.map((tz) => (
                  <option key={tz.value} value={tz.value}>
                    {tz.label}
                  </option>
                ))}
              </select>
            </div>

            <div className="space-y-1.5">
              <label
                htmlFor="settings-export-preset"
                className="text-[11px] font-mono font-semibold text-[#A1A1AA] uppercase tracking-wider block"
              >
                Default Export Preset
              </label>
              <select
                id="settings-export-preset"
                value={defaultExportPreset}
                onChange={(e) => setDefaultExportPreset(e.target.value as DefaultExportPreset)}
                className="w-full bg-[#18181D] border border-[#27272A] text-white text-xs font-mono rounded-xl px-3 py-2.5 focus:outline-none focus:border-[#FF4F28]"
              >
                <option value="1080p60">1080p 60fps H.264 (Reels & Shorts)</option>
                <option value="1080p30">1080p 30fps Standard H.264</option>
                <option value="720p60">720p 60fps Fast Draft</option>
              </select>
            </div>

            <div className="space-y-1.5 md:col-span-2">
              <label
                htmlFor="settings-niche"
                className="text-[11px] font-mono font-semibold text-[#A1A1AA] uppercase tracking-wider block"
              >
                Creator Niche Tag
              </label>
              <select
                id="settings-niche"
                value={niche}
                onChange={(e) => setNiche(e.target.value)}
                className="w-full bg-[#18181D] border border-[#27272A] text-white text-xs rounded-xl px-3 py-2.5 focus:outline-none focus:border-[#FF4F28]"
              >
                {NICHE_OPTIONS.map((item) => (
                  <option key={item} value={item}>
                    {item}
                  </option>
                ))}
              </select>
            </div>
          </div>

          <div className="flex items-center justify-between pt-3 border-t border-[#27272A] gap-2 flex-wrap">
            <span className="text-[10px] font-mono text-[#71717A]">
              Last modified: {formatShortDate(bundle.profile.updatedAt)}
            </span>
            <button
              type="button"
              data-testid="update-profile-btn"
              onClick={() => handleSaveSettings()}
              disabled={savingSettings}
              className="px-4 py-2 rounded-xl bg-[#18181D] hover:bg-[#27272A] border border-[#27272A] text-white font-display font-semibold text-xs transition-colors flex items-center gap-1.5"
            >
              <span className="material-symbols-outlined text-sm text-[#FF4F28]">check</span>
              <span>{savingSettings ? "Updating..." : "Update Profile Info"}</span>
            </button>
          </div>
        </section>

        {/* ==================== CARD 2: SECURITY VAULT & ACTIVE SESSIONS ==================== */}
        <section
          id="section-security"
          className="rounded-2xl bg-[#121216] border border-[#27272A] p-6 shadow-xl space-y-5 relative overflow-hidden"
        >
          <div className="flex items-center justify-between pb-3 border-b border-[#27272A] gap-2">
            <div className="flex items-center gap-2.5">
              <div className="w-8 h-8 rounded-lg bg-[#10B981]/15 border border-[#10B981]/30 flex items-center justify-center text-[#10B981]">
                <span className="material-symbols-outlined text-lg">security</span>
              </div>
              <div>
                <h2 className="text-sm font-display font-bold text-white">
                  Security Vault & Active Device Sessions
                </h2>
                <p className="text-[11px] text-[#A1A1AA]">
                  Salted scrypt hashes, RFC-6238 TOTP MFA, and perimeter session revocation
                </p>
              </div>
            </div>
            <span className="text-[10px] font-mono text-[#10B981] flex items-center gap-1">
              <span className="material-symbols-outlined text-sm">shield</span>
              SECURE
            </span>
          </div>

          {/* TOTP 2FA Box */}
          <div className="p-3.5 rounded-xl bg-[#18181D] border border-[#27272A] space-y-3">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div className="flex items-start gap-3">
                <div className="w-9 h-9 rounded-lg bg-[#10B981]/15 border border-[#10B981]/30 flex items-center justify-center text-[#10B981] shrink-0">
                  <span className="material-symbols-outlined text-lg">phonelink_lock</span>
                </div>
                <div>
                  <div className="flex items-center gap-2 flex-wrap">
                    <span className="text-xs font-semibold text-white">
                      TOTP Authenticator App
                    </span>
                    {bundle.security.totpEnabled ? (
                      <span
                        data-testid="totp-status-badge"
                        className="px-2 py-0.5 rounded-full text-[9px] font-mono font-bold uppercase tracking-wider bg-[#10B981]/20 text-[#10B981] border border-[#10B981]/30"
                      >
                        ACTIVE & ENFORCED
                      </span>
                    ) : (
                      <span
                        data-testid="totp-status-badge"
                        className="px-2 py-0.5 rounded-full text-[9px] font-mono font-bold uppercase tracking-wider bg-[#F59E0B]/20 text-[#F59E0B] border border-[#F59E0B]/30"
                      >
                        NOT ENABLED
                      </span>
                    )}
                  </div>
                  <p className="text-[11px] text-[#A1A1AA] mt-0.5">
                    Google Authenticator / 1Password 6-digit MFA protection
                  </p>
                </div>
              </div>

              <div className="flex items-center gap-2 shrink-0">
                <button
                  type="button"
                  data-testid="setup-totp-btn"
                  onClick={handleStartTotpSetup}
                  disabled={busyTotp}
                  className="px-3 py-1.5 rounded-lg bg-[#27272A] hover:bg-[#32323A] text-white text-xs font-mono transition-colors"
                >
                  {bundle.security.totpEnabled ? "Reconfigure 2FA" : "Enable 2FA"}
                </button>
                {bundle.security.totpEnabled && (
                  <button
                    type="button"
                    data-testid="disable-totp-btn"
                    onClick={handleDisableTotp}
                    disabled={busyTotp}
                    className="px-2.5 py-1.5 rounded-lg bg-red-500/15 hover:bg-red-500/25 text-red-400 text-xs font-mono transition-colors"
                  >
                    Disable
                  </button>
                )}
              </div>
            </div>

            {showTotpSetup && totpSetupData && (
              <div className="p-3.5 rounded-xl bg-[#0C0C0F] border border-[#10B981]/40 space-y-3">
                <div className="flex items-center justify-between text-xs">
                  <span className="font-mono font-semibold text-[#10B981]">
                    Pair Base32 TOTP Key (RFC 6238)
                  </span>
                  <button
                    type="button"
                    onClick={() => setShowTotpSetup(false)}
                    className="text-[11px] font-mono text-[#71717A] hover:text-white"
                  >
                    Cancel ✕
                  </button>
                </div>
                <div className="p-2.5 rounded-lg bg-[#121216] border border-[#27272A] font-mono text-[11px] text-white break-all">
                  {totpSetupData.secretBase32}
                </div>
                <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
                  <input
                    type="text"
                    inputMode="numeric"
                    maxLength={6}
                    value={totpCodeInput}
                    onChange={(e) => setTotpCodeInput(e.target.value)}
                    placeholder="Enter 6-digit TOTP code"
                    aria-label="6-digit TOTP code"
                    className="flex-1 bg-[#18181D] border border-[#27272A] rounded-lg px-3 py-2 text-xs font-mono text-white focus:outline-none focus:border-[#10B981]"
                  />
                  <button
                    type="button"
                    data-testid="autofill-totp-btn"
                    onClick={() => setTotpCodeInput(totpSetupData.currentDevCode)}
                    className="px-3 py-2 rounded-lg bg-[#18181D] hover:bg-[#27272A] border border-[#27272A] text-[#F59E0B] text-xs font-mono"
                  >
                    Auto-Fill Code ({totpSetupData.currentDevCode})
                  </button>
                  <button
                    type="button"
                    data-testid="verify-totp-btn"
                    onClick={handleVerifyTotp}
                    disabled={busyTotp || totpCodeInput.trim().length < 6}
                    className="px-3.5 py-2 rounded-lg bg-[#10B981] hover:bg-[#34D399] disabled:opacity-50 text-[#09090B] font-display font-bold text-xs"
                  >
                    Verify & Activate
                  </button>
                </div>
              </div>
            )}
          </div>

          {/* Master Password Rotation */}
          <div className="p-3.5 rounded-xl bg-[#18181D] border border-[#27272A] space-y-3">
            <div className="flex items-center justify-between gap-2">
              <div>
                <div className="text-xs font-semibold text-white">
                  Master Password Rotation{" "}
                  <span className="text-[10px] font-mono text-[#71717A] font-normal">
                    • Scrypt + 128-bit Salt
                  </span>
                </div>
                <div className="text-[11px] text-[#A1A1AA]">
                  Updated: {formatShortDate(bundle.security.passwordUpdatedAt)}
                </div>
              </div>
              <button
                type="button"
                data-testid="toggle-password-form-btn"
                onClick={() => setShowPasswordForm((prev) => !prev)}
                className="px-3 py-1.5 rounded-lg bg-[#27272A] hover:bg-[#FF4F28] hover:text-[#09090B] text-white text-xs font-mono transition-colors flex items-center gap-1 shrink-0"
              >
                <span className="material-symbols-outlined text-sm">key</span>
                <span>{showPasswordForm ? "Cancel" : "Rotate Password"}</span>
              </button>
            </div>

            {showPasswordForm ? (
              <form onSubmit={handleRotatePassword} className="space-y-2.5 pt-2 border-t border-[#27272A]">
                <input
                  type="password"
                  value={currentPassword}
                  onChange={(e) => setCurrentPassword(e.target.value)}
                  placeholder="Current password"
                  required
                  className="w-full bg-[#121216] border border-[#27272A] rounded-lg px-3 py-2 text-xs text-white focus:outline-none focus:border-[#FF4F28]"
                />
                <input
                  type="password"
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                  placeholder="New password (12+ chars, A-Z, 0-9, symbol)"
                  required
                  className="w-full bg-[#121216] border border-[#27272A] rounded-lg px-3 py-2 text-xs text-white focus:outline-none focus:border-[#FF4F28]"
                />
                <input
                  type="password"
                  value={confirmPassword}
                  onChange={(e) => setConfirmPassword(e.target.value)}
                  placeholder="Confirm new password"
                  required
                  className="w-full bg-[#121216] border border-[#27272A] rounded-lg px-3 py-2 text-xs text-white focus:outline-none focus:border-[#FF4F28]"
                />
                <div className="grid grid-cols-4 gap-1.5 pt-0.5">
                  {[0, 1, 2, 3].map((idx) => (
                    <div
                      key={idx}
                      className={`h-1 rounded-full ${
                        pwEval.score > idx ? "bg-[#10B981]" : "bg-[#27272A]"
                      }`}
                    />
                  ))}
                </div>
                <button
                  type="submit"
                  disabled={busyPassword}
                  className="w-full py-2 rounded-lg bg-[#FF4F28] hover:bg-[#FF6845] text-[#09090B] font-display font-bold text-xs uppercase tracking-wider"
                >
                  {busyPassword ? "Rotating..." : "Confirm Password Rotation"}
                </button>
              </form>
            ) : (
              <div className="space-y-1">
                <div className="flex justify-between text-[10px] font-mono text-[#71717A]">
                  <span>Entropy Strength: 128-bit cryptographic salt</span>
                  <span className="text-[#10B981] font-semibold">MAXIMUM</span>
                </div>
                <div className="w-full bg-[#27272A] h-1 rounded-full overflow-hidden">
                  <div className="bg-[#10B981] w-full h-full" />
                </div>
              </div>
            )}
          </div>

          {/* Active Device Sessions */}
          <div className="space-y-2.5">
            <div className="flex items-center justify-between gap-2 flex-wrap">
              <span className="text-[11px] font-mono uppercase tracking-wider text-[#A1A1AA] font-semibold">
                Active Device Sessions ({bundle.security.sessions.length} Authorised)
              </span>
              <button
                type="button"
                data-testid="simulate-mobile-session-btn"
                onClick={handleSpawnTestSession}
                disabled={busySessionId !== null}
                className="text-[11px] font-mono text-[#F59E0B] hover:underline"
              >
                + Add Secondary Device Session
              </button>
            </div>

            <div className="space-y-2 max-h-56 overflow-y-auto pr-0.5">
              {bundle.security.sessions.map((ses) => (
                <div
                  key={ses.id}
                  className="p-2.5 rounded-xl bg-[#18181D] border border-[#27272A] flex items-center justify-between gap-2.5 text-xs"
                >
                  <div className="flex items-center gap-2.5 min-w-0">
                    <span
                      className={`material-symbols-outlined text-lg shrink-0 ${
                        ses.isCurrent ? "text-[#10B981]" : "text-[#A1A1AA]"
                      }`}
                    >
                      {ses.deviceLabel.toLowerCase().includes("iphone") ||
                      ses.deviceLabel.toLowerCase().includes("mobile")
                        ? "smartphone"
                        : "laptop_windows"}
                    </span>
                    <div className="min-w-0">
                      <div className="flex items-center gap-1.5 flex-wrap">
                        <span className="font-semibold text-white truncate">
                          {ses.deviceLabel}
                        </span>
                        {ses.isCurrent && (
                          <span className="px-1.5 py-0.5 rounded text-[9px] font-mono font-bold bg-[#10B981]/20 text-[#10B981] border border-[#10B981]/30">
                            CURRENT SESSION
                          </span>
                        )}
                      </div>
                      <div className="text-[10px] font-mono text-[#71717A] truncate">
                        IP: {ses.ipAddress} · {formatShortDate(ses.createdAt)}
                      </div>
                    </div>
                  </div>

                  {ses.isCurrent ? (
                    <span className="text-[10px] font-mono text-[#10B981] shrink-0">
                      Now Active
                    </span>
                  ) : (
                    <button
                      type="button"
                      onClick={() => handleRevokeSession(ses.id)}
                      disabled={busySessionId !== null}
                      className="px-2.5 py-1 rounded-lg bg-[#27272A] hover:bg-red-500/20 text-[#E4E4E7] hover:text-red-400 text-[11px] font-mono transition-colors shrink-0"
                    >
                      Revoke
                    </button>
                  )}
                </div>
              ))}
            </div>

            <div className="pt-2 border-t border-[#27272A] flex justify-end">
              <button
                type="button"
                data-testid="revoke-other-sessions-btn"
                onClick={handleRevokeAllOtherSessions}
                disabled={busySessionId !== null || otherSessionsCount === 0}
                className="px-3.5 py-2 rounded-xl bg-[#18181D] hover:bg-red-500/15 border border-[#27272A] hover:border-red-500/40 text-[#E4E4E7] hover:text-red-400 disabled:opacity-50 font-mono text-xs transition-colors flex items-center gap-1.5"
              >
                <span className="material-symbols-outlined text-sm">logout</span>
                <span>Revoke All Other Sessions ({otherSessionsCount})</span>
              </button>
            </div>
          </div>
        </section>

        {/* ==================== CARD 3: AUTOMATED RENDER & PUBLISH WEBHOOKS ==================== */}
        <section
          id="section-webhooks"
          className="rounded-2xl bg-[#121216] border border-[#27272A] p-6 shadow-xl space-y-5 relative overflow-hidden"
        >
          <div className="flex items-center justify-between pb-3 border-b border-[#27272A] gap-2">
            <div className="flex items-center gap-2.5">
              <div className="w-8 h-8 rounded-lg bg-[#F59E0B]/15 border border-[#F59E0B]/30 flex items-center justify-center text-[#F59E0B]">
                <span className="material-symbols-outlined text-lg">webhook</span>
              </div>
              <div>
                <h2 className="text-sm font-display font-bold text-white">
                  Automated Render & Publish Webhooks
                </h2>
                <p className="text-[11px] text-[#A1A1AA]">
                  HMAC-SHA256 signed alerts via Discord, Slack, and email triggers
                </p>
              </div>
            </div>
            <span className="px-2 py-0.5 rounded text-[10px] font-mono text-[#F59E0B] bg-[#F59E0B]/15 border border-[#F59E0B]/30">
              Real-Time
            </span>
          </div>

          {/* Email Notification Triggers */}
          <div className="space-y-2">
            <span className="text-[11px] font-mono uppercase tracking-wider text-[#A1A1AA] font-semibold block">
              Email Notification Triggers
            </span>
            {[
              {
                id: "email-render",
                title: "1080p 60FPS Render Completion",
                desc: "Sends instant download link when Remotion engine finishes",
                checked: emailRenderComplete,
                onChange: setEmailRenderComplete,
              },
              {
                id: "email-ig",
                title: "Scheduled Instagram Reel Published",
                desc: "Alerts immediately when Meta Graph API executes live dispatch",
                checked: emailIgPublished,
                onChange: setEmailIgPublished,
              },
              {
                id: "email-digest",
                title: "Daily Scheduled Reels Dispatch Summary",
                desc: "Morning digest of queued Instagram Reels and publishing health",
                checked: emailDailyDigest,
                onChange: setEmailDailyDigest,
              },
              {
                id: "email-low-cr",
                title: "Low Video Credits Alert (<5 Credits)",
                desc: "Notifies workspace owner before scheduled renders pause",
                checked: emailLowCredits,
                onChange: setEmailLowCredits,
              },
            ].map((item) => (
              <label
                key={item.id}
                className="p-2.5 rounded-xl bg-[#18181D] border border-[#27272A] flex items-center justify-between gap-3 cursor-pointer"
              >
                <div>
                  <div className="text-xs font-semibold text-white">{item.title}</div>
                  <div className="text-[10px] text-[#A1A1AA]">{item.desc}</div>
                </div>
                <input
                  type="checkbox"
                  checked={item.checked}
                  onChange={(e) => item.onChange(e.target.checked)}
                  className="w-4 h-4 accent-[#FF4F28] rounded shrink-0"
                />
              </label>
            ))}
          </div>

          {/* Outbound Webhook Endpoints */}
          <div className="space-y-3">
            <div className="flex items-center justify-between text-[11px] font-mono">
              <span className="uppercase tracking-wider text-[#A1A1AA] font-semibold">
                Outbound Webhook Endpoints
              </span>
              <span className="text-[#71717A]">
                Secret: {bundle.webhooks.webhookSigningSecretMasked}
              </span>
            </div>

            {/* Discord */}
            <div className="space-y-1.5">
              <div className="flex items-center justify-between text-xs">
                <span className="font-semibold text-white flex items-center gap-1.5">
                  <span className="w-2 h-2 rounded-full bg-[#5865F2]" />
                  Discord Webhook
                </span>
                <span className="text-[10px] font-mono text-[#10B981]">
                  {bundle.webhooks.discordLastStatus || "Ready"}
                </span>
              </div>
              <div className="flex items-center gap-2">
                <input
                  type="url"
                  value={discordWebhookUrl}
                  onChange={(e) => setDiscordWebhookUrl(e.target.value)}
                  placeholder="https://discord.com/api/webhooks/..."
                  aria-label="Discord Webhook URL"
                  className="flex-1 bg-[#18181D] border border-[#27272A] text-white text-xs rounded-xl px-3 py-2 font-mono focus:outline-none focus:border-[#FF4F28] min-w-0"
                />
                <button
                  type="button"
                  data-testid="discord-test-ping-btn"
                  onClick={() => handleWebhookPing("discord")}
                  disabled={pingingChannel !== null}
                  className="px-3 py-2 rounded-xl bg-[#18181D] hover:bg-[#27272A] border border-[#27272A] text-white text-xs font-mono shrink-0 flex items-center gap-1"
                >
                  <span className="material-symbols-outlined text-sm text-[#10B981]">
                    bolt
                  </span>
                  <span>
                    {pingingChannel === "discord" ? "Pinging..." : "Test Ping"}
                  </span>
                </button>
              </div>
            </div>

            {/* Slack */}
            <div className="space-y-1.5">
              <div className="flex items-center justify-between text-xs">
                <span className="font-semibold text-white flex items-center gap-1.5">
                  <span className="w-2 h-2 rounded-full bg-[#ECB22E]" />
                  Slack Webhook
                </span>
                <span className="text-[10px] font-mono text-[#10B981]">
                  {bundle.webhooks.slackLastStatus || "Ready"}
                </span>
              </div>
              <div className="flex items-center gap-2">
                <input
                  type="url"
                  value={slackWebhookUrl}
                  onChange={(e) => setSlackWebhookUrl(e.target.value)}
                  placeholder="https://hooks.slack.com/services/..."
                  aria-label="Slack Webhook URL"
                  className="flex-1 bg-[#18181D] border border-[#27272A] text-white text-xs rounded-xl px-3 py-2 font-mono focus:outline-none focus:border-[#FF4F28] min-w-0"
                />
                <button
                  type="button"
                  data-testid="slack-test-ping-btn"
                  onClick={() => handleWebhookPing("slack")}
                  disabled={pingingChannel !== null}
                  className="px-3 py-2 rounded-xl bg-[#18181D] hover:bg-[#27272A] border border-[#27272A] text-white text-xs font-mono shrink-0 flex items-center gap-1"
                >
                  <span className="material-symbols-outlined text-sm text-[#F59E0B]">
                    send
                  </span>
                  <span>
                    {pingingChannel === "slack" ? "Sending..." : "Send Test Payload"}
                  </span>
                </button>
              </div>
            </div>

            {lastSignaturePreview && (
              <div className="p-2.5 rounded-lg bg-[#0C0C0F] border border-[#27272A] text-[10px] font-mono text-[#10B981] truncate">
                X-Animora-Signature: {lastSignaturePreview}
              </div>
            )}
          </div>

          {/* Subscribed Event Filters */}
          <div className="p-3 rounded-xl bg-[#18181D] border border-[#27272A] space-y-2">
            <span className="text-[10px] font-mono uppercase tracking-wider text-[#A1A1AA] font-semibold block">
              Subscribed Event Filters
            </span>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs">
              {WEBHOOK_EVENT_OPTIONS.map((ev) => (
                <label key={ev} className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={subscribedEvents.includes(ev)}
                    onChange={() => toggleWebhookEvent(ev)}
                    className="w-3.5 h-3.5 accent-[#FF4F28]"
                  />
                  <span className="font-mono text-[11px] text-white">{ev}</span>
                </label>
              ))}
            </div>
          </div>
        </section>

        {/* ==================== CARD 4: HEADLESS RENDER API KEYS & DANGER ZONE ==================== */}
        <section
          id="section-apikeys"
          className="rounded-2xl bg-[#121216] border border-[#27272A] p-6 shadow-xl space-y-5 relative overflow-hidden"
        >
          <div className="flex items-center justify-between pb-3 border-b border-[#27272A] gap-2">
            <div className="flex items-center gap-2.5">
              <div className="w-8 h-8 rounded-lg bg-[#FF4F28]/15 border border-[#FF4F28]/30 flex items-center justify-center text-[#FF4F28]">
                <span className="material-symbols-outlined text-lg">vpn_key</span>
              </div>
              <div>
                <h2 className="text-sm font-display font-bold text-white">
                  Headless Render API Keys & RLS Vault
                </h2>
                <p className="text-[11px] text-[#A1A1AA]">
                  Programmatic CLI renders, optional BYOK keys, and tenant isolation
                </p>
              </div>
            </div>
            <span className="px-2 py-0.5 rounded text-[10px] font-mono text-[#FF4F28] bg-[#FF4F28]/15 border border-[#FF4F28]/30 font-bold">
              API v1
            </span>
          </div>

          {/* Live Production API Key */}
          <div className="p-3.5 rounded-xl bg-[#18181D] border border-[#27272A] space-y-3">
            <div className="flex items-center justify-between gap-2 flex-wrap">
              <div className="flex items-center gap-2">
                <span className="text-xs font-semibold text-white">
                  Live Production API Secret Key
                </span>
                <span className="px-1.5 py-0.5 rounded text-[9px] font-mono bg-[#10B981]/20 text-[#10B981] border border-[#10B981]/30 font-bold">
                  LIVE
                </span>
              </div>
              <span className="text-[10px] font-mono text-[#71717A]">
                Issued: {formatShortDate(bundle.developer.apiKeyCreatedAt)}
              </span>
            </div>

            <div className="flex items-center gap-2">
              <div className="flex-1 bg-[#0C0C0F] border border-[#27272A] rounded-xl px-3 py-2 flex items-center justify-between gap-2 font-mono text-xs min-w-0">
                <span
                  data-testid="api-key-display"
                  className="text-white tracking-wider truncate"
                >
                  {revealApiKey
                    ? bundle.developer.apiKeyPlaintext
                    : bundle.developer.apiKeyMasked}
                </span>
                <button
                  type="button"
                  data-testid="toggle-api-key-visibility"
                  onClick={() => setRevealApiKey((prev) => !prev)}
                  className="text-[#A1A1AA] hover:text-white shrink-0"
                  title={revealApiKey ? "Mask API Key" : "Reveal API Key"}
                >
                  <span className="material-symbols-outlined text-base">
                    {revealApiKey ? "visibility_off" : "visibility"}
                  </span>
                </button>
              </div>

              <button
                type="button"
                onClick={handleCopyApiKey}
                className="px-3 py-2 rounded-xl bg-[#27272A] hover:bg-[#FF4F28] hover:text-[#09090B] text-white font-mono text-xs font-medium transition-colors flex items-center gap-1 shrink-0"
              >
                <span className="material-symbols-outlined text-sm">
                  {copiedApiKey ? "check" : "content_copy"}
                </span>
                <span>{copiedApiKey ? "Copied!" : "Copy Key"}</span>
              </button>
            </div>

            <div className="flex items-center gap-1.5 flex-wrap">
              <span className="text-[10px] font-mono text-[#71717A]">Permissions:</span>
              {bundle.developer.scopes.map((scope) => (
                <span
                  key={scope}
                  className="px-2 py-0.5 rounded bg-[#27272A] text-white font-mono text-[10px]"
                >
                  {scope}
                </span>
              ))}
            </div>

            <div className="flex items-center justify-between pt-2 border-t border-[#27272A] gap-2 flex-wrap">
              <button
                type="button"
                data-testid="regenerate-api-key-btn"
                onClick={handleRegenerateApiKey}
                disabled={busyRegenerateKey}
                className="text-xs font-mono text-[#F59E0B] hover:underline flex items-center gap-1"
              >
                <span className="material-symbols-outlined text-sm">refresh</span>
                <span>{busyRegenerateKey ? "Rotating..." : "Regenerate API Key"}</span>
              </button>

              <button
                type="button"
                onClick={() => setShowApiDocs((prev) => !prev)}
                className="text-xs font-mono text-[#FF4F28] hover:underline flex items-center gap-1"
              >
                <span>{showApiDocs ? "Hide CLI Example" : "View Headless CLI Docs"}</span>
                <span className="material-symbols-outlined text-sm">terminal</span>
              </button>
            </div>

            {showApiDocs && (
              <pre className="p-3 rounded-lg bg-[#09090B] border border-[#27272A] text-[10px] font-mono text-[#E4E4E7] overflow-x-auto">
{`curl -X POST http://localhost:3010/api/v1/projects \\
  -H "Authorization: Bearer ${bundle.developer.apiKeyMasked}" \\
  -H "Content-Type: application/json" \\
  -d '{"topicPrompt":"How Transformers Work","durationSec":60}'`}
              </pre>
            )}
          </div>

          {/* Optional BYOK Encrypted AI Keys */}
          <div className="p-3.5 rounded-xl bg-[#18181D] border border-[#27272A] space-y-2.5">
            <div className="flex items-center justify-between">
              <div className="text-xs font-semibold text-white">
                Optional Bring-Your-Own-Key (AES-256-GCM)
              </div>
              <button
                type="button"
                onClick={() => setShowByokDrawer((prev) => !prev)}
                className="text-[11px] font-mono text-[#FF4F28] hover:underline"
              >
                {showByokDrawer ? "Hide" : "Configure BYOK"}
              </button>
            </div>
            <div className="flex items-center gap-3 text-[11px] font-mono text-[#A1A1AA] flex-wrap">
              <span>
                Gemini:{" "}
                <strong className="text-white">
                  {bundle.developer.byokGeminiMasked || "Platform Default"}
                </strong>
              </span>
              <span>•</span>
              <span>
                ElevenLabs:{" "}
                <strong className="text-white">
                  {bundle.developer.byokElevenlabsMasked || "Edge Free Default"}
                </strong>
              </span>
            </div>

            {showByokDrawer && (
              <div className="space-y-2.5 pt-2 border-t border-[#27272A]">
                <div className="flex items-center gap-2">
                  <input
                    type="password"
                    value={byokGeminiInput}
                    onChange={(e) => setByokGeminiInput(e.target.value)}
                    placeholder="Personal Gemini API Key (AIza...)"
                    className="flex-1 bg-[#121216] border border-[#27272A] rounded-lg px-3 py-2 text-xs font-mono text-white"
                  />
                  {bundle.developer.byokGeminiConfigured && (
                    <button
                      type="button"
                      onClick={() => handleClearByok("gemini")}
                      className="px-2.5 py-2 rounded-lg bg-[#27272A] text-xs font-mono text-red-400"
                    >
                      Clear
                    </button>
                  )}
                </div>
                <div className="flex items-center gap-2">
                  <input
                    type="password"
                    value={byokElevenInput}
                    onChange={(e) => setByokElevenInput(e.target.value)}
                    placeholder="Personal ElevenLabs API Key (sk_...)"
                    className="flex-1 bg-[#121216] border border-[#27272A] rounded-lg px-3 py-2 text-xs font-mono text-white"
                  />
                  {bundle.developer.byokElevenlabsConfigured && (
                    <button
                      type="button"
                      onClick={() => handleClearByok("elevenlabs")}
                      className="px-2.5 py-2 rounded-lg bg-[#27272A] text-xs font-mono text-red-400"
                    >
                      Clear
                    </button>
                  )}
                </div>
                <button
                  type="button"
                  onClick={() => handleSaveSettings()}
                  disabled={savingSettings}
                  className="w-full py-2 rounded-lg bg-[#27272A] hover:bg-[#3F3F46] text-white text-xs font-mono font-semibold"
                >
                  Encrypt & Save BYOK Keys
                </button>
              </div>
            )}
          </div>

          {/* Multi-Tenant Isolation Telemetry */}
          <div className="p-3.5 rounded-xl bg-[#18181D] border border-[#27272A] space-y-2 font-mono text-xs">
            <div className="flex items-center justify-between pb-1.5 border-b border-[#27272A]">
              <span className="text-[#A1A1AA] text-[11px] flex items-center gap-1">
                <span className="material-symbols-outlined text-[#10B981] text-sm">
                  verified_user
                </span>
                Multi-Tenant Partition Isolation
              </span>
              <span className="text-[#10B981] text-[10px] font-bold">100% ENFORCED</span>
            </div>
            <div className="flex justify-between items-center text-[11px]">
              <span className="text-[#71717A]">Partition ID:</span>
              <span className="text-white font-semibold">{bundle.profile.userId}</span>
            </div>
            <div className="flex justify-between items-center text-[11px]">
              <span className="text-[#71717A]">Vault Cipher:</span>
              <span className="text-white">AES-256-GCM (96-bit IV + 128-bit Tag)</span>
            </div>
            <div className="flex justify-between items-center text-[11px]">
              <span className="text-[#71717A]">Workspace Assets:</span>
              <span className="text-white">
                {bundle.developer.projectsCount} Projects · {bundle.developer.rendersCount} Renders
              </span>
            </div>
          </div>

          {/* Danger Zone */}
          <div className="p-4 rounded-xl bg-red-500/10 border border-red-500/35 space-y-3">
            <div className="flex items-center gap-2 text-red-400">
              <span className="material-symbols-outlined text-lg">warning</span>
              <span className="text-xs font-display font-bold uppercase tracking-wider">
                Danger Zone — Irreversible Action
              </span>
            </div>
            <p className="text-[11px] text-[#E4E4E7] leading-relaxed">
              Permanently purges this isolated workspace ({bundle.developer.projectsCount} projects,{" "}
              {bundle.developer.rendersCount} rendered MP4 files, OAuth tokens, and API keys) with
              zero impact on any other tenant.
            </p>

            {!showDeleteConfirm ? (
              <button
                type="button"
                data-testid="open-delete-workspace-btn"
                onClick={() => setShowDeleteConfirm(true)}
                className="px-3.5 py-2 rounded-xl bg-red-500/15 hover:bg-red-500 text-red-400 hover:text-white border border-red-500/40 text-xs font-display font-semibold transition-all inline-flex items-center gap-1.5"
              >
                <span className="material-symbols-outlined text-sm">delete_forever</span>
                <span>Delete Isolated Workspace</span>
              </button>
            ) : (
              <div className="p-3 rounded-xl bg-[#0C0C0F] border border-red-500/40 space-y-2.5">
                <label className="text-[11px] font-mono text-red-300 block">
                  Type <strong>DELETE WORKSPACE</strong> to confirm permanent deletion:
                </label>
                <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
                  <input
                    type="text"
                    value={deleteConfirmText}
                    onChange={(e) => setDeleteConfirmText(e.target.value)}
                    placeholder="DELETE WORKSPACE"
                    className="flex-1 bg-[#18181D] border border-[#27272A] rounded-lg px-3 py-2 text-xs font-mono text-white focus:outline-none focus:border-red-500"
                  />
                  <button
                    type="button"
                    onClick={handleDeleteWorkspace}
                    disabled={deletingWorkspace || deleteConfirmText !== "DELETE WORKSPACE"}
                    className="px-3.5 py-2 rounded-lg bg-red-600 hover:bg-red-500 disabled:opacity-40 text-white font-display font-bold text-xs"
                  >
                    {deletingWorkspace ? "Purging..." : "Confirm Purge"}
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      setShowDeleteConfirm(false);
                      setDeleteConfirmText("");
                    }}
                    className="px-3 py-2 rounded-lg bg-[#27272A] text-xs font-mono text-[#E4E4E7]"
                  >
                    Cancel
                  </button>
                </div>
              </div>
            )}
          </div>
        </section>
      </div>
    </div>
  );
}
