import React from "react";
import { redirect } from "next/navigation";
import { getCurrentUser } from "@/lib/auth";
import { fetchGoSSR, shouldUseRemoteGoSSR } from "@/lib/go-ssr";
import { getDashboardTelemetry } from "@/lib/projects";
import DashboardClient from "@/components/DashboardClient";

type DashboardTelemetry = ReturnType<typeof getDashboardTelemetry>;

export const dynamic = "force-dynamic";

export default async function PersonalDashboardPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/login");
  }

  let telemetry: DashboardTelemetry;
  if (shouldUseRemoteGoSSR()) {
    const remote = await fetchGoSSR<Partial<DashboardTelemetry>>("/api/v1/projects");
    telemetry = {
      totalProjects: remote?.totalProjects ?? 0,
      renderedExports: remote?.renderedExports ?? 0,
      scheduledReels: remote?.scheduledReels ?? 0,
      projects: Array.isArray(remote?.projects) ? remote.projects : [],
    };
  } else {
    telemetry = getDashboardTelemetry(user.id);
  }

  return <DashboardClient user={user} initialTelemetry={telemetry} />;
}
