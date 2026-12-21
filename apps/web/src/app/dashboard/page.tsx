import React from "react";
import { redirect } from "next/navigation";
import { getCurrentUser } from "@/lib/auth";
import { fetchGoSSR, shouldUseRemoteGoSSR } from "@/lib/go-ssr";
import { getDashboardTelemetry } from "@/lib/projects";
import DashboardClient from "@/components/DashboardClient";

type DashboardTelemetry = ReturnType<typeof getDashboardTelemetry>;

export default async function PersonalDashboardPage() {
  const user = await getCurrentUser();
  if (!user) {
    redirect("/login");
  }

  let telemetry: DashboardTelemetry;
  if (shouldUseRemoteGoSSR()) {
    const remote = await fetchGoSSR<{ telemetry?: DashboardTelemetry }>("/api/v1/projects");
    if (!remote?.telemetry) {
      redirect("/login");
    }
    telemetry = remote.telemetry;
  } else {
    telemetry = getDashboardTelemetry(user.id);
  }

  return <DashboardClient user={user} initialTelemetry={telemetry} />;
}
