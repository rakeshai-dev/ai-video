"use client";

import React, { useEffect, useMemo, useState } from "react";
import Link from "next/link";

interface MCPInfoPayload {
  name: string;
  version: string;
  protocolVersion: string;
  transport: string;
  endpoint: string;
  toolCount: number;
  destructiveOps: boolean;
}

const MCP_TOOL_GROUPS = [
  {
    label: "Workspace & Discovery",
    tools: ["get_workspace_status", "list_voices", "list_projects", "get_project"],
  },
  {
    label: "Ideation & Storyboard",
    tools: ["brainstorm_video_ideas", "create_video_project", "update_scene", "add_scene"],
  },
  {
    label: "1080p Render & Social Publish",
    tools: [
      "render_video",
      "get_render_status",
      "generate_social_caption",
      "publish_youtube_short",
      "publish_or_schedule_instagram_reel",
    ],
  },
];

export default function MCPConnectCard() {
  const [info, setInfo] = useState<MCPInfoPayload | null>(null);
  const [clientTab, setClientTab] = useState<"antigravity" | "claude" | "cursor">("antigravity");
  const [copied, setCopied] = useState<boolean>(false);
  const [origin, setOrigin] = useState<string>("http://localhost:3010");

  useEffect(() => {
    if (typeof window !== "undefined") {
      setOrigin(window.location.origin);
    }
    (async () => {
      try {
        const res = await fetch("/mcp/info", { cache: "no-store" });
        if (res.ok) {
          const data = await res.json();
          setInfo(data);
        }
      } catch {
        // ignore if backend offline
      }
    })();
  }, []);

  const configSnippet = useMemo(() => {
    const url = `${origin}/mcp`;
    if (clientTab === "claude") {
      return JSON.stringify(
        {
          mcpServers: {
            "animora-studio": {
              type: "http",
              url,
              headers: {
                Authorization: "Bearer ak_live_YOUR_ANIMORA_API_KEY",
              },
            },
          },
        },
        null,
        2
      );
    }
    return JSON.stringify(
      {
        mcpServers: {
          "animora-studio": {
            url,
            headers: {
              Authorization: "Bearer ak_live_YOUR_ANIMORA_API_KEY",
            },
          },
        },
      },
      null,
      2
    );
  }, [origin, clientTab]);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(configSnippet);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // ignore clipboard errors
    }
  };

  return (
    <div className="mb-6 rounded-2xl border border-[#27272A] bg-[#141417] p-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div className="flex items-start gap-3">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-[#6366F1]/15 border border-[#6366F1]/35 text-[#A5B4FC] font-mono font-bold text-sm">
            MCP
          </div>
          <div>
            <div className="flex items-center gap-2 flex-wrap">
              <h2 className="font-display text-lg font-bold text-white">
                AI Agent MCP Server (Streamable HTTP)
              </h2>
              <span className="rounded-full bg-[#10B981]/15 border border-[#10B981]/30 px-2.5 py-0.5 font-mono text-[10px] font-bold uppercase text-[#34D399]">
                {info ? `${info.toolCount} TOOLS • LIVE` : "13 TOOLS • READY"}
              </span>
              <span className="rounded-full bg-[#6366F1]/15 border border-[#6366F1]/30 px-2.5 py-0.5 font-mono text-[10px] font-bold uppercase text-[#C7D2FE]">
                NON-DESTRUCTIVE ONLY
              </span>
            </div>
            <p className="text-xs text-[#A1A1AA] mt-1">
              Connect Antigravity, Claude Desktop, or Cursor to brainstorm, script, render 1080p MP4s, and publish to YouTube Shorts &amp; Instagram Reels autonomously with zero destructive permissions.
            </p>
          </div>
        </div>

        <Link
          href="/dashboard/settings"
          className="shrink-0 rounded-xl border border-[#3F3F46] bg-[#1C1C21] hover:border-[#6366F1] px-3.5 py-2 text-xs font-semibold text-white transition-colors"
        >
          Get Your API Key (ak_live_...) →
        </Link>
      </div>

      {/* Tool Groups */}
      <div className="mt-4 grid grid-cols-1 md:grid-cols-3 gap-3">
        {MCP_TOOL_GROUPS.map((group) => (
          <div
            key={group.label}
            className="rounded-xl border border-[#27272A] bg-[#09090B] p-3.5"
          >
            <div className="font-mono text-[10px] uppercase tracking-wider text-[#A1A1AA] mb-2">
              {group.label}
            </div>
            <div className="flex flex-wrap gap-1.5">
              {group.tools.map((tool) => (
                <span
                  key={tool}
                  className="rounded-md bg-[#18181D] border border-[#27272A] px-2 py-0.5 font-mono text-[10px] text-[#E4E4E7]"
                >
                  {tool}
                </span>
              ))}
            </div>
          </div>
        ))}
      </div>

      {/* 1-Click Client Config Copy */}
      <div className="mt-4 rounded-xl border border-[#27272A] bg-[#09090B] overflow-hidden">
        <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#27272A] px-4 py-2.5">
          <div className="flex items-center gap-1.5">
            {(
              [
                ["antigravity", "Antigravity"],
                ["claude", "Claude Desktop"],
                ["cursor", "Cursor"],
              ] as const
            ).map(([key, label]) => (
              <button
                key={key}
                type="button"
                onClick={() => setClientTab(key)}
                className={`rounded-lg px-2.5 py-1 font-mono text-[11px] font-semibold transition-colors ${
                  clientTab === key
                    ? "bg-[#6366F1] text-white"
                    : "text-[#A1A1AA] hover:text-white"
                }`}
              >
                {label}
              </button>
            ))}
          </div>
          <div className="flex items-center gap-3">
            <span className="font-mono text-[10px] text-[#71717A]">
              Protocol {info?.protocolVersion || "2025-03-26"} • POST /mcp
            </span>
            <button
              type="button"
              onClick={() => void handleCopy()}
              className="rounded-lg bg-[#1C1C21] hover:bg-[#27272A] border border-[#3F3F46] px-3 py-1 font-mono text-[11px] font-bold text-white"
            >
              {copied ? "✓ Copied JSON" : "Copy Config"}
            </button>
          </div>
        </div>
        <pre className="p-4 font-mono text-[11px] text-[#C7D2FE] overflow-x-auto leading-relaxed">
          {configSnippet}
        </pre>
      </div>
    </div>
  );
}
