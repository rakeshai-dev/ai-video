import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";
import { getCurrentUser, SESSION_COOKIE_NAME } from "@/lib/auth";
import {
  listMemberSessions,
  revokeSingleMemberSession,
} from "@/lib/account-settings";

export async function DELETE(
  _request: NextRequest,
  context: { params: Promise<{ id: string }> }
) {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  try {
    const { id } = await context.params;
    const cookieStore = await cookies();
    const rawToken = cookieStore.get(SESSION_COOKIE_NAME)?.value ?? null;

    revokeSingleMemberSession(user.id, id, rawToken);
    const sessions = listMemberSessions(user.id, rawToken);

    return NextResponse.json({
      status: "revoked",
      revokedSessionId: id,
      sessions,
    });
  } catch (error) {
    const status = (error as Error & { statusCode?: number }).statusCode || 500;
    return NextResponse.json(
      { error: error instanceof Error ? error.message : "Failed to revoke session." },
      { status }
    );
  }
}
