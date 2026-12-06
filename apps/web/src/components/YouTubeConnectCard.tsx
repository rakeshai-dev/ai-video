"use client";

import React, { useEffect, useState } from "react";

interface YouTubeAccount {
  id: string;
  channelId: string;
  channelTitle: string;
  customUrl: string;
  thumbnailUrl: string;
  subscriberCount: number;
  hasRefreshToken: boolean;
  publishedCount: number;
  status: string;
}

interface YouTubePublishRecord {
  id: string;
  projectId: string;
  channelTitle: string;
  title: string;
  privacyStatus: string;
  videoId: string;
  videoUrl: string;
  publishedAt: string;
}

export default function YouTubeConnectCard() {
  const [account, setAccount] = useState<YouTubeAccount | null>(null);
  const [recentPublishes, setRecentPublishes] = useState<YouTubePublishRecord[]>([]);
  const [configured, setConfigured] = useState<boolean>(false);
  const [loading, setLoading] = useState<boolean>(true);
  const [disconnecting, setDisconnecting] = useState<boolean>(false);
  const [banner, setBanner] = useState<{ type: "success" | "error"; text: string } | null>(null);

  const loadAccount = async () => {
    try {
      const res = await fetch("/api/v1/youtube/account", { cache: "no-store" });
      if (!res.ok) return;
      const data = await res.json();
      setAccount(data.account || null);
      setRecentPublishes(Array.isArray(data.recentPublishes) ? data.recentPublishes : []);
      setConfigured(Boolean(data.googleOAuthConfigured));
    } catch {
      // ignore transient error
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadAccount();
    if (typeof window !== "undefined") {
      const params = new URLSearchParams(window.location.search);
      if (params.get("yt_connected") === "1") {
        setBanner({ type: "success", text: "YouTube Channel connected! You can now publish YouTube Shorts directly." });
      } else if (params.get("yt_error")) {
        setBanner({ type: "error", text: `YouTube OAuth error: ${params.get("yt_error")}` });
      } else if (params.get("ig_connected") === "1") {
        setBanner({ type: "success", text: "Instagram Business/Creator account connected via real Meta OAuth!" });
      } else if (params.get("oauth_error")) {
        setBanner({ type: "error", text: `Instagram OAuth error: ${params.get("oauth_error")}` });
      }
    }
  }, []);

  const handleDisconnect = async () => {
    setDisconnecting(true);
    try {
      const res = await fetch("/api/v1/youtube/account", { method: "DELETE" });
      if (res.ok) {
        setAccount(null);
        setBanner({ type: "success", text: "YouTube channel disconnected." });
      }
    } finally {
      setDisconnecting(false);
    }
  };

  return (
    <div className="mb-6 rounded-2xl border border-[#27272A] bg-[#141417] p-6">
      {banner && (
        <div
          className={`mb-4 rounded-xl border px-4 py-3 text-xs font-mono ${
            banner.type === "success"
              ? "border-[#10B981]/40 bg-[#10B981]/10 text-[#34D399]"
              : "border-[#EF4444]/40 bg-[#EF4444]/10 text-[#F87171]"
          }`}
        >
          {banner.text}
        </div>
      )}

      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div className="flex items-start gap-3">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-[#FF0000]/15 border border-[#FF0000]/30 text-[#FF3B30] font-display font-bold text-lg">
            ▶
          </div>
          <div>
            <div className="flex items-center gap-2 flex-wrap">
              <h2 className="font-display text-lg font-bold text-white">
                YouTube Shorts Direct Publisher
              </h2>
              {account ? (
                <span className="rounded-full bg-[#10B981]/15 border border-[#10B981]/30 px-2.5 py-0.5 font-mono text-[10px] font-bold uppercase text-[#34D399]">
                  LIVE CONNECTED
                </span>
              ) : (
                <span className="rounded-full bg-[#27272A] px-2.5 py-0.5 font-mono text-[10px] font-bold uppercase text-[#A1A1AA]">
                  NOT CONNECTED
                </span>
              )}
            </div>
            <p className="text-xs text-[#A1A1AA] mt-1">
              Uploads 1080p vertical MP4s directly to your YouTube Channel via Google YouTube Data API v3 Resumable Upload (100% Free Tier).
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2 shrink-0">
          {loading ? (
            <span className="text-xs font-mono text-[#71717A]">Checking vault...</span>
          ) : account ? (
            <>
              <a
                href="/api/v1/youtube/oauth/start"
                className="rounded-xl border border-[#3F3F46] bg-[#1C1C21] px-3.5 py-2 text-xs font-semibold text-white hover:border-[#FF4F28] transition-colors"
              >
                Switch Channel
              </a>
              <button
                type="button"
                disabled={disconnecting}
                onClick={() => void handleDisconnect()}
                className="rounded-xl border border-[#EF4444]/40 bg-[#EF4444]/10 px-3.5 py-2 text-xs font-semibold text-[#F87171] hover:bg-[#EF4444]/20 disabled:opacity-50"
              >
                {disconnecting ? "Disconnecting..." : "Disconnect"}
              </button>
            </>
          ) : configured ? (
            <a
              href="/api/v1/youtube/oauth/start"
              className="rounded-xl bg-[#FF0000] hover:bg-[#E10000] px-4 py-2.5 text-xs font-display font-bold text-white shadow-[0_0_20px_rgba(255,0,0,0.25)] transition-colors"
            >
              Connect YouTube Channel (Google OAuth) →
            </a>
          ) : (
            <span className="rounded-xl border border-[#F59E0B]/40 bg-[#F59E0B]/10 px-3 py-2 text-xs font-mono text-[#FBBF24]">
              Add GOOGLE_CLIENT_ID &amp; GOOGLE_CLIENT_SECRET in .env.local
            </span>
          )}
        </div>
      </div>

      {account && (
        <div className="mt-4 grid grid-cols-1 sm:grid-cols-3 gap-3 rounded-xl border border-[#27272A] bg-[#09090B] p-4">
          <div>
            <div className="font-mono text-[10px] uppercase text-[#71717A]">Connected Channel</div>
            <div className="mt-1 font-display text-sm font-bold text-white">
              {account.channelTitle}
            </div>
            {account.customUrl && (
              <div className="font-mono text-[11px] text-[#A1A1AA]">{account.customUrl}</div>
            )}
          </div>
          <div>
            <div className="font-mono text-[10px] uppercase text-[#71717A]">Subscribers / Uploads</div>
            <div className="mt-1 font-mono text-sm font-semibold text-white">
              {account.subscriberCount.toLocaleString()} subs • {account.publishedCount} Shorts published
            </div>
          </div>
          <div>
            <div className="font-mono text-[10px] uppercase text-[#71717A]">OAuth Vault Status</div>
            <div className="mt-1 font-mono text-xs text-[#34D399]">
              AES-256-GCM • {account.hasRefreshToken ? "Auto-Refresh Enabled" : "Access Token Active"}
            </div>
          </div>
        </div>
      )}

      {recentPublishes.length > 0 && (
        <div className="mt-4 space-y-2">
          <div className="font-mono text-[10px] uppercase tracking-wider text-[#71717A]">
            Recent Live YouTube Shorts
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
            {recentPublishes.slice(0, 4).map((p) => (
              <a
                key={p.id}
                href={p.videoUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="flex items-center justify-between rounded-xl border border-[#27272A] bg-[#09090B] px-3.5 py-2.5 text-xs hover:border-[#FF0000]/50 transition-colors"
              >
                <div className="truncate pr-2">
                  <div className="font-semibold text-white truncate">{p.title}</div>
                  <div className="font-mono text-[10px] text-[#A1A1AA]">
                    {p.channelTitle} • {p.privacyStatus.toUpperCase()}
                  </div>
                </div>
                <span className="shrink-0 font-mono text-[11px] text-[#FF3B30]">Watch ↗</span>
              </a>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
