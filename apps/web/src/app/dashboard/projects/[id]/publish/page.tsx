import React from "react";
import { redirect } from "next/navigation";
import DashboardShell from "@/components/DashboardShell";
import RenderPublishClient from "@/components/RenderPublishClient";
import YouTubePublishPanel from "@/components/YouTubePublishPanel";
import { getCurrentUser } from "@/lib/auth";
import { fetchGoSSR, shouldUseRemoteGoSSR } from "@/lib/go-ssr";
import { getMemberInstagramAccount, type InstagramVaultAccount } from "@/lib/instagram";
import { getUserProjectById, type VideoProjectDetail } from "@/lib/projects";
import {
  calculateRenderCreditCost,
  getLatestRenderForProject,
  getRecentCreditLedger,
  type CreditLedgerEntry,
  type RenderJobRecord,
} from "@/lib/render-engine";

export default async function ProjectPublishPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/login");
  }

  const { id } = await params;
  let project: VideoProjectDetail | null = null;
  let latestRender: RenderJobRecord | null = null;
  let recentLedger: CreditLedgerEntry[] = [];
  let igAccount: InstagramVaultAccount | null = null;

  if (shouldUseRemoteGoSSR()) {
    const [renderRemote, igRemote] = await Promise.all([
      fetchGoSSR<{
        project?: VideoProjectDetail;
        latestRender?: RenderJobRecord | null;
        recentLedger?: CreditLedgerEntry[];
      }>(`/api/v1/projects/${encodeURIComponent(id)}/render`),
      fetchGoSSR<{ account?: InstagramVaultAccount | null }>("/api/v1/instagram/account"),
    ]);
    project = renderRemote?.project ?? null;
    latestRender = renderRemote?.latestRender ?? null;
    recentLedger = renderRemote?.recentLedger ?? [];
    igAccount = igRemote?.account ?? null;
  } else {
    project = getUserProjectById(user.id, id);
    if (project) {
      latestRender = getLatestRenderForProject(user.id, project.id);
      recentLedger = getRecentCreditLedger(user.id, 6);
      igAccount = getMemberInstagramAccount(user.id);
    }
  }

  if (!project) {
    redirect("/dashboard");
  }

  const totalSec = Math.max(
    10,
    Math.round(project.scenes.reduce((acc, s) => acc + s.duration_ms, 0) / 1000)
  );
  const { credits: requiredCredits, tierLabel } = calculateRenderCreditCost(
    project.durationSec || totalSec
  );
  const cleanHandle = (
    igAccount?.cleanUsername ||
    user.instagramHandle ||
    user.workspaceSlug ||
    "animora_creator"
  ).replace(/^@+/, "");

  return (
    <DashboardShell
      user={user}
      title="Step 4: 1080p MP4 Export & Publisher"
      subtitle={`${project.title} • ${project.scenes.length} Timed Scenes (${totalSec}s)`}
    >
      <RenderPublishClient
        initialProject={project}
        initialRender={latestRender}
        initialLedger={recentLedger}
        initialCreditsBalance={user.creditsBalance}
        requiredCredits={requiredCredits}
        tierLabel={tierLabel}
        userHandle={cleanHandle}
        instagramConnected={user.instagramConnected}
        initialIgAccount={igAccount}
      />
      <YouTubePublishPanel
        projectId={project.id}
        defaultTitle={project.title}
        defaultDescription={`${project.title}\n\n#Shorts #AnimoraStudio`}
        hasRenderedMp4={Boolean(project.mp4Path || latestRender?.status === "completed")}
      />
    </DashboardShell>
  );
}
