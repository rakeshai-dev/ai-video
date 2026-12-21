"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { createIdempotencyKey, safeParseJson } from "@/lib/api-client";

interface YouTubePublishPanelProps {
  projectId: string;
  defaultTitle: string;
  defaultDescription: string;
  hasRenderedMp4: boolean;
}

interface YouTubeAccount {
  channelId: string;
  channelTitle: string;
  customUrl: string;
}

export default function YouTubePublishPanel({
  projectId,
  defaultTitle,
  defaultDescription,
  hasRenderedMp4,
}: YouTubePublishPanelProps) {
  const [account, setAccount] = useState<YouTubeAccount | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [title, setTitle] = useState<string>(defaultTitle.slice(0, 95));
  const [description, setDescription] = useState<string>(
    defaultDescription || `${defaultTitle}\n\n#Shorts #AnimoraStudio`
  );
  const [privacyStatus, setPrivacyStatus] = useState<"public" | "unlisted" | "private">("public");
  const [publishing, setPublishing] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);
  const [publishedUrl, setPublishedUrl] = useState<string | null>(null);

  useEffect(() => {
    (async () => {
      try {
        const res = await fetch("/api/v1/youtube/account", { cache: "no-store" });
        if (res.ok) {
          const data = await res.json();
          setAccount(data.account || null);
        }
      } catch {
        // ignore
      } finally {
        setLoading(false);
      }
    })();
  }, []);

  const handlePublishYouTube = async () => {
    setError(null);
    setPublishing(true);
    try {
      const res = await fetch("/api/v1/publish/youtube", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "Idempotency-Key": createIdempotencyKey(`yt_${projectId}`),
        },
        body: JSON.stringify({
          projectId,
          title,
          description,
          privacyStatus,
          tags: ["Shorts", "Explainer", "AnimoraStudio"],
        }),
      });
      const { data, errorMessage } = await safeParseJson<{ videoUrl?: string; error?: string }>(res);
      if (!res.ok) {
        throw new Error(errorMessage || "Failed to publish YouTube Short.");
      }
      if (data?.videoUrl) {
        setPublishedUrl(data.videoUrl);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "YouTube upload failed.");
    } finally {
      setPublishing(false);
    }
  };

  return (
    <div className="mt-6 rounded-2xl border border-[#27272A] bg-[#141417] p-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 mb-4">
        <div className="flex items-center gap-3">
          <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#FF0000]/15 border border-[#FF0000]/30 text-[#FF3B30] font-bold">
            ▶
          </div>
          <div>
            <h3 className="font-display text-base font-bold text-white">
              Publish Directly to YouTube Shorts
            </h3>
            <p className="text-xs text-[#A1A1AA]">
              {loading
                ? "Checking YouTube channel connection..."
                : account
                ? `Connected to ${account.channelTitle} ${account.customUrl ? `(${account.customUrl})` : ""}`
                : "Connect your YouTube channel once to upload 1080p Shorts directly."}
            </p>
          </div>
        </div>

        {!loading && !account && (
          <a
            href="/api/v1/youtube/oauth/start"
            className="rounded-xl bg-[#FF0000] hover:bg-[#E10000] px-4 py-2 text-xs font-display font-bold text-white"
          >
            Connect YouTube Channel →
          </a>
        )}
      </div>

      {account && (
        <div className="space-y-4">
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div className="md:col-span-2">
              <label className="block font-mono text-[11px] uppercase text-[#A1A1AA] mb-1.5">
                YouTube Short Title (max 100 chars)
              </label>
              <input
                type="text"
                maxLength={100}
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                className="w-full rounded-xl border border-[#27272A] bg-[#09090B] px-3.5 py-2.5 text-sm text-white focus:border-[#FF4F28] focus:outline-none"
              />
            </div>

            <div>
              <label className="block font-mono text-[11px] uppercase text-[#A1A1AA] mb-1.5">
                Visibility
              </label>
              <select
                value={privacyStatus}
                onChange={(e) =>
                  setPrivacyStatus(e.target.value as "public" | "unlisted" | "private")
                }
                className="w-full rounded-xl border border-[#27272A] bg-[#09090B] px-3.5 py-2.5 text-sm text-white focus:border-[#FF4F28] focus:outline-none"
              >
                <option value="public">Public (Live on Shorts)</option>
                <option value="unlisted">Unlisted (Share by link)</option>
                <option value="private">Private (Only you)</option>
              </select>
            </div>
          </div>

          <div>
            <label className="block font-mono text-[11px] uppercase text-[#A1A1AA] mb-1.5">
              Description &amp; Hashtags (#Shorts added automatically)
            </label>
            <textarea
              rows={3}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              className="w-full rounded-xl border border-[#27272A] bg-[#09090B] px-3.5 py-2.5 text-sm text-white focus:border-[#FF4F28] focus:outline-none"
            />
          </div>

          {error && (
            <div className="rounded-xl border border-[#EF4444]/40 bg-[#EF4444]/10 px-4 py-3 text-xs font-mono text-[#F87171]">
              {error}
            </div>
          )}

          {publishedUrl && (
            <div className="rounded-xl border border-[#10B981]/40 bg-[#10B981]/10 px-4 py-3 flex items-center justify-between gap-3">
              <div className="text-xs font-mono text-[#34D399]">
                ✓ Live on YouTube! Video uploaded to {account.channelTitle}.
              </div>
              <a
                href={publishedUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="shrink-0 rounded-lg bg-[#10B981] px-3 py-1.5 text-xs font-bold text-[#09090B]"
              >
                Open Short ↗
              </a>
            </div>
          )}

          <div className="flex items-center justify-between gap-3 pt-1">
            <Link
              href="/dashboard/integrations"
              className="text-xs font-mono text-[#A1A1AA] hover:text-white"
            >
              Manage YouTube &amp; Instagram Connections →
            </Link>
            <button
              type="button"
              disabled={publishing || !hasRenderedMp4}
              onClick={() => void handlePublishYouTube()}
              className="rounded-xl bg-[#FF0000] hover:bg-[#E10000] disabled:opacity-50 px-5 py-2.5 text-xs font-display font-bold text-white shadow-[0_0_20px_rgba(255,0,0,0.25)] transition-colors"
            >
              {publishing
                ? "Uploading MP4 to YouTube..."
                : !hasRenderedMp4
                ? "Render 1080p MP4 First"
                : "Upload & Publish to YouTube Shorts →"}
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
