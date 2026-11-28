import { NextRequest, NextResponse } from "next/server";
import { z } from "zod";
import { getCurrentUser } from "@/lib/auth";
import {
  disableMemberTotp,
  initiateMemberTotpSetup,
  verifyAndEnableMemberTotp,
} from "@/lib/account-settings";

const totpActionSchema = z.discriminatedUnion("action", [
  z.object({ action: z.literal("setup") }),
  z.object({
    action: z.literal("enable"),
    code: z.string().trim().min(6).max(8),
  }),
  z.object({ action: z.literal("disable") }),
]);

export async function POST(request: NextRequest) {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  try {
    const body = await request.json().catch(() => ({}));
    const parsed = totpActionSchema.safeParse(body);
    if (!parsed.success) {
      return NextResponse.json(
        { error: "Invalid TOTP 2FA action payload." },
        { status: 400 }
      );
    }

    if (parsed.data.action === "setup") {
      const setup = initiateMemberTotpSetup(user.id, user.email);
      return NextResponse.json({ status: "pending_verification", ...setup });
    }

    if (parsed.data.action === "enable") {
      const enabled = verifyAndEnableMemberTotp(user.id, parsed.data.code);
      return NextResponse.json({ status: "enabled", ...enabled });
    }

    const disabled = disableMemberTotp(user.id);
    return NextResponse.json({ status: "disabled", ...disabled });
  } catch (error) {
    const status = (error as Error & { statusCode?: number }).statusCode || 500;
    return NextResponse.json(
      { error: error instanceof Error ? error.message : "Failed to update TOTP 2FA." },
      { status }
    );
  }
}
