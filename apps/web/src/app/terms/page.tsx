import React from "react";
import Link from "next/link";
import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Terms of Service — Animora Studio",
  description:
    "Terms of Service governing the use of Animora Studio AI video generation and social publishing platform.",
};

export default function TermsOfServicePage() {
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
          <Link href="/privacy" className="text-[#A1A1AA] hover:text-white">
            Privacy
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
            TERMS OF SERVICE • EFFECTIVE DECEMBER 2026
          </span>
          <h1 className="font-display font-bold text-3xl sm:text-4xl text-white">
            Terms of Service
          </h1>
          <p className="text-sm text-[#A1A1AA]">
            By creating an account or using Animora Studio (
            <span className="font-mono text-white">animorastudio.cloud</span>), you agree to these
            terms.
          </p>
        </div>

        <section className="space-y-3">
          <h2 className="font-display font-bold text-xl text-white">1. Service Description</h2>
          <p className="text-sm text-[#D4D4D8] leading-relaxed">
            Animora Studio provides AI-assisted storyboard creation, voiceover synthesis, 1080p MP4
            video rendering, and optional direct publishing to YouTube Shorts and Instagram Reels
            accounts you authorize.
          </p>
        </section>

        <section className="space-y-3">
          <h2 className="font-display font-bold text-xl text-white">
            2. User Content &amp; Responsibilities
          </h2>
          <p className="text-sm text-[#D4D4D8] leading-relaxed">
            You retain full ownership of all scripts, prompts, and rendered videos you create. You
            are solely responsible for ensuring your published content complies with YouTube&apos;s
            Terms of Service, Meta / Instagram Community Guidelines, and applicable copyright laws.
          </p>
        </section>

        <section className="space-y-3">
          <h2 className="font-display font-bold text-xl text-white">
            3. Third-Party Platform Integrations
          </h2>
          <p className="text-sm text-[#D4D4D8] leading-relaxed">
            When you connect YouTube or Instagram, you authorize Animora Studio to publish videos
            that you explicitly trigger or schedule. You may disconnect these integrations at any
            time from your dashboard or directly in your Google or Meta account security settings.
          </p>
        </section>

        <section className="space-y-3">
          <h2 className="font-display font-bold text-xl text-white">4. Account Termination</h2>
          <p className="text-sm text-[#D4D4D8] leading-relaxed">
            You may delete your account and associated workspace data at any time via{" "}
            <Link href="/dashboard/settings" className="text-[#FF4F28] underline">
              Dashboard → Settings
            </Link>{" "}
            or by following our{" "}
            <Link href="/data-deletion" className="text-[#FF4F28] underline">
              Data Deletion Instructions
            </Link>
            .
          </p>
        </section>

        <section className="space-y-3">
          <h2 className="font-display font-bold text-xl text-white">5. Contact</h2>
          <p className="text-sm text-[#D4D4D8] leading-relaxed">
            Questions about these terms? Reach us at{" "}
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
