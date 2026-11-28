import { NextRequest, NextResponse } from "next/server";
import { z } from "zod";
import { getCurrentUser } from "@/lib/auth";
import { dispatchTestWebhookPing } from "@/lib/account-settings";

const testWebhookSchema = z.object({
  channel: z.enum(["discord", "slack"]),
  url: z.string().trim().max(500).optional(),
});

export async function POST(request: NextRequest) {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  try {
    const body = await request.json().catch(() => ({}));
    const parsed = testWebhookSchema.safeParse(body);
    if (!parsed.success) {
      return NextResponse.json(
        { error: "Invalid webhook test payload." },
        { status: 400 }
      );
    }

    const result = await dispatchTestWebhookPing(
      user.id,
      parsed.data.channel,
      parsed.data.url
    );

    return NextResponse.json({
      status: "dispatched",
      ...result,
    });
  } catch (error) {
    const status = (error as Error & { statusCode?: number }).statusCode || 500;
    return NextResponse.json(
      { error: error instanceof Error ? error.message : "Webhook test ping failed." },
      { status }
    );
  }
}
