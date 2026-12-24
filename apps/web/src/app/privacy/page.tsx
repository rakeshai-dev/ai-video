import React from "react";
import Link from "next/link";
import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Privacy Policy — Animora Studio",
  description:
    "How Animora Studio collects, encrypts, uses, and deletes user data for AI video generation, YouTube Shorts, and Instagram Reels publishing.",
};

export default function PrivacyPolicyPage() {
  return (
    <div className="min-h-screen bg-[#09090B] text-[#F4F4F5] flex flex-col">
      <header className="border-b border-[#27272A] px-4 sm:px-8 h-16 flex items-center justify-between">
        <Link href="/" className="flex items-center gap-2">
          <div className="w-7 h-7 rounded bg-[#FF4F28] flex items-center justify-center">
            <span className="material-symbols-outlined text-[#09090B] text-base font-bold">
              movie_filter
            </span>
          </div>
          <span className="font-display font-bold text-base tracking-tight text-white">
            ANIMORA STUDIO
          </span>
        </Link>
        <div className="flex items-center gap-4 text-xs font-mono">
          <Link href="/terms" className="text-[#A1A1AA] hover:text-white">
            Terms
          </Link>
          <Link href="/data-deletion" className="text-[#A1A1AA] hover:text-white">
            Data Deletion
          </Link>
          <Link href="/login" className="text-[#FF4F28] hover:underline">
            Sign In →
          </Link>
        </div>
      </header>

      <main className="max-w-3xl w-full mx-auto px-4 sm:px-6 py-12 space-y-8 flex-1">
        <div className="space-y-2 border-b border-[#27272A] pb-6">
          <span className="inline-block px-2.5 py-1 rounded bg-[#121216] border border-[#27272A] font-mono text-[10px] text-[#9BFFCE]">
            LEGAL &amp; DATA PROTECTION • EFFECTIVE DECEMBER 2026
          </span>
          <h1 className="font-display font-bold text-3xl sm:text-4xl text-white">
            Privacy Policy
          </h1>
          <p className="text-sm text-[#A1A1AA]">
            Animora Studio (<span className="font-mono text-white">animorastudio.cloud</span>)
            respects your privacy and isolates every creator&apos;s workspace and social publishing
            credentials.
          </p>
        </div>

        <section className="space-y-3">
          <h2 className="font-display font-bold text-xl text-white">1. Information We Collect</h2>
          <ul className="list-disc pl-5 space-y-2 text-sm text-[#D4D4D8] leading-relaxed">
            <li>
              <strong className="text-white">Account Data:</strong> Name, email address, hashed
              password (scrypt with per-user salt), workspace slug, timezone, and niche preferences.
            </li>
            <li>
              <strong className="text-white">Creator Content:</strong> Video scripts, storyboard
              scenes, brand kit settings, rendered MP4 videos, and scheduling metadata you create in
              your workspace.
            </li>
            <li>
              <strong className="text-white">Connected Social Accounts (Optional):</strong> When you
              explicitly connect Instagram (via Meta Graph API) or YouTube (via Google OAuth 2.0),
              we store your channel/profile ID, handle, connected Facebook Page ID, and OAuth
              access/refresh tokens encrypted at rest using AES-256-GCM.
            </li>
          </ul>
        </section>

        <section className="space-y-3">
          <h2 className="font-display font-bold text-xl text-white">2. How We Use Your Data</h2>
          <ul className="list-disc pl-5 space-y-2 text-sm text-[#D4D4D8] leading-relaxed">
            <li>Authenticate your account, send verification codes, and isolate tenant workspaces.</li>
            <li>Generate storyboards, neural voiceovers, and 1080p MP4 explainer videos you request.</li>
            <li>
              Publish or schedule Reels to your connected Instagram Business/Creator account and
              upload Shorts to your connected YouTube channel strictly upon your explicit action.
            </li>
          </ul>
          <p className="text-sm text-[#A1A1AA] leading-relaxed">
            We <strong className="text-white">never sell</strong> your personal data, never post
            without your initiation or schedule, and never share your OAuth tokens with third
            parties.
          </p>
        </section>

        <section className="space-y-3">
          <h2 className="font-display font-bold text-xl text-white">
            3. Meta (Instagram &amp; Facebook) &amp; Google (YouTube) API Disclosure
          </h2>
          <p className="text-sm text-[#D4D4D8] leading-relaxed">
            Animora Studio requests only the minimum scopes needed for publishing:
          </p>
          <ul className="list-disc pl-5 space-y-2 text-sm text-[#D4D4D8] leading-relaxed">
            <li>
              <strong className="text-white">Meta / Instagram Graph API:</strong>{" "}
              <code className="text-xs font-mono text-[#9BFFCE]">instagram_basic</code>,{" "}
              <code className="text-xs font-mono text-[#9BFFCE]">instagram_content_publish</code>,{" "}
              <code className="text-xs font-mono text-[#9BFFCE]">pages_show_list</code>,{" "}
              <code className="text-xs font-mono text-[#9BFFCE]">pages_read_engagement</code> — used
              solely to identify your linked Instagram Business/Creator profile and publish Reels
              you initiate or schedule.
            </li>
            <li>
              <strong className="text-white">Google / YouTube Data API v3:</strong>{" "}
              <code className="text-xs font-mono text-[#9BFFCE]">youtube.upload</code> and{" "}
              <code className="text-xs font-mono text-[#9BFFCE]">youtube.readonly</code> — Animora
              Studio&apos;s use and transfer of information received from Google APIs adheres to the{" "}
              <a
                href="https://developers.google.com/terms/api-services-user-data-policy"
                target="_blank"
                rel="noreferrer"
                className="text-[#FF4F28] underline"
              >
                Google API Services User Data Policy
              </a>
              , including the Limited Use requirements.
            </li>
          </ul>
        </section>

        <section className="space-y-3">
          <h2 className="font-display font-bold text-xl text-white">
            4. Security, Retention &amp; Deletion
          </h2>
          <p className="text-sm text-[#D4D4D8] leading-relaxed">
            All OAuth tokens are encrypted at rest with AES-256-GCM and transmitted exclusively over
            HTTPS/TLS. You may revoke Instagram or YouTube access at any time from{" "}
            <Link href="/dashboard/integrations" className="text-[#FF4F28] underline">
              Dashboard → Integrations
            </Link>{" "}
            or delete your entire workspace and all stored data by following our{" "}
            <Link href="/data-deletion" className="text-[#FF4F28] underline">
              User Data Deletion Instructions
            </Link>
            .
          </p>
        </section>

        <section className="space-y-3">
          <h2 className="font-display font-bold text-xl text-white">5. Contact</h2>
          <p className="text-sm text-[#D4D4D8] leading-relaxed">
            For privacy questions or data removal requests, email{" "}
            <a
              href="mailto:rakeshkushwahaapi@gmail.com"
              className="text-[#FF4F28] font-mono underline"
            >
              rakeshkushwahaapi@gmail.com
            </a>
            .
          </p>
        </section>
      </main>

      <footer className="border-t border-[#27272A] px-4 sm:px-8 py-5 text-center text-xs font-mono text-[#71717A]">
        © {new Date().getFullYear()} Animora Studio • animorastudio.cloud
      </footer>
    </div>
  );
}
