import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";
import { z } from "zod";
import {
  createSession,
  getCurrentUser,
  SESSION_COOKIE_NAME,
} from "@/lib/auth";
import {
  listMemberSessions,
  revokeOtherMemberSessions,
} from "@/lib/account-settings";

const spawnSessionSchema = z.object({
  deviceLabel: z.string().trim().min(2).max(80).default("iPhone 16 Pro · Safari Mobile"),
  ipAddress: z.string().trim().min(3).max(64).default("103.21.144.9"),
});

export async function GET() {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  const cookieStore = await cookies();
  const rawToken = cookieStore.get(SESSION_COOKIE_NAME)?.value ?? null;
  const sessions = listMemberSessions(user.id, rawToken);

  return NextResponse.json({ sessions });
}

export async function POST(request: NextRequest) {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  const body = await request.json().catch(() => ({}));
  const parsed = spawnSessionSchema.safeParse(body);
  if (!parsed.success) {
    return NextResponse.json({ error: "Invalid device session payload." }, { status: 400 });
  }

  createSession(user.id, parsed.data.deviceLabel, parsed.data.ipAddress, 14);
  const cookieStore = await cookies();
  const rawToken = cookieStore.get(SESSION_COOKIE_NAME)?.value ?? null;
  const sessions = listMemberSessions(user.id, rawToken);

  return NextResponse.json({ status: "created", sessions }, { status: 201 });
}

export async function DELETE() {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  const cookieStore = await cookies();
  const rawToken = cookieStore.get(SESSION_COOKIE_NAME)?.value ?? null;
  const result = revokeOtherMemberSessions(user.id, rawToken);
  const sessions = listMemberSessions(user.id, rawToken);

  return NextResponse.json({
    status: "revoked_others",
    revokedCount: result.revokedCount,
    sessions,
  });
}
