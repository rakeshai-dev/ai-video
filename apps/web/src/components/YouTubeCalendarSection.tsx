"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";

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

interface YouTubeAccountSummary {
  channelTitle: string;
  channelId: string;
  publishedCount: number;
}

export default function YouTubeCalendarSection() {
  const [account, setAccount] = useState<YouTubeAccountSummary | null>(null);
  const [publishes, setPublishes] = useState<YouTubePublishRecord[]>([]);
  const [loading, setLoading] = useState<boolean>(true);

  useEffect(() => {
    (async () => {
      try {
        const res = await fetch("/api/v1/youtube/account", { cache: "no-store" });
        if (res.ok) {
          const data = await res.json();
          setAccount(data.account || null);
          setPublishes(Array.isArray(data.recentPublishes) ? data.recentPublishes : []);
        }
      } catch {
        // ignore transient network error
      } finally {
        setLoading(false);
      }
    })();
  }, []);

  return (
    <section className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 pt-6">
      <div className="rounded-2xl border border-[#27272A] bg-[#141417] p-5">
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 mb-4">
          <div className="flex items-center gap-3">
            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[#FF0000]/15 border border-[#FF0000]/30 text-[#FF3B30] font-bold">
              ▶
            </div>
            <div>
              <div className="flex items-center gap-2 flex-wrap">
                <h2 className="font-display text-base font-bold text-white">
                  YouTube Shorts Publishing Log
                </h2>
                {account && (
                  <span className="rounded-full bg-[#10B981]/15 border border-[#10B981]/30 px-2 py-0.5 font-mono text-[10px] font-bold text-[#34D399]">
                    {account.channelTitle} • {publishes.length} RECENT
                  </span>
                )}
              </div>
              <p className="text-xs text-[#A1A1AA]">
                Live YouTube Data API v3 Shorts uploaded alongside your Instagram Reels schedule below.
              </p>
            </div>
          </div>

          <Link
            href="/dashboard/integrations"
            className="shrink-0 rounded-xl border border-[#27272A] bg-[#09090B] hover:border-[#FF4F28] px-3 py-1.5 font-mono text-[11px] text-[#E4E4E7] transition-colors"
          >
            {account ? "Manage YouTube Channel →" : "Connect YouTube Channel →"}
          </Link>
        </div>

        {loading ? (
          <div className="rounded-xl border border-[#27272A] bg-[#09090B] px-4 py-4 font-mono text-xs text-[#71717A]">
            Loading YouTube Shorts history...
          </div>
        ) : publishes.length === 0 ? (
          <div className="rounded-xl border border-[#27272A] bg-[#09090B] px-4 py-4 text-xs text-[#A1A1AA]">
            {account
              ? `No YouTube Shorts published yet on ${account.channelTitle}. Open any rendered project's Publish page to upload your first Short.`
              : "Connect your YouTube channel in Integrations to track live Shorts uploads here."}
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
            {publishes.map((item) => (
              <div
                key={item.id}
                className="rounded-xl border border-[#27272A] bg-[#09090B] p-3.5 flex flex-col justify-between gap-3"
              >
                <div className="space-y-1.5">
                  <div className="flex items-center justify-between gap-2">
                    <span
                      className={`rounded-full px-2 py-0.5 font-mono text-[10px] font-bold uppercase ${
                        item.privacyStatus === "public"
                          ? "bg-[#10B981]/15 text-[#34D399]"
                          : "bg-[#F59E0B]/15 text-[#FBBF24]"
                      }`}
                    >
                      {item.privacyStatus}
                    </span>
                    <span className="font-mono text-[10px] text-[#71717A]">
                      {new Date(item.publishedAt).toLocaleDateString()}
                    </span>
                  </div>
                  <div className="font-display text-xs font-bold text-white line-clamp-2">
                    {item.title}
                  </div>
                  <div className="font-mono text-[10px] text-[#A1A1AA] truncate">
                    {item.channelTitle} • ID: {item.videoId}
                  </div>
                </div>

                <div className="flex items-center justify-between gap-2 pt-2 border-t border-[#18181D]">
                  <a
                    href={item.videoUrl}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="font-mono text-[11px] font-bold text-[#FF3B30] hover:underline"
                  >
                    Watch Short ↗
                  </a>
                  <a
                    href={`https://studio.youtube.com/video/${item.videoId}/edit`}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="font-mono text-[10px] text-[#A1A1AA] hover:text-white"
                  >
                    YouTube Studio ↗
                  </a>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </section>
  );
}
