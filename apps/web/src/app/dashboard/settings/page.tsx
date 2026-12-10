import React from "react";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import DashboardShell from "@/components/DashboardShell";
import AccountSettingsClient from "@/components/AccountSettingsClient";
import { getCurrentUser, SESSION_COOKIE_NAME } from "@/lib/auth";
import { getMemberAccountSettings } from "@/lib/account-settings";

export const dynamic = "force-dynamic";

export default async function AccountAndSecuritySettingsPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/login");
  }

  const cookieStore = await cookies();
  const rawToken = cookieStore.get(SESSION_COOKIE_NAME)?.value ?? null;
  const initialSettings = getMemberAccountSettings(user.id, rawToken);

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
