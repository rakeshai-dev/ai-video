import { NextResponse } from "next/server";
import { getCurrentUser } from "@/lib/auth";
import { regenerateMemberApiKey } from "@/lib/account-settings";

export async function POST() {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  try {
    const rotated = regenerateMemberApiKey(user.id);
    return NextResponse.json({
      status: "regenerated",
      ...rotated,
    });
  } catch (error) {
    return NextResponse.json(
      { error: error instanceof Error ? error.message : "Failed to regenerate API key." },
      { status: 500 }
    );
  }
}
