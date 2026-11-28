import { NextRequest, NextResponse } from "next/server";
import { z } from "zod";
import { getCurrentUser } from "@/lib/auth";
import { rotateMemberPassword } from "@/lib/account-settings";

const passwordSchema = z.object({
  currentPassword: z.string().min(1, "Current password is required."),
  newPassword: z.string().min(12, "New password must be at least 12 characters."),
});

export async function POST(request: NextRequest) {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  try {
    const body = await request.json().catch(() => ({}));
    const parsed = passwordSchema.safeParse(body);
    if (!parsed.success) {
      return NextResponse.json(
        { error: parsed.error.issues[0]?.message || "Invalid password rotation payload." },
        { status: 400 }
      );
    }

    const result = rotateMemberPassword(
      user.id,
      parsed.data.currentPassword,
      parsed.data.newPassword
    );

    return NextResponse.json({
      status: "rotated",
      ...result,
    });
  } catch (error) {
    const status = (error as Error & { statusCode?: number }).statusCode || 500;
    return NextResponse.json(
      { error: error instanceof Error ? error.message : "Failed to rotate password." },
      { status }
    );
  }
}
