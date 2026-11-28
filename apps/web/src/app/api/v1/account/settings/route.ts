import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";
import { z } from "zod";
import { getCurrentUser, SESSION_COOKIE_NAME } from "@/lib/auth";
import {
  getMemberAccountSettings,
  updateMemberAccountSettings,
} from "@/lib/account-settings";

const webhookEventEnum = z.enum([
  "render.success",
  "render.failed",
  "instagram.publish.success",
  "instagram.publish.failed",
]);

const updateSchema = z.object({
  fullName: z.string().trim().min(2).max(80).optional(),
  workspaceSlug: z.string().trim().min(3).max(80).optional(),
  timezone: z.string().trim().min(2).max(64).optional(),
  niche: z.string().trim().min(2).max(80).optional(),
  defaultExportPreset: z.enum(["1080p60", "1080p30", "720p60"]).optional(),
  avatarDataUrl: z
    .string()
    .max(360_000, "Avatar image must be under 256 KB.")
    .refine((v) => v.startsWith("data:image/"), "Avatar must be a valid image data URL.")
    .nullable()
    .optional(),
  emailRenderComplete: z.boolean().optional(),
  emailIgPublished: z.boolean().optional(),
  emailDailyDigest: z.boolean().optional(),
  emailLowCredits: z.boolean().optional(),
  discordWebhookUrl: z.string().trim().max(500).optional(),
  slackWebhookUrl: z.string().trim().max(500).optional(),
  subscribedEvents: z.array(webhookEventEnum).optional(),
  byokGeminiKey: z.string().max(240).nullable().optional(),
  byokElevenlabsKey: z.string().max(240).nullable().optional(),
});

export async function GET() {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  const cookieStore = await cookies();
  const rawToken = cookieStore.get(SESSION_COOKIE_NAME)?.value ?? null;
  const settings = getMemberAccountSettings(user.id, rawToken);

  return NextResponse.json(settings, {
    headers: { "Cache-Control": "no-store" },
  });
}

export async function PUT(request: NextRequest) {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  try {
    const body = await request.json().catch(() => ({}));
    const parsed = updateSchema.safeParse(body);
    if (!parsed.success) {
      return NextResponse.json(
        { error: parsed.error.issues[0]?.message || "Invalid account settings payload." },
        { status: 400 }
      );
    }

    for (const [label, urlVal] of [
      ["Discord webhook URL", parsed.data.discordWebhookUrl],
      ["Slack webhook URL", parsed.data.slackWebhookUrl],
    ] as const) {
      if (urlVal && urlVal.length > 0) {
        let u: URL;
        try {
          u = new URL(urlVal);
        } catch {
          return NextResponse.json({ error: `${label} must be a valid URL.` }, { status: 400 });
        }
        if (u.protocol !== "https:" && u.hostname !== "localhost") {
          return NextResponse.json(
            { error: `${label} must use https://.` },
            { status: 400 }
          );
        }
      }
    }

    const cookieStore = await cookies();
    const rawToken = cookieStore.get(SESSION_COOKIE_NAME)?.value ?? null;
    const settings = updateMemberAccountSettings(user.id, parsed.data, rawToken);

    return NextResponse.json({
      status: "updated",
      settings,
    });
  } catch (error) {
    const status = (error as Error & { statusCode?: number }).statusCode || 500;
    return NextResponse.json(
      { error: error instanceof Error ? error.message : "Failed to save account settings." },
      { status }
    );
  }
}
