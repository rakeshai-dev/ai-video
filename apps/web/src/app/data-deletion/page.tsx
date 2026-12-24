import React from "react";
import Link from "next/link";
import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "User Data Deletion Instructions — Animora Studio",
  description:
    "Step-by-step instructions to revoke Instagram/YouTube tokens and permanently delete your Animora Studio account and data.",
};

export default function DataDeletionPage() {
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
          <Link href="/terms" className="text-[#A1A1AA] hover:text-white">
            Terms
          </Link>
          <Link href="/login" className="text-[#FF4F28] hover:underline">
            Sign In →
          </Link>
        </div>
      </header>

      <main className="max-w-3xl w-full mx-auto px-4 sm:px-6 py-12 space-y-8 flex-1">
        <div className="space-y-2 border-b border-[#27272A] pb-6">
          <span className="inline-block px-2.5 py-1 rounded bg-[#121216] border border-[#27272A] font-mono text-[10px] text-[#9BFFCE]">
            META &amp; GDPR COMPLIANCE • USER DATA DELETION
          </span>
          <h1 className="font-display font-bold text-3xl sm:text-4xl text-white">
            User Data Deletion Instructions
          </h1>
          <p className="text-sm text-[#A1A1AA]">
            You are always in control of your data in Animora Studio. Follow any of the methods
            below to immediately disconnect social accounts or permanently erase your workspace.
          </p>
        </div>

        <section className="bg-[#121216] border border-[#27272A] rounded-xl p-6 space-y-3">
          <h2 className="font-display font-bold text-lg text-white">
            Option 1: Disconnect Instagram or YouTube Immediately (Self-Service)
          </h2>
          <ol className="list-decimal pl-5 space-y-2 text-sm text-[#D4D4D8]">
            <li>
              Sign in at{" "}
              <Link href="/login" className="text-[#FF4F28] underline">
                animorastudio.cloud/login
              </Link>
              .
            </li>
            <li>
              Open{" "}
              <Link href="/dashboard/integrations" className="text-[#FF4F28] underline">
                Dashboard → Integrations
              </Link>
              .
            </li>
            <li>
              Click <strong className="text-white">Disconnect</strong> on the Instagram or YouTube
              card to immediately deactivate stored tokens in your vault.
            </li>
            <li>
              You may also revoke Animora Studio directly in{" "}
              <strong className="text-white">Facebook Settings → Business Integrations</strong> or{" "}
              <strong className="text-white">Google Account → Third-Party Access</strong>.
            </li>
          </ol>
        </section>

        <section className="bg-[#121216] border border-[#27272A] rounded-xl p-6 space-y-3">
          <h2 className="font-display font-bold text-lg text-white">
            Option 2: Permanently Delete Your Entire Account &amp; Data
          </h2>
          <ol className="list-decimal pl-5 space-y-2 text-sm text-[#D4D4D8]">
            <li>
              Sign in and go to{" "}
              <Link href="/dashboard/settings" className="text-[#FF4F28] underline">
                Dashboard → Settings
              </Link>
              .
            </li>
            <li>
              Scroll to the <strong className="text-white">Danger Zone</strong> and select{" "}
              <strong className="text-white">Delete Workspace</strong>. This permanently removes
              your user profile, sessions, encrypted OAuth tokens, projects, renders, scheduled
              posts, and API keys.
            </li>
          </ol>
        </section>

        <section className="bg-[#121216] border border-[#27272A] rounded-xl p-6 space-y-3">
          <h2 className="font-display font-bold text-lg text-white">
            Option 3: Request Deletion by Email
          </h2>
          <p className="text-sm text-[#D4D4D8] leading-relaxed">
            If you cannot access your account, email{" "}
            <a
              href="mailto:rakeshkushwahaapi@gmail.com?subject=Animora%20Studio%20Data%20Deletion%20Request"
              className="text-[#FF4F28] font-mono underline"
            >
              rakeshkushwahaapi@gmail.com
            </a>{" "}
            with the subject <code className="font-mono text-white">Data Deletion Request</code> and
            the email address or Instagram handle associated with your account. We will permanently
            delete all associated records within <strong className="text-white">48 hours</strong>{" "}
            and send you written confirmation.
          </p>
        </section>
      </main>

      <footer className="border-t border-[#27272A] px-4 sm:px-8 py-5 text-center text-xs font-mono text-[#71717A]">
        © {new Date().getFullYear()} Animora Studio • animorastudio.cloud
      </footer>
    </div>
  );
}
