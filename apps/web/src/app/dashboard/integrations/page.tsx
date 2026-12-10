import React from "react";
import { redirect } from "next/navigation";
import DashboardShell from "@/components/DashboardShell";
import InstagramConnectClient from "@/components/InstagramConnectClient";
import YouTubeConnectCard from "@/components/YouTubeConnectCard";
import { getCurrentUser } from "@/lib/auth";
import { isRealApiKey } from "@/lib/ai-generator";
import {
  getMemberInstagramAccount,
  listRecentInstagramDispatches,
} from "@/lib/instagram";

export default async function InstagramIntegrationsPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/login");
  }

  const account = getMemberInstagramAccount(user.id);
  const recentDispatches = listRecentInstagramDispatches(user.id, 6);
  const metaOAuthConfigured =
    isRealApiKey(process.env.META_APP_ID) && isRealApiKey(process.env.META_APP_SECRET);

  const suggestedHandle = (
    user.instagramHandle ||
    user.workspaceSlug.replace(/-/g, "_") ||
    "animora_creator"
  ).replace(/^@+/, "");

  return (
    <DashboardShell
      user={user}
      title="YouTube & Instagram Integrations"
      subtitle="Connect your real YouTube Channel (Shorts) and Instagram Creator/Business account (Reels)"
    >
      <YouTubeConnectCard />
      <InstagramConnectClient
        initialAccount={account}
        initialDispatches={recentDispatches}
        metaOAuthConfigured={metaOAuthConfigured}
        tenantId={user.id}
        defaultSuggestedHandle={suggestedHandle}
        defaultDisplayName={user.fullName}
        isDevMode={process.env.NODE_ENV !== "production"}
      />
    </DashboardShell>
  );
}
