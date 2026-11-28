import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";
import { z } from "zod";
import { getCurrentUser, SESSION_COOKIE_NAME } from "@/lib/auth";
import { deleteIsolatedMemberWorkspace } from "@/lib/account-settings";

const deleteWorkspaceSchema = z.object({
  confirmText: z.literal("DELETE WORKSPACE"),
});

export async function DELETE(request: NextRequest) {
  const user = await getCurrentUser();
  if (!user) {
    return NextResponse.json({ error: "Unauthorized" }, { status: 401 });
  }

  try {
    const body = await request.json().catch(() => ({}));
    const parsed = deleteWorkspaceSchema.safeParse(body);
    if (!parsed.success) {
      return NextResponse.json(
        { error: 'Confirmation phrase must equal "DELETE WORKSPACE".' },
        { status: 400 }
      );
    }

    const result = deleteIsolatedMemberWorkspace(user.id);
    const cookieStore = await cookies();
    cookieStore.delete(SESSION_COOKIE_NAME);

    return NextResponse.json({
      status: "deleted",
      ...result,
    });
  } catch (error) {
    return NextResponse.json(
      { error: error instanceof Error ? error.message : "Failed to delete workspace." },
      { status: 500 }
    );
  }
}
