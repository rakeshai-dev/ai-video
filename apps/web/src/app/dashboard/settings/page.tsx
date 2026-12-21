import React from "react";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import DashboardShell from "@/components/DashboardShell";
import AccountSettingsClient from "@/components/AccountSettingsClient";
import { getCurrentUser, SESSION_COOKIE_NAME } from "@/lib/auth";
import { fetchGoSSR, shouldUseRemoteGoSSR } from "@/lib/go-ssr";
import { getMemberAccountSettings } from "@/lib/account-settings";

type AccountSettingsPayload = ReturnType<typeof getMemberAccountSettings>;

export const dynamic = "force-dynamic";

export default async function AccountAndSecuritySettingsPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/login");
  }

  let initialSettings: AccountSettingsPayload;
  if (shouldUseRemoteGoSSR()) {
    const remote = await fetchGoSSR<{ settings?: AccountSettingsPayload }>("/api/v1/account/settings");
    if (!remote?.settings) {
      redirect("/login");
    }
    initialSettings = remote.settings;
  } else {
    const cookieStore = await cookies();
    const rawToken = cookieStore.get(SESSION_COOKIE_NAME)?.value ?? null;
    initialSettings = getMemberAccountSettings(user.id, rawToken);
  }

  return (
    <DashboardShell
      user={user}
      title="Account Settings & Developer Vault"
      subtitle="Manage creator identity, RFC-6238 2FA, active device sessions, HMAC webhooks, and headless render API keys"
    >
      <AccountSettingsClient initialSettings={initialSettings} />
    </DashboardShell>
  );
}
