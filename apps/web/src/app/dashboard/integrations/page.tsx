import React from "react";
import { redirect } from "next/navigation";
import DashboardShell from "@/components/DashboardShell";
import InstagramConnectClient from "@/components/InstagramConnectClient";
import MCPConnectCard from "@/components/MCPConnectCard";
import YouTubeConnectCard from "@/components/YouTubeConnectCard";
import { getCurrentUser } from "@/lib/auth";
import { isRealApiKey } from "@/lib/ai-generator";
import { fetchGoSSR, shouldUseRemoteGoSSR } from "@/lib/go-ssr";
import {
  getMemberInstagramAccount,
  listRecentInstagramDispatches,
  type InstagramVaultAccount,
  type PublishedOrScheduledReel,
} from "@/lib/instagram";

export default async function InstagramIntegrationsPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/login");
  }

  let account: InstagramVaultAccount | null = null;
  let recentDispatches: PublishedOrScheduledReel[] = [];
  let metaOAuthConfigured =
    isRealApiKey(process.env.META_APP_ID) && isRealApiKey(process.env.META_APP_SECRET);

  if (shouldUseRemoteGoSSR()) {
    const remote = await fetchGoSSR<{
      account?: InstagramVaultAccount | null;
      recentDispatches?: PublishedOrScheduledReel[];
      metaOAuthConfigured?: boolean;
    }>("/api/v1/instagram/account");
    account = remote?.account ?? null;
    recentDispatches = remote?.recentDispatches ?? [];
    if (typeof remote?.metaOAuthConfigured === "boolean") {
      metaOAuthConfigured = remote.metaOAuthConfigured;
    }
  } else {
    account = getMemberInstagramAccount(user.id);
    recentDispatches = listRecentInstagramDispatches(user.id, 6);
  }

  const suggestedHandle = (
    user.instagramHandle ||
    user.workspaceSlug.replace(/-/g, "_") ||
    "animora_creator"
  ).replace(/^@+/, "");

  return (
    <DashboardShell
      user={user}
      title="YouTube, Instagram & AI Agent (MCP) Integrations"
      subtitle="Connect your YouTube Channel (Shorts), Instagram account (Reels), and MCP-compatible AI agents"
    >
      <YouTubeConnectCard />
      <MCPConnectCard />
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
