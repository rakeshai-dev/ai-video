import React from "react";
import { redirect } from "next/navigation";
import DashboardShell from "@/components/DashboardShell";
import ContentCalendarClient from "@/components/ContentCalendarClient";
import YouTubeCalendarSection from "@/components/YouTubeCalendarSection";
import { getCurrentUser } from "@/lib/auth";
import { fetchGoSSR, shouldUseRemoteGoSSR } from "@/lib/go-ssr";
import { getMemberInstagramAccount, type InstagramVaultAccount } from "@/lib/instagram";
import { listMemberScheduledReels } from "@/lib/schedule";

type ScheduledReelsData = ReturnType<typeof listMemberScheduledReels>;

export default async function ContentCalendarPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/login");
  }

  let igAccount: InstagramVaultAccount | null = null;
  let posts: ScheduledReelsData["posts"] = [];
  let eligibleProjects: ScheduledReelsData["eligibleProjects"] = [];
  let summary: ScheduledReelsData["summary"];

  if (shouldUseRemoteGoSSR()) {
    const [igRemote, schedRemote] = await Promise.all([
      fetchGoSSR<{ account?: InstagramVaultAccount | null }>("/api/v1/instagram/account"),
      fetchGoSSR<Partial<ScheduledReelsData>>("/api/v1/schedule"),
    ]);
    igAccount = igRemote?.account ?? null;
    posts = schedRemote?.posts ?? [];
    eligibleProjects = schedRemote?.eligibleProjects ?? [];
    summary = schedRemote?.summary ?? {
      total: 0,
      scheduled: 0,
      published: 0,
      failed: 0,
    };
  } else {
    igAccount = getMemberInstagramAccount(user.id);
    const localData = listMemberScheduledReels(user.id);
    posts = localData.posts;
    eligibleProjects = localData.eligibleProjects;
    summary = localData.summary;
  }

  return (
    <DashboardShell
      user={user}
      title="Content Calendar & Multi-Platform Queue"
      subtitle="Unified YouTube Shorts publishing log & automated Instagram Reels scheduling queue"
    >
      <YouTubeCalendarSection />
      <ContentCalendarClient
        initialPosts={posts}
        initialEligibleProjects={eligibleProjects}
        initialSummary={summary}
        igAccount={igAccount}
        userTimezone={user.timezone || "Asia/Kolkata"}
      />
    </DashboardShell>
  );
}
